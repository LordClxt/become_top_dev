package lab

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"runtime"
	"strings"
	"testing"
)

var ErrTimeout = errors.New("upstream timeout")

// ---- Jalon 1 ----

func TestM1JobError(t *testing.T) {
	err := fmt.Errorf("worker 2: %w", &JobError{JobID: "j1", Attempt: 2, Err: ErrTimeout})
	if err.Error() != "worker 2: job j1 (attempt 2): upstream timeout" {
		t.Fatalf("message %q", err.Error())
	}
	if !errors.Is(err, ErrTimeout) {
		t.Fatal("JobError doit exposer l'erreur qu'il enveloppe")
	}
	je, ok := errors.AsType[*JobError](err)
	if !ok || je.Attempt != 2 {
		t.Fatal("le *JobError doit être trouvable dans l'arbre")
	}
}

func TestM1Permanent(t *testing.T) {
	if Permanent(nil) != nil {
		t.Fatal("Permanent(nil) doit renvoyer nil")
	}
	base := &fs.PathError{Op: "open", Path: "job.json", Err: fs.ErrNotExist}
	p := fmt.Errorf("load: %w", Permanent(base))
	if !errors.Is(p, ErrPermanent) {
		t.Error("errors.Is(Permanent(err), ErrPermanent) doit être vrai")
	}
	if !errors.Is(p, fs.ErrNotExist) {
		t.Error("l'erreur d'origine doit rester trouvable sous Permanent")
	}
	if pe, ok := errors.AsType[*fs.PathError](p); !ok || pe.Path != "job.json" {
		t.Error("errors.AsType doit retrouver le *fs.PathError sous Permanent")
	}
	if p.Error() != "load: open job.json: file does not exist" {
		t.Errorf("Permanent ne doit pas changer le message : %q", p.Error())
	}
	if errors.Is(ErrTimeout, ErrPermanent) {
		t.Error("une erreur ordinaire n'est pas permanente")
	}
}

func TestM1IsRetryable(t *testing.T) {
	cases := []struct {
		err  error
		want bool
	}{
		{nil, false},
		{ErrTimeout, true},
		{fmt.Errorf("call: %w", ErrTimeout), true},
		{Permanent(ErrTimeout), false},
		{fmt.Errorf("x: %w", Permanent(errors.New("bad payload"))), false},
		{fmt.Errorf("x: %w", context.Canceled), false},
		{context.DeadlineExceeded, true},
	}
	for _, c := range cases {
		if got := IsRetryable(c.err); got != c.want {
			t.Errorf("IsRetryable(%v) = %v ; attendu %v", c.err, got, c.want)
		}
	}
}

// ---- Jalon 2 ----

func TestM2SafeRun(t *testing.T) {
	ctx := context.Background()
	if err := SafeRun(ctx, func(context.Context) error { return nil }); err != nil {
		t.Fatalf("SafeRun d'un succès : %v", err)
	}
	if err := SafeRun(ctx, func(context.Context) error { return ErrTimeout }); err != ErrTimeout {
		t.Fatalf("SafeRun doit renvoyer l'erreur du job telle quelle : %v", err)
	}
	var err error
	func() {
		defer func() {
			if p := recover(); p != nil {
				t.Fatalf("SafeRun a laissé passer une panique : %v", p)
			}
		}()
		err = SafeRun(ctx, func(context.Context) error {
			var m map[string]int
			m["x"] = 1
			return nil
		})
	}()
	pe, ok := errors.AsType[*PanicError](err)
	if !ok {
		t.Fatalf("SafeRun d'un job qui panique : %v (%T) ; attendu un *PanicError", err, err)
	}
	if err.Error() != "panic: assignment to entry in nil map" {
		t.Errorf("message %q", err.Error())
	}
	if !strings.Contains(string(pe.Stack), "relay_test.go") {
		t.Error("Stack doit contenir la pile au moment de la panique (runtime/debug.Stack)")
	}
	if _, ok := errors.AsType[runtime.Error](err); !ok {
		t.Error("une panique du runtime est une runtime.Error : PanicError doit l'exposer avec Unwrap")
	}
	err = SafeRun(ctx, func(context.Context) error { panic(ErrTimeout) })
	if !errors.Is(err, ErrTimeout) {
		t.Error("panic(err) : l'erreur doit rester trouvable sous le *PanicError")
	}
	err = SafeRun(ctx, func(context.Context) error { panic("boom") })
	if pe, ok := errors.AsType[*PanicError](err); !ok || pe.Value != "boom" || errors.Unwrap(err) != nil {
		t.Errorf("panic(\"boom\") : %v ; attendu un *PanicError de valeur \"boom\", sans erreur enveloppée", err)
	}
}

// ---- Jalon 3 ----

func counter(results ...error) (func(context.Context) error, *int) {
	n := 0
	return func(context.Context) error {
		n++
		if n <= len(results) {
			return results[n-1]
		}
		return nil
	}, &n
}

func TestM3Retry(t *testing.T) {
	ctx := context.Background()
	fn, n := counter(ErrTimeout, ErrTimeout)
	if err := Retry(ctx, "j1", 5, fn); err != nil || *n != 3 {
		t.Fatalf("deux échecs puis un succès : %v après %d appels ; attendu nil après 3", err, *n)
	}
	fn, n = counter(ErrTimeout, ErrTimeout, ErrTimeout)
	err := Retry(ctx, "j2", 3, fn)
	if *n != 3 || err == nil {
		t.Fatalf("trois échecs : %v après %d appels", err, *n)
	}
	if err.Error() != "job j2 (attempt 1): upstream timeout\njob j2 (attempt 2): upstream timeout\njob j2 (attempt 3): upstream timeout" {
		t.Errorf("message %q ; attendu une ligne par tentative", err.Error())
	}
	fn, n = counter(ErrTimeout, Permanent(errors.New("bad payload")), ErrTimeout)
	err = Retry(ctx, "j3", 5, fn)
	if *n != 2 || !errors.Is(err, ErrPermanent) || !errors.Is(err, ErrTimeout) {
		t.Errorf("erreur permanente à la 2ᵉ tentative : %d appels, %v ; attendu 2 appels et les deux erreurs", *n, err)
	}
	fn, n = counter(ErrTimeout)
	if err := Retry(ctx, "j4", 0, fn); *n != 1 || err == nil {
		t.Errorf("attempts = 0 : %d appels ; attendu 1", *n)
	}
	calls := 0
	func() {
		defer func() {
			if p := recover(); p != nil {
				t.Fatalf("Retry a laissé passer une panique : %v (utilise SafeRun)", p)
			}
		}()
		err = Retry(ctx, "j5", 5, func(context.Context) error { calls++; panic("bug") })
	}()
	if calls != 1 {
		t.Errorf("une panique est un bug : %d appels ; attendu 1 (pas de nouvel essai)", calls)
	}
	if je, ok := errors.AsType[*JobError](err); !ok || je.JobID != "j5" || je.Attempt != 1 {
		t.Errorf("la panique doit être enveloppée dans un *JobError : %v", err)
	}
	if _, ok := errors.AsType[*PanicError](err); !ok {
		t.Error("le *PanicError doit rester trouvable")
	}
}

func TestM3RunAll(t *testing.T) {
	ctx := context.Background()
	okFn, _ := counter()
	flaky, _ := counter(ErrTimeout)
	broken, _ := counter(Permanent(errors.New("bad payload")))
	jobs := map[string]func(context.Context) error{"a": okFn, "b": flaky, "c": broken}
	err := RunAll(ctx, jobs, []string{"a", "b", "c"}, 3)
	if err == nil || err.Error() != "job c (attempt 1): bad payload" {
		t.Fatalf("RunAll = %v ; attendu seulement l'échec de c", err)
	}
	ok1, _ := counter()
	ok2, _ := counter()
	if err := RunAll(ctx, map[string]func(context.Context) error{"x": ok1, "y": ok2}, []string{"x", "y"}, 2); err != nil {
		t.Fatalf("tous les jobs réussissent : %v (%T) ; attendu nil", err, err)
	}
}
