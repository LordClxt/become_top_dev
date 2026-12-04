package lab

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestTimeoutMiddleware(t *testing.T) {
	var deadline time.Time
	var hasDeadline bool
	var err error
	h := Timeout(80)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		deadline, hasDeadline = r.Context().Deadline()
		select {
		case <-r.Context().Done():
			err = r.Context().Err()
		case <-time.After(time.Second):
		}
	}))
	start := time.Now()
	h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", "/", nil))
	if !hasDeadline {
		t.Fatal("le handler ne voit aucune échéance dans r.Context()")
	}
	if d := deadline.Sub(start); d < 60*time.Millisecond || d > 120*time.Millisecond {
		t.Errorf("échéance à %v du début, attendu environ 80ms", d)
	}
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("err = %v, attendu context.DeadlineExceeded", err)
	}
	// Le middleware garde les valeurs du contexte d'origine.
	type k struct{}
	var seen any
	h2 := Timeout(1000)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { seen = r.Context().Value(k{}) }))
	req := httptest.NewRequest("GET", "/", nil)
	h2.ServeHTTP(httptest.NewRecorder(), req.WithContext(context.WithValue(req.Context(), k{}, "v")))
	if seen != "v" {
		t.Error("le contexte du middleware doit envelopper r.Context(), pas repartir de Background")
	}
}

func seq(nums ...int) func() int {
	i := 0
	return func() int {
		n := nums[i%len(nums)]
		i++
		return n
	}
}

func TestSumUntilNumber(t *testing.T) {
	r := SumUntil(context.Background(), seq(5, 10, 1234, 7), 1234)
	if r != (Result{Sum: 1249, Iterations: 3, Reason: "number reached"}) {
		t.Errorf("SumUntil = %+v, attendu {Sum:1249 Iterations:3 Reason:number reached}", r)
	}
}

func TestSumUntilTimeout(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Millisecond)
	defer cancel()
	calls := 0
	next := func() int { calls++; return 1 }
	start := time.Now()
	r := SumUntil(ctx, next, 1234)
	if d := time.Since(start); d > 300*time.Millisecond {
		t.Fatalf("SumUntil a tourné %v avec un contexte de 30ms", d.Round(time.Millisecond))
	}
	if r.Reason != "timeout" || r.Iterations == 0 || r.Sum != r.Iterations || r.Iterations != calls {
		t.Errorf("SumUntil = %+v (appels : %d) ; attendu Reason timeout et Sum = Iterations = appels", r, calls)
	}
	done, c := context.WithCancel(context.Background())
	c()
	if r := SumUntil(done, next, 1234); r.Iterations != 0 || r.Reason != "timeout" {
		t.Errorf("contexte déjà terminé : %+v, attendu aucune itération", r)
	}
}

func TestLevels(t *testing.T) {
	var buf bytes.Buffer
	Out = &buf
	var ctxs []context.Context
	h := LevelMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctxs = append(ctxs, r.Context())
	}))
	for _, q := range []string{"debug", "info", "", "trace", "DEBUG"} {
		h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", "/?log_level="+q, nil))
	}
	wantLevel := []Level{Debug, Info, "", "", ""}
	for i, ctx := range ctxs {
		l, ok := LevelFromContext(ctx)
		if l != wantLevel[i] || ok != (wantLevel[i] != "") {
			t.Errorf("requête %d : LevelFromContext = %q, %v ; attendu %q", i, l, ok, wantLevel[i])
		}
	}
	for i, ctx := range ctxs {
		Log(ctx, Debug, "d"+string(rune('0'+i)))
		Log(ctx, Info, "i"+string(rune('0'+i)))
	}
	if got := strings.Fields(buf.String()); strings.Join(got, " ") != "d0 i0 i1" {
		t.Errorf("messages écrits : %q, attendu [d0 i0 i1]", got)
	}
	ctx := context.WithValue(context.Background(), "level", Debug)
	if _, ok := LevelFromContext(ctx); ok {
		t.Error("une clé chaîne \"level\" d'un autre package ne doit pas être lue comme ton niveau")
	}
}
