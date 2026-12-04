package jobs_test

import (
	"context"
	"encoding/json"
	"errors"
	"reflect"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"relay/jobs"
)

// ---------- Jobs de test ----------

type SendEmail struct {
	To      string `json:"to"`
	Subject string `json:"subject"`
}

func (SendEmail) Handle(context.Context) error { return nil }

type Resize struct {
	Path  string
	Width int
	done  *bool
}

func (r *Resize) Handle(context.Context) error {
	if r.Width <= 0 {
		return errors.New("bad width")
	}
	return nil
}

type ProcessPodcast struct {
	EpisodeID         int64 `json:"PodcastID"`
	IncludeTimestamps bool
}

func (ProcessPodcast) JobName() string              { return "podcasts.process" }
func (ProcessPodcast) Handle(context.Context) error { return nil }

type PtrNamed struct{ N int }

func (*PtrNamed) JobName() string              { return "ptr.named" }
func (*PtrNamed) Handle(context.Context) error { return nil }

type Counter int

func (Counter) Handle(context.Context) error { return nil }

type Boom struct{ Msg string }

func (b Boom) Handle(context.Context) error { panic(b.Msg) }

var seenMu sync.Mutex
var seen []string

type Record struct{ ID string }

func (r Record) Handle(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	seenMu.Lock()
	seen = append(seen, r.ID)
	seenMu.Unlock()
	return nil
}

func noPanic(t *testing.T, name string, f func()) {
	t.Helper()
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("%s : panique %q", name, r)
		}
	}()
	f()
}

// ---------- Étape 1 : noms et enregistrement ----------

func TestM1Name(t *testing.T) {
	noPanic(t, "Name", func() {
		cases := []struct {
			job  jobs.Job
			want string
		}{
			{SendEmail{}, "relay/jobs_test.SendEmail"},
			{&SendEmail{}, "relay/jobs_test.SendEmail"},
			{&Resize{}, "relay/jobs_test.Resize"},
			{(*Resize)(nil), "relay/jobs_test.Resize"},
			{ProcessPodcast{}, "podcasts.process"},
			{&ProcessPodcast{}, "podcasts.process"},
			{(*PtrNamed)(nil), "ptr.named"},
		}
		for _, c := range cases {
			if got := jobs.Name(c.job); got != c.want {
				t.Errorf("Name(%T) = %q, want %q", c.job, got, c.want)
			}
		}
	})
}

func TestM1Register(t *testing.T) {
	noPanic(t, "Register", func() {
		r := jobs.NewRegistry()
		if err := r.Register(SendEmail{}, &Resize{}, ProcessPodcast{}); err != nil {
			t.Fatalf("Register: %v", err)
		}
		want := []string{"podcasts.process", "relay/jobs_test.Resize", "relay/jobs_test.SendEmail"}
		if got := r.Names(); !slices.Equal(got, want) {
			t.Errorf("Names() = %q, want %q (triés)", got, want)
		}
		if err := r.Register(nil); !errors.Is(err, jobs.ErrNilJob) {
			t.Errorf("Register(nil) err = %v, want ErrNilJob", err)
		}
		if err := r.Register(Counter(0)); !errors.Is(err, jobs.ErrNotStruct) {
			t.Errorf("Register(Counter) err = %v, want ErrNotStruct", err)
		}
		err := r.Register(&SendEmail{})
		if !errors.Is(err, jobs.ErrDuplicate) || !strings.Contains(err.Error(), "relay/jobs_test.SendEmail") {
			t.Errorf("deuxième SendEmail : err = %v, want ErrDuplicate avec le nom", err)
		}
		r2 := jobs.NewRegistry()
		if err := r2.Register(Record{}, &PtrNamed{}, Counter(1)); !errors.Is(err, jobs.ErrNotStruct) {
			t.Fatalf("err = %v, want ErrNotStruct", err)
		}
		if n := r2.Names(); len(n) != 0 {
			t.Errorf("après une erreur, Names() = %q : aucun job de l'appel ne doit être enregistré", n)
		}
		if err := r2.Register(Record{}, Record{}); !errors.Is(err, jobs.ErrDuplicate) {
			t.Errorf("doublon dans le même appel : err = %v, want ErrDuplicate", err)
		}
	})
}

// ---------- Étape 2 : encoder, décoder, exécuter ----------

func newRegistry(t *testing.T) *jobs.Registry {
	t.Helper()
	r := jobs.NewRegistry()
	if err := r.Register(SendEmail{}, &Resize{}, ProcessPodcast{}, Boom{}, Record{}); err != nil {
		t.Fatalf("Register: %v", err)
	}
	return r
}

func TestM2RoundTrip(t *testing.T) {
	noPanic(t, "aller-retour", func() {
		r := newRegistry(t)
		raw, err := r.Encode(SendEmail{To: "ops@relay.dev", Subject: "hi"})
		if err != nil {
			t.Fatalf("Encode: %v", err)
		}
		var p jobs.Payload
		if err := json.Unmarshal(raw, &p); err != nil || p.Name != "relay/jobs_test.SendEmail" || string(p.Data) != `{"to":"ops@relay.dev","subject":"hi"}` {
			t.Errorf("payload = %s, %v ; want name relay/jobs_test.SendEmail et data {\"to\":…,\"subject\":…}", raw, err)
		}
		job, err := r.Decode(raw)
		if err != nil {
			t.Fatalf("Decode: %v", err)
		}
		if got, ok := job.(SendEmail); !ok || got != (SendEmail{To: "ops@relay.dev", Subject: "hi"}) {
			t.Errorf("Decode = %#v (%T), want SendEmail par valeur", job, job)
		}

		raw, _ = r.Encode(&Resize{Path: "a.png", Width: 300})
		job, err = r.Decode(raw)
		got, ok := job.(*Resize)
		if err != nil || !ok || got.Path != "a.png" || got.Width != 300 {
			t.Errorf("Decode(Resize) = %#v, %v ; want *Resize (le type a été enregistré par pointeur)", job, err)
		}
		job2, _ := r.Decode(raw)
		if job2.(*Resize) == got {
			t.Error("deux Decode renvoient le même pointeur : crée une nouvelle valeur à chaque fois")
		}

		raw, err = r.Encode(&SendEmail{To: "b@relay.dev"})
		if err != nil {
			t.Fatalf("Encode(&SendEmail) : %v (le type de base est enregistré)", err)
		}
		if job, err := r.Decode(raw); err != nil || job != (SendEmail{To: "b@relay.dev"}) {
			t.Errorf("Encode(&SendEmail) puis Decode = %#v, %v ; want SendEmail par valeur, comme enregistré", job, err)
		}
	})
}

func TestM2StableNameAndOldPayload(t *testing.T) {
	noPanic(t, "Decode", func() {
		r := newRegistry(t)
		job, err := r.Decode([]byte(`{"name":"podcasts.process","data":{"PodcastID":42}}`))
		if err != nil || job.(ProcessPodcast) != (ProcessPodcast{EpisodeID: 42}) {
			t.Errorf("ancien payload : Decode = %#v, %v ; want EpisodeID 42 et IncludeTimestamps false", job, err)
		}
	})
}

func TestM2Errors(t *testing.T) {
	noPanic(t, "erreurs", func() {
		r := newRegistry(t)
		cases := []struct {
			raw  string
			want error
		}{
			{`{"name":"relay/jobs_test.Unknown","data":{}}`, jobs.ErrUnknownJob},
			{`not json`, jobs.ErrBadPayload},
			{`{"name":"relay/jobs_test.SendEmail"}`, jobs.ErrBadPayload},
			{`{"name":"relay/jobs_test.SendEmail","data":{"to":3}}`, jobs.ErrBadPayload},
		}
		for _, c := range cases {
			if _, err := r.Decode([]byte(c.raw)); !errors.Is(err, c.want) {
				t.Errorf("Decode(%s) err = %v, want %v", c.raw, err, c.want)
			}
		}
		if _, err := r.Encode(nil); !errors.Is(err, jobs.ErrNilJob) {
			t.Errorf("Encode(nil) err = %v, want ErrNilJob", err)
		}
		if _, err := r.Encode(&PtrNamed{}); !errors.Is(err, jobs.ErrUnknownJob) {
			t.Errorf("Encode d'un type non enregistré : err = %v, want ErrUnknownJob (aucun worker ne saurait l'exécuter)", err)
		}
	})
}

type FakePodcast struct{ X int }

func (FakePodcast) JobName() string              { return "podcasts.process" }
func (FakePodcast) Handle(context.Context) error { return nil }

func TestM2EncodeChecksType(t *testing.T) {
	noPanic(t, "Encode", func() {
		r := newRegistry(t)
		if _, err := r.Encode(FakePodcast{X: 1}); !errors.Is(err, jobs.ErrUnknownJob) {
			t.Errorf("Encode d'un autre type qui porte le nom podcasts.process : err = %v, want ErrUnknownJob", err)
		}
	})
}

func TestM2Run(t *testing.T) {
	noPanic(t, "Run", func() {
		r := newRegistry(t)
		raw, _ := r.Encode(&Resize{Path: "x", Width: 0})
		if err := r.Run(context.Background(), raw); err == nil || err.Error() != "bad width" {
			t.Errorf("Run(Resize invalide) err = %v, want l'erreur de Handle", err)
		}
		raw, _ = r.Encode(Boom{Msg: "kaboom"})
		err := r.Run(context.Background(), raw)
		var pe *jobs.PanicError
		if !errors.As(err, &pe) || pe.Value != "kaboom" || pe.Name != "relay/jobs_test.Boom" {
			t.Errorf("Run(Boom) err = %v, want *PanicError{Name: relay/jobs_test.Boom, Value: kaboom}", err)
		}
		if err := r.Run(context.Background(), []byte(`{}`)); !errors.Is(err, jobs.ErrUnknownJob) {
			t.Errorf("Run(payload sans nom) err = %v, want ErrUnknownJob", err)
		}
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		raw, _ = r.Encode(Record{ID: "a"})
		if err := r.Run(ctx, raw); !errors.Is(err, context.Canceled) {
			t.Errorf("Run avec un contexte annulé : err = %v, want context.Canceled (passe ctx à Handle)", err)
		}
	})
}

func TestM2Concurrent(t *testing.T) {
	r := newRegistry(t)
	seenMu.Lock()
	seen = nil
	seenMu.Unlock()
	var wg sync.WaitGroup
	for i := range 8 {
		wg.Go(func() {
			raw, err := r.Encode(Record{ID: string(rune('a' + i))})
			if err != nil {
				t.Error(err)
				return
			}
			if err := r.Run(context.Background(), raw); err != nil {
				t.Error(err)
			}
		})
	}
	wg.Wait()
	if len(seen) != 8 {
		t.Errorf("%d jobs exécutés, want 8", len(seen))
	}
}

// ---------- Étape 3 : refuser ce que la file ne peut pas stocker ----------

type Hook struct {
	URL    string
	OnDone func()
}

type Node struct {
	Value int
	Next  *Node
	Kids  []*Node
}

type WithTime struct {
	At   time.Time
	Wait time.Duration
	Tree Node
	Meta map[string][]int
	ByID map[int64]string
	Any  any
}

func (WithTime) Handle(context.Context) error { return nil }

type BadFunc struct {
	Name  string
	Hooks []Hook
}

func (BadFunc) Handle(context.Context) error { return nil }

type BadChan struct {
	Done chan struct{}
}

func (*BadChan) Handle(context.Context) error { return nil }

type BadMapKey struct {
	Weights map[[2]int]float64
}

func (BadMapKey) Handle(context.Context) error { return nil }

type BadComplex struct {
	Inner struct{ Z *complex128 }
}

func (BadComplex) Handle(context.Context) error { return nil }

type Skipped struct {
	Name   string
	Cb     func() `json:"-"`
	notify chan int
}

func (Skipped) Handle(context.Context) error { return nil }

func TestM3Storable(t *testing.T) {
	noPanic(t, "Register", func() {
		r := jobs.NewRegistry()
		if err := r.Register(WithTime{}, Skipped{}); err != nil {
			t.Errorf("Register(WithTime, Skipped) err = %v, want nil (types récursifs, time.Time, json:\"-\" et champs non exportés acceptés)", err)
		}
		cases := []struct {
			job  jobs.Job
			path string
			kind reflect.Kind
		}{
			{BadFunc{}, "Hooks[].OnDone", reflect.Func},
			{&BadChan{}, "Done", reflect.Chan},
			{BadMapKey{}, "Weights", reflect.Map},
			{BadComplex{}, "Inner.Z", reflect.Complex128},
		}
		for _, c := range cases {
			err := jobs.NewRegistry().Register(c.job)
			var fe *jobs.FieldError
			if !errors.As(err, &fe) || !errors.Is(err, jobs.ErrNotStored) {
				t.Errorf("Register(%T) err = %v, want *FieldError qui enveloppe ErrNotStored", c.job, err)
				continue
			}
			if fe.Path != c.path || fe.Kind != c.kind || fe.Job != jobs.Name(c.job) {
				t.Errorf("Register(%T) : FieldError{Job:%q Path:%q Kind:%v}, want Job %q, Path %q, Kind %v", c.job, fe.Job, fe.Path, fe.Kind, jobs.Name(c.job), c.path, c.kind)
			}
		}
	})
}

func TestM3StorableRoundTrip(t *testing.T) {
	noPanic(t, "aller-retour", func() {
		r := jobs.NewRegistry()
		if err := r.Register(WithTime{}); err != nil {
			t.Fatal(err)
		}
		in := WithTime{
			At:   time.Date(2026, 12, 4, 10, 0, 0, 0, time.UTC),
			Wait: 3 * time.Second,
			Tree: Node{Value: 1, Next: &Node{Value: 2}, Kids: []*Node{{Value: 3}}},
			Meta: map[string][]int{"a": {1, 2}},
			ByID: map[int64]string{7: "x"},
		}
		raw, err := r.Encode(in)
		if err != nil {
			t.Fatal(err)
		}
		job, err := r.Decode(raw)
		if err != nil || !reflect.DeepEqual(job, in) {
			t.Errorf("aller-retour = %#v, %v ; want %#v", job, err, in)
		}
	})
}
