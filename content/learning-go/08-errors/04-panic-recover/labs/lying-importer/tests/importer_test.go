package lab

import (
	"io"
	"log"
	"os"
	"testing"
)

func TestMain(m *testing.M) {
	log.SetOutput(io.Discard)
	os.Exit(m.Run())
}

type memStore struct {
	saved map[string]int
}

func (s *memStore) Save(id string, p int) error {
	if _, ok := s.saved[id]; ok {
		return ErrDuplicate
	}
	s.saved[id] = p
	return nil
}

type brokenStore struct{ idx map[string]int } // map nil : Save panique

func (s *brokenStore) Save(id string, p int) error {
	s.idx[id] = p
	return nil
}

func handle(t *testing.T, s Store, body string) (res Result) {
	t.Helper()
	defer func() {
		if p := recover(); p != nil {
			t.Fatalf("Handle a laissé passer une panique : %v", p)
		}
	}()
	return Handle(s, body)
}

func TestValidImport(t *testing.T) {
	s := &memStore{saved: map[string]int{}}
	got := handle(t, s, "a,1\n\nb, 5\nc,3\n")
	if want := (Result{200, "imported 3 jobs"}); got != want {
		t.Fatalf("import valide : %+v ; attendu %+v", got, want)
	}
	if len(s.saved) != 3 {
		t.Fatalf("%d jobs enregistrés ; attendu 3", len(s.saved))
	}
	if n, err := Import(&memStore{saved: map[string]int{}}, "x,2"); n != 1 || err != nil {
		t.Fatalf("Import d'une ligne valide = %d, %v ; attendu 1, nil", n, err)
	}
}

func TestInvalidRowIs422(t *testing.T) {
	cases := map[string]Result{
		"a,1\nb\n":     {422, "line 2: invalid row: expected id,priority"},
		"a,1\nb,9\n":   {422, `line 2: invalid row: priority "9"`},
		"\n\n ,3\n":    {422, "line 3: invalid row: expected id,priority"},
		"a,1\nb,two\n": {422, `line 2: invalid row: priority "two"`},
	}
	for body, want := range cases {
		if got := handle(t, &memStore{saved: map[string]int{}}, body); got != want {
			t.Errorf("body %q : %+v ; attendu %+v", body, got, want)
		}
	}
}

func TestDuplicateIs409(t *testing.T) {
	s := &memStore{saved: map[string]int{"b": 2}}
	got := handle(t, s, "a,1\nb,2\nc,3\n")
	if want := (Result{409, "duplicate job after 1 imported"}); got != want {
		t.Fatalf("doublon : %+v ; attendu %+v", got, want)
	}
}

func TestPanicIs500(t *testing.T) {
	got := handle(t, &brokenStore{}, "a,1\n")
	if want := (Result{500, "internal error"}); got != want {
		t.Fatalf("store qui panique : %+v ; attendu %+v", got, want)
	}
}
