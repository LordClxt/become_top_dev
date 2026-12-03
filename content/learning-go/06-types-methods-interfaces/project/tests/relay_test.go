package lab

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"
)

// ===== Jalon 1 =====

func TestM1ZeroIsUnknown(t *testing.T) {
	var s State
	if s != StateUnknown || s.String() != "unknown" {
		t.Fatalf("la valeur zéro doit être StateUnknown, affichée unknown (obtenu %d, %q)", int(s), s.String())
	}
	all := []State{StateUnknown, StatePending, StateRunning, StateSucceeded, StateFailed}
	for i, st := range all {
		if int(st) != i {
			t.Fatalf("les constantes doivent valoir 0 à 4 dans l'ordre (%v vaut %d)", st, int(st))
		}
	}
}

func TestM1String(t *testing.T) {
	want := map[State]string{StatePending: "pending", StateRunning: "running", StateSucceeded: "succeeded", StateFailed: "failed", State(9): "State(9)"}
	for s, w := range want {
		if got := fmt.Sprint(s); got != w {
			t.Errorf("State(%d) affiché %q, attendu %q", int(s), got, w)
		}
	}
}

func TestM1ParseState(t *testing.T) {
	for _, s := range []State{StatePending, StateRunning, StateSucceeded, StateFailed} {
		got, err := ParseState(strings.ToUpper(s.String()))
		if err != nil || got != s {
			t.Errorf("ParseState(%q) = %v, %v", strings.ToUpper(s.String()), got, err)
		}
	}
	for _, in := range []string{"unknown", "", "done"} {
		got, err := ParseState(in)
		if err == nil || got != StateUnknown || !strings.Contains(err.Error(), fmt.Sprintf("%q", in)) {
			t.Errorf("ParseState(%q) = %v, %v ; attendu StateUnknown et une erreur qui cite %q", in, got, err, in)
		}
	}
}

func TestM1Transitions(t *testing.T) {
	allowed := map[[2]State]bool{
		{StatePending, StateRunning}: true, {StateRunning, StateSucceeded}: true,
		{StateRunning, StateFailed}: true, {StateFailed, StatePending}: true,
	}
	all := []State{StateUnknown, StatePending, StateRunning, StateSucceeded, StateFailed}
	for _, from := range all {
		for _, to := range all {
			if got := from.CanTransition(to); got != allowed[[2]State{from, to}] {
				t.Errorf("%v → %v : CanTransition = %v", from, to, got)
			}
		}
	}
	if !StateSucceeded.IsTerminal() || !StateFailed.IsTerminal() || StateRunning.IsTerminal() || StateUnknown.IsTerminal() {
		t.Error("IsTerminal : seuls succeeded et failed sont terminaux")
	}
}

// ===== Jalon 2 =====

var _ Executor = ExecutorFunc(nil)

// flaky échoue les n premières fois.
func flaky(n int, calls *int) Executor {
	return ExecutorFunc(func(job Job) error {
		*calls++
		if *calls <= n {
			return fmt.Errorf("attempt %d failed", *calls)
		}
		return nil
	})
}

func TestM2ExecutorFunc(t *testing.T) {
	var got string
	e := ExecutorFunc(func(job Job) error { got = job.ID; return nil })
	if err := e.Execute(Job{ID: "j1"}); err != nil || got != "j1" {
		t.Fatalf("ExecutorFunc.Execute doit appeler la fonction (got %q, err %v)", got, err)
	}
}

func TestM2Retry(t *testing.T) {
	calls := 0
	if err := WithRetry(flaky(2, &calls), 3).Execute(Job{ID: "j"}); err != nil || calls != 3 {
		t.Fatalf("échoue deux fois puis réussit : err=%v, %d appels (attendu nil, 3)", err, calls)
	}
	calls = 0
	err := WithRetry(flaky(5, &calls), 3).Execute(Job{ID: "j"})
	if err == nil || err.Error() != "attempt 3 failed" || calls != 3 {
		t.Fatalf("toujours en échec : err=%v, %d appels (attendu la dernière erreur, 3 appels)", err, calls)
	}
	calls = 0
	WithRetry(flaky(5, &calls), 0).Execute(Job{ID: "j"})
	if calls != 1 {
		t.Fatalf("attempts < 1 doit compter comme 1 (%d appels)", calls)
	}
}

func TestM2Logging(t *testing.T) {
	var logs []string
	logf := func(s string) { logs = append(logs, s) }
	boom := errors.New("boom")
	WithLogging(ExecutorFunc(func(Job) error { return nil }), logf).Execute(Job{ID: "a"})
	err := WithLogging(ExecutorFunc(func(Job) error { return boom }), logf).Execute(Job{ID: "b"})
	if err != boom {
		t.Fatalf("WithLogging doit renvoyer l'erreur telle quelle, a renvoyé %v", err)
	}
	want := []string{"start a", "end a: ok", "start b", "end b: boom"}
	if !slices.Equal(logs, want) {
		t.Fatalf("logs %q, attendu %q", logs, want)
	}
}

func TestM2ChainOrder(t *testing.T) {
	var trace []string
	tag := func(name string) func(Executor) Executor {
		return func(next Executor) Executor {
			return ExecutorFunc(func(job Job) error {
				trace = append(trace, name+">")
				err := next.Execute(job)
				trace = append(trace, "<"+name)
				return err
			})
		}
	}
	base := ExecutorFunc(func(Job) error { trace = append(trace, "base"); return nil })
	Chain(base, tag("a"), tag("b")).Execute(Job{ID: "x"})
	want := []string{"a>", "b>", "base", "<b", "<a"}
	if !slices.Equal(trace, want) {
		t.Fatalf("trace %q, attendu %q (le premier décorateur est le plus extérieur)", trace, want)
	}
	if Chain(base) == nil {
		t.Fatal("Chain sans décorateur doit renvoyer l'exécuteur de base")
	}
}

func TestM2LoggingAroundRetry(t *testing.T) {
	var logs []string
	calls := 0
	e := Chain(flaky(1, &calls),
		func(n Executor) Executor { return WithLogging(n, func(s string) { logs = append(logs, s) }) },
		func(n Executor) Executor { return WithRetry(n, 2) })
	if err := e.Execute(Job{ID: "r"}); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(logs, []string{"start r", "end r: ok"}) || calls != 2 {
		t.Fatalf("logs %q, %d appels", logs, calls)
	}
}

// ===== Jalon 3 =====

// emailExec exige un argument "to" : c'est un Executor ET un Validator.
type emailExec struct{ sent *int }

func (e emailExec) Execute(job Job) error { *e.sent++; return nil }
func (e emailExec) Validate(job Job) error {
	if job.Args["to"] == "" {
		return errors.New("email: missing to")
	}
	return nil
}

func TestM3RunValidates(t *testing.T) {
	sent := 0
	st, err := Run(emailExec{&sent}, Job{ID: "e1", Kind: "email"})
	if st != StateFailed || err == nil || sent != 0 {
		t.Fatalf("job invalide : %v, %v, %d envois (attendu failed, une erreur, 0 envoi)", st, err, sent)
	}
	st, err = Run(emailExec{&sent}, Job{ID: "e2", Args: map[string]string{"to": "a@b.c"}})
	if st != StateSucceeded || err != nil || sent != 1 {
		t.Fatalf("job valide : %v, %v, %d envois", st, err, sent)
	}
}

func TestM3DecoratorsDoNotHideValidation(t *testing.T) {
	sent := 0
	var logs []string
	e := Chain(emailExec{&sent},
		func(n Executor) Executor { return WithLogging(n, func(s string) { logs = append(logs, s) }) },
		func(n Executor) Executor { return WithRetry(n, 3) })
	if _, ok := e.(Validator); !ok {
		t.Fatal("un exécuteur décoré doit rester un Validator")
	}
	st, err := Run(e, Job{ID: "e3"})
	if st != StateFailed || err == nil || err.Error() != "email: missing to" {
		t.Fatalf("Run à travers les décorateurs : %v, %v", st, err)
	}
	if sent != 0 || len(logs) != 0 {
		t.Fatalf("un job refusé ne doit pas s'exécuter (%d envois, logs %q)", sent, logs)
	}
}

func TestM3NonValidatorAccepts(t *testing.T) {
	ran := false
	e := WithRetry(ExecutorFunc(func(Job) error { ran = true; return nil }), 2)
	st, err := Run(e, Job{ID: "p"})
	if st != StateSucceeded || err != nil || !ran {
		t.Fatalf("sans validation : %v, %v, exécuté=%v", st, err, ran)
	}
}

func TestM3RunFailure(t *testing.T) {
	boom := errors.New("boom")
	st, err := Run(ExecutorFunc(func(Job) error { return boom }), Job{ID: "f"})
	if st != StateFailed || !errors.Is(err, boom) {
		t.Fatalf("échec d'exécution : %v, %v", st, err)
	}
}

func TestM3SuccessErrorIsReallyNil(t *testing.T) {
	_, err := Run(WithLogging(ExecutorFunc(func(Job) error { return nil }), func(string) {}), Job{ID: "n"})
	if err != nil {
		t.Fatalf("en cas de succès, l'erreur doit être une interface nil, pas %T", err)
	}
}

func TestM3Unwrap(t *testing.T) {
	sent := 0
	base := emailExec{&sent}
	e := WithLogging(WithRetry(base, 2), func(string) {})
	u1, ok := e.(interface{ Unwrap() Executor })
	if !ok {
		t.Fatal("WithLogging doit renvoyer une valeur qui a Unwrap() Executor")
	}
	u2, ok := u1.Unwrap().(interface{ Unwrap() Executor })
	if !ok {
		t.Fatal("WithRetry doit renvoyer une valeur qui a Unwrap() Executor")
	}
	if u2.Unwrap() != Executor(base) {
		t.Fatal("en déroulant les décorateurs, on doit retrouver l'exécuteur de base")
	}
}
