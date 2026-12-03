package lab

import (
	"errors"
	"io"
	"log"
	"os"
	"testing"
)

func TestMain(m *testing.M) {
	log.SetOutput(io.Discard)
	os.Exit(m.Run())
}

func TestValidJobIsQueued(t *testing.T) {
	q := &Queue{Cap: 10}
	got := Handle(q, Job{ID: "j1", Priority: 3})
	want := Result{Status: 202, Message: "queued"}
	if got != want {
		t.Fatalf("job valide : %+v, attendu %+v", got, want)
	}
	if q.Len() != 1 {
		t.Fatalf("le job valide doit être en file (Len = %d)", q.Len())
	}
}

func TestValidateReturnsNilInterface(t *testing.T) {
	if err := Validate(Job{ID: "j1", Priority: 1}); err != nil {
		t.Fatalf("Validate d'un job valide doit renvoyer une interface nil, pas %T", err)
	}
}

func TestInvalidJobIs422(t *testing.T) {
	q := &Queue{Cap: 10}
	cases := map[Job]string{
		{ID: "", Priority: 3}:   "id: required",
		{ID: "j2", Priority: 9}: "priority: must be between 1 and 5",
	}
	for j, msg := range cases {
		got := Handle(q, j)
		want := Result{Status: 422, Message: msg}
		if got != want {
			t.Errorf("job %+v : %+v, attendu %+v", j, got, want)
		}
	}
	if q.Len() != 0 {
		t.Errorf("un job invalide ne doit pas entrer en file")
	}
}

func TestValidationErrorIsInspectable(t *testing.T) {
	var verr *ValidationError
	if !errors.As(Validate(Job{ID: "j", Priority: 0}), &verr) || verr.Field != "priority" {
		t.Fatal("Validate doit renvoyer un *ValidationError sur le champ priority")
	}
}

func TestFullQueueIs503WithRetry(t *testing.T) {
	q := &Queue{Cap: 1}
	Handle(q, Job{ID: "a", Priority: 1})
	got := Handle(q, Job{ID: "b", Priority: 1})
	want := Result{Status: 503, Retry: true, Message: "queue full"}
	if got != want {
		t.Fatalf("file pleine : %+v, attendu %+v", got, want)
	}
	if err := q.Enqueue(Job{ID: "c", Priority: 1}); err != ErrQueueFull {
		t.Fatalf("Enqueue sur une file pleine doit renvoyer ErrQueueFull, pas %v", err)
	}
}

func TestOtherErrorsAre500(t *testing.T) {
	got := classify(errors.New("disk on fire"))
	want := Result{Status: 500, Message: "internal error"}
	if got != want {
		t.Fatalf("erreur inconnue : %+v, attendu %+v", got, want)
	}
}
