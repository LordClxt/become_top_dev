package lab

import (
	"errors"
	"strings"
	"testing"
	"time"
)

var (
	_ JobStore = (*MemStore)(nil)
	_ Logger   = LoggerFunc(nil)
)

// fakeStore est un faux JobStore : il compte les enregistrements et peut échouer.
type fakeStore struct {
	jobs    map[string]Job
	saves   int
	failErr error
}

func (f *fakeStore) Get(id string) (Job, bool) { j, ok := f.jobs[id]; return j, ok }
func (f *fakeStore) Save(j Job) error {
	if f.failErr != nil {
		return f.failErr
	}
	f.saves++
	f.jobs[j.ID] = j
	return nil
}

var frozen = time.Date(2026, 12, 3, 6, 30, 0, 0, time.UTC)

func setup(jobs ...Job) (*Service, *fakeStore, *[]string) {
	st := &fakeStore{jobs: map[string]Job{}}
	for _, j := range jobs {
		st.jobs[j.ID] = j
	}
	var logs []string
	svc := NewService(st, LoggerFunc(func(m string) { logs = append(logs, m) }), func() time.Time { return frozen })
	return svc, st, &logs
}

func TestRetryFailedJob(t *testing.T) {
	svc, st, logs := setup(Job{ID: "j1", Status: "failed", Attempts: 1})
	if err := svc.Retry("j1"); err != nil {
		t.Fatalf("Retry : %v", err)
	}
	j := st.jobs["j1"]
	if j.Status != "queued" || j.Attempts != 2 || !j.UpdatedAt.Equal(frozen) {
		t.Fatalf("job après Retry : %+v", j)
	}
	if st.saves != 1 {
		t.Fatalf("%d enregistrements, attendu 1", st.saves)
	}
	if len(*logs) != 1 || (*logs)[0] != "retry j1 (attempt 2)" {
		t.Fatalf("logs %q", *logs)
	}
}

func TestRetryUnknownJob(t *testing.T) {
	svc, st, logs := setup()
	err := svc.Retry("nope")
	if err == nil || !strings.Contains(err.Error(), `"nope"`) {
		t.Fatalf("erreur %v : doit citer \"nope\"", err)
	}
	if st.saves != 0 || len(*logs) != 0 {
		t.Fatal("rien ne doit être enregistré ni logué")
	}
}

func TestRetryNotFailed(t *testing.T) {
	svc, st, logs := setup(Job{ID: "j2", Status: "done", Attempts: 1})
	if err := svc.Retry("j2"); err == nil {
		t.Fatal("relancer un job terminé doit échouer")
	}
	if st.saves != 0 || len(*logs) != 0 || st.jobs["j2"].Status != "done" {
		t.Fatal("un job terminé ne doit pas être modifié")
	}
}

func TestRetrySaveError(t *testing.T) {
	svc, st, logs := setup(Job{ID: "j3", Status: "failed"})
	boom := errors.New("db down")
	st.failErr = boom
	if err := svc.Retry("j3"); !errors.Is(err, boom) {
		t.Fatalf("Retry doit renvoyer l'erreur d'enregistrement, a renvoyé %v", err)
	}
	if len(*logs) != 0 {
		t.Fatalf("rien ne doit être logué après un échec : %q", *logs)
	}
}

func TestServicesAreIsolated(t *testing.T) {
	a, sa, _ := setup(Job{ID: "j", Status: "failed"})
	_, sb, _ := setup(Job{ID: "j", Status: "failed"})
	if err := a.Retry("j"); err != nil {
		t.Fatal(err)
	}
	if sa.jobs["j"].Status != "queued" || sb.jobs["j"].Status != "failed" {
		t.Fatal("chaque service doit utiliser son propre stockage")
	}
}

func TestMemStore(t *testing.T) {
	m := NewMemStore()
	if _, ok := m.Get("x"); ok {
		t.Fatal("stockage neuf : Get doit renvoyer false")
	}
	m.Save(Job{ID: "x", Status: "failed"})
	m.Save(Job{ID: "x", Status: "queued"})
	j, ok := m.Get("x")
	if !ok || j.Status != "queued" {
		t.Fatalf("Get après Save : %+v, %v", j, ok)
	}
	j.Status = "hacked"
	if again, _ := m.Get("x"); again.Status != "queued" {
		t.Fatal("modifier la copie renvoyée par Get ne doit pas changer le stockage")
	}
}

func TestMemStoreWithService(t *testing.T) {
	m := NewMemStore()
	m.Save(Job{ID: "d1", Status: "failed"})
	var got []string
	svc := NewService(m, LoggerFunc(func(s string) { got = append(got, s) }), func() time.Time { return frozen })
	if err := svc.Retry("d1"); err != nil {
		t.Fatal(err)
	}
	if j, _ := m.Get("d1"); j.Status != "queued" || len(got) != 1 {
		t.Fatalf("mode démo : %+v, logs %q", j, got)
	}
}
