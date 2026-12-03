package lab

import (
	"errors"
	"fmt"
	"slices"
	"testing"
)

var ErrTimeout = errors.New("db timeout")

func saver(failing map[string]error) (func(Row) error, *[]string) {
	var saved []string
	return func(r Row) error {
		if err := failing[r.JobID]; err != nil {
			return err
		}
		saved = append(saved, r.JobID)
		return nil
	}, &saved
}

func sample() []Row {
	return []Row{
		{Line: 2, JobID: "a", Priority: 3},
		{Line: 3, JobID: "", Priority: 9},
		{Line: 4, JobID: "c", Priority: 1},
		{Line: 5, JobID: "d", Priority: 2},
	}
}

func TestImportSuccessIsNil(t *testing.T) {
	save, saved := saver(nil)
	err := Import("ok.csv", []Row{{2, "a", 1}, {3, "b", 5}}, save)
	if err != nil {
		t.Fatalf("import sans erreur : %v (%T) ; attendu une erreur vraiment nil", err, err)
	}
	if !slices.Equal(*saved, []string{"a", "b"}) {
		t.Fatalf("lignes enregistrées : %v", *saved)
	}
}

func TestImportCollectsEverything(t *testing.T) {
	save, saved := saver(map[string]error{"c": ErrTimeout})
	err := Import("jobs.csv", sample(), save)
	if !slices.Equal(*saved, []string{"a", "d"}) {
		t.Fatalf("lignes enregistrées : %v ; attendu [a d] (continuer après une erreur)", *saved)
	}
	var ie *ImportError
	if !errors.As(err, &ie) {
		t.Fatalf("erreur %v (%T) ; attendu un *ImportError", err, err)
	}
	if ie.File != "jobs.csv" || len(ie.Errs) != 2 {
		t.Fatalf("ImportError{File: %q, %d erreurs} ; attendu jobs.csv et 2 erreurs (lignes 3 et 4)", ie.File, len(ie.Errs))
	}
	if err.Error() != "import jobs.csv: 2 errors" {
		t.Fatalf("message %q ; attendu \"import jobs.csv: 2 errors\"", err.Error())
	}
	want := []string{
		"line 3: missing job id\npriority 9: priority must be between 1 and 5",
		"line 4: db timeout",
	}
	for i, e := range ie.Errs {
		if e.Error() != want[i] {
			t.Errorf("erreur n°%d : %q ; attendu %q", i, e.Error(), want[i])
		}
	}
	one := Import("one.csv", []Row{{7, "x", 0}}, save)
	if one == nil || one.Error() != "import one.csv: 1 error" {
		t.Errorf("une seule erreur : %v ; attendu \"import one.csv: 1 error\"", one)
	}
}

func TestIsFindsEveryCause(t *testing.T) {
	save, _ := saver(map[string]error{"c": ErrTimeout})
	err := fmt.Errorf("nightly: %w", Import("jobs.csv", sample(), save))
	for _, target := range []error{ErrMissingID, ErrPriority, ErrTimeout} {
		if !errors.Is(err, target) {
			t.Errorf("errors.Is(err, %q) = false : l'erreur doit rester dans l'arbre (%%w, Unwrap)", target)
		}
	}
	if errors.Is(err, errors.New("db timeout")) {
		t.Error("errors.Is ne doit pas trouver une autre erreur au même texte")
	}
}

func TestFlatten(t *testing.T) {
	if Flatten(nil) != nil {
		t.Fatal("Flatten(nil) doit renvoyer nil")
	}
	save, _ := saver(map[string]error{"c": ErrTimeout})
	err := fmt.Errorf("nightly: %w", Import("jobs.csv", sample(), save))
	got := Flatten(err)
	if want := []error{ErrMissingID, ErrPriority, ErrTimeout}; !slices.Equal(got, want) {
		t.Fatalf("Flatten = %v ; attendu %v (feuilles, en profondeur)", got, want)
	}
	a, b, c, d := errors.New("a"), errors.New("b"), errors.New("c"), errors.New("d")
	tree := errors.Join(fmt.Errorf("x: %w, y: %w", a, b), fmt.Errorf("plain: %v", c), errors.Join(d))
	if got := Flatten(tree); len(got) != 4 || got[0] != a || got[1] != b || got[2].Error() != "plain: c" || got[3] != d {
		t.Fatalf("Flatten d'un arbre mixte = %v ; attendu [a b plain: c d]", got)
	}
	if got := Flatten(c); len(got) != 1 || got[0] != c {
		t.Fatalf("Flatten d'une feuille = %v ; attendu [c]", got)
	}
}
