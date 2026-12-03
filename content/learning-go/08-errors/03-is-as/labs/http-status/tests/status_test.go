package lab

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"
)

var db = map[string]Post{"7": {ID: "7", Title: "Hello"}}

func TestLoadPostSuccess(t *testing.T) {
	p, err := LoadPost(context.Background(), db, "7")
	if err != nil {
		t.Fatalf("LoadPost(7) : erreur %v ; attendu nil (le defer ne doit envelopper que les erreurs)", err)
	}
	if p.Title != "Hello" {
		t.Fatalf("LoadPost(7) = %+v", p)
	}
}

func TestRespond(t *testing.T) {
	_, notFound := LoadPost(context.Background(), db, "9")
	ctx, cancel := context.WithDeadline(context.Background(), time.Now().Add(-time.Second))
	defer cancel()
	_, timeout := LoadPost(ctx, db, "7")
	invalid := fmt.Errorf("create post: %w", &ValidationError{Fields: map[string]string{"title": "required", "body": "too short"}})
	library := errors.New("search: connection refused")
	cases := []struct {
		name   string
		err    error
		status int
		body   string
	}{
		{"nil", nil, 200, "ok"},
		{"introuvable enveloppé", fmt.Errorf("handler: %w", notFound), 404, "post 9 not found"},
		{"validation", invalid, 422, "invalid fields: body, title"},
		{"sentinelle avec statut", fmt.Errorf("delete post 7: %w", ErrForbidden), 403, "forbidden"},
		{"erreur de bibliothèque avec statut", fmt.Errorf("search: %w", &WithStatus{Status: 503, Err: library}), 503, "search: connection refused"},
		{"délai dépassé enveloppé", timeout, 504, "gateway timeout"},
		{"erreur inconnue", fmt.Errorf("db: %w", errors.New("disk full")), 500, "internal server error"},
		{"statut dans un Join", errors.Join(errors.New("audit failed"), notFound), 404, "post 9 not found"},
	}
	for _, c := range cases {
		status, body := Respond(c.err)
		if status != c.status || body != c.body {
			t.Errorf("%s : Respond = %d %q ; attendu %d %q", c.name, status, body, c.status, c.body)
		}
	}
}

func TestContextIsKept(t *testing.T) {
	_, err := LoadPost(context.Background(), db, "9")
	if err == nil || err.Error() != "load post 9: post 9 not found" {
		t.Fatalf("message %v ; attendu \"load post 9: post 9 not found\"", err)
	}
	if nf, ok := errors.AsType[*NotFoundError](err); !ok || nf.ID != "9" {
		t.Fatal("le *NotFoundError doit rester dans l'arbre")
	}
	lib := errors.New("connection refused")
	ws := fmt.Errorf("x: %w", &WithStatus{Status: 503, Err: lib})
	if !errors.Is(ws, lib) {
		t.Fatal("WithStatus doit exposer l'erreur qu'il enveloppe (Unwrap)")
	}
}

func TestFamilyIs(t *testing.T) {
	_, err := LoadPost(context.Background(), db, "9")
	if !errors.Is(err, &NotFoundError{Resource: "post"}) {
		t.Error("errors.Is(err, &NotFoundError{Resource: \"post\"}) doit reconnaître tout post introuvable")
	}
	if !errors.Is(err, &NotFoundError{Resource: "post", ID: "9"}) {
		t.Error("même ressource et même ID : doit correspondre")
	}
	if errors.Is(err, &NotFoundError{Resource: "post", ID: "8"}) || errors.Is(err, &NotFoundError{Resource: "user"}) {
		t.Error("autre ID ou autre ressource : ne doit pas correspondre")
	}
	if errors.Is(err, ErrForbidden) {
		t.Error("une cible d'un autre type ne doit pas correspondre")
	}
}

func TestSentinelIdentity(t *testing.T) {
	if ErrForbidden == nil || !errors.Is(fmt.Errorf("x: %w", ErrForbidden), ErrForbidden) {
		t.Fatal("ErrForbidden doit être une erreur, reconnue par errors.Is")
	}
	if sc, ok := ErrForbidden.(StatusCoder); !ok || sc.StatusCode() != 403 {
		t.Fatal("ErrForbidden doit avoir une méthode StatusCode qui renvoie 403")
	}
}
