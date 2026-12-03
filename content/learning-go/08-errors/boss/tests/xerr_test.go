package lab

import (
	"errors"
	"fmt"
	"go/parser"
	"go/token"
	"io/fs"
	"math/rand"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestNoErrorsImport(t *testing.T) {
	files, _ := filepath.Glob("*.go")
	for _, f := range files {
		if strings.HasSuffix(f, "_test.go") {
			continue
		}
		ast, err := parser.ParseFile(token.NewFileSet(), f, nil, parser.ImportsOnly)
		if err != nil {
			t.Fatal(err)
		}
		for _, imp := range ast.Imports {
			if imp.Path.Value == `"errors"` {
				t.Fatalf("%s importe le package errors : tout le boss consiste à s'en passer", f)
			}
		}
	}
}

// ---- types de test ----

type codeErr struct{ Codes []int } // non comparable

func (c codeErr) Error() string { return fmt.Sprint("codes ", c.Codes) }
func (c codeErr) Is(target error) bool {
	o, ok := target.(codeErr)
	return ok && slices.Equal(c.Codes, o.Codes)
}

type resErr struct {
	Res  string
	Code int
}

func (r *resErr) Error() string { return fmt.Sprintf("%s: %d", r.Res, r.Code) }
func (r *resErr) Is(target error) bool {
	o, ok := target.(*resErr)
	return ok && (o.Res == "" || o.Res == r.Res) && (o.Code == 0 || o.Code == r.Code)
}

type wrapper struct {
	Msg string
	Err error
}

func (w wrapper) Error() string { return w.Msg + ": " + w.Err.Error() }
func (w wrapper) Unwrap() error { return w.Err }

type nilWrapper struct{} // Unwrap renvoie nil

func (nilWrapper) Error() string { return "nil wrapper" }
func (nilWrapper) Unwrap() error { return nil }

type multi struct{ errs []error }

func (m multi) Error() string   { return fmt.Sprintf("%d errors", len(m.errs)) }
func (m multi) Unwrap() []error { return m.errs }

type legacy struct{ Code int } // se convertit en *resErr via As

func (l legacy) Error() string { return fmt.Sprintf("legacy %d", l.Code) }
func (l legacy) As(target any) bool {
	if p, ok := target.(**resErr); ok {
		*p = &resErr{Res: "legacy", Code: l.Code}
		return true
	}
	return false
}

var (
	ErrA = errors.New("a")
	ErrB = errors.New("b")
	ErrC = errors.New("c")
)

// ---- tests ciblés ----

func TestJoin(t *testing.T) {
	if Join() != nil || Join(nil, nil) != nil {
		t.Fatal("Join sans erreur non nil doit renvoyer nil")
	}
	j := Join(ErrA, nil, ErrB)
	if j.Error() != "a\nb" {
		t.Fatalf("Join(a, nil, b).Error() = %q ; attendu \"a\\nb\"", j.Error())
	}
	u, ok := j.(interface{ Unwrap() []error })
	if !ok || !slices.Equal(u.Unwrap(), []error{ErrA, ErrB}) {
		t.Fatal("Join doit exposer Unwrap() []error sans les nil")
	}
	if !errors.Is(j, ErrB) {
		t.Fatal("la bibliothèque standard doit pouvoir parcourir ton Join")
	}
	if Join(ErrA).Error() != "a" {
		t.Fatal("Join d'une seule erreur : même message")
	}
}

func TestIsBasics(t *testing.T) {
	deep := fmt.Errorf("top: %w", Join(ErrA, wrapper{"mid", fmt.Errorf("x: %w, y: %w", ErrB, &resErr{"db", 503})}))
	checks := []struct {
		target error
		want   bool
	}{
		{ErrA, true}, {ErrB, true}, {ErrC, false},
		{&resErr{Res: "db"}, true}, {&resErr{Code: 503}, true}, {&resErr{"cache", 503}, false},
		{codeErr{[]int{1}}, false},
	}
	for _, c := range checks {
		if got := Is(deep, c.target); got != c.want {
			t.Errorf("Is(deep, %v) = %v ; attendu %v", c.target, got, c.want)
		}
	}
	if !Is(nil, nil) || Is(nil, ErrA) || Is(ErrA, nil) {
		t.Error("cas nil : Is(nil, nil) vrai, sinon faux")
	}
	nc := fmt.Errorf("w: %w", codeErr{[]int{1, 2}})
	func() {
		defer func() {
			if p := recover(); p != nil {
				t.Fatalf("Is a paniqué sur un type non comparable : %v", p)
			}
		}()
		if !Is(nc, codeErr{[]int{1, 2}}) || Is(nc, codeErr{[]int{2}}) {
			t.Error("codeErr : la méthode Is doit être utilisée")
		}
		if Is(codeErr{[]int{3}}, ErrA) || Is(ErrA, codeErr{[]int{3}}) {
			t.Error("comparaisons avec un type non comparable : faux, sans panique")
		}
	}()
	if Is(nilWrapper{}, ErrA) || !Is(nilWrapper{}, nilWrapper{}) {
		t.Error("un Unwrap qui renvoie nil termine la branche")
	}
}

func TestAsType(t *testing.T) {
	_, err := os.Open("/nope/relay.conf")
	deep := fmt.Errorf("load: %w", Join(ErrA, wrapper{"read", err}))
	pe, ok := AsType[*fs.PathError](deep)
	if !ok || pe.Path != "/nope/relay.conf" {
		t.Fatalf("AsType[*fs.PathError] = %v, %v", pe, ok)
	}
	w, ok := AsType[wrapper](deep)
	if !ok || w.Msg != "read" {
		t.Fatalf("AsType[wrapper] = %+v, %v", w, ok)
	}
	if _, ok := AsType[*resErr](deep); ok {
		t.Fatal("AsType[*resErr] ne doit rien trouver")
	}
	r, ok := AsType[*resErr](fmt.Errorf("x: %w", legacy{42}))
	if !ok || r.Res != "legacy" || r.Code != 42 {
		t.Fatalf("une méthode As(any) bool doit être utilisée : %+v, %v", r, ok)
	}
	if _, ok := AsType[interface {
		error
		StatusCode() int
	}](deep); ok {
		t.Fatal("aucune erreur de l'arbre n'a StatusCode()")
	}
	if te, ok := AsType[interface {
		error
		Timeout() bool
	}](deep); !ok || te.Timeout() {
		t.Fatal("AsType avec une interface : le *fs.PathError a une méthode Timeout() (qui renvoie false)")
	}
	if e, ok := AsType[error](nil); ok || e != nil {
		t.Fatal("AsType sur nil : zéro, false")
	}
}

func TestAll(t *testing.T) {
	tree := fmt.Errorf("top: %w", Join(ErrA, multi{[]error{ErrB, nil, wrapper{"w", ErrC}}}))
	var got []string
	for e := range All(tree) {
		got = append(got, e.Error())
	}
	want := []string{"top: a\n3 errors", "a\n3 errors", "a", "3 errors", "b", "w: c", "c"}
	if !slices.Equal(got, want) {
		t.Fatalf("All = %q ;\nattendu %q", got, want)
	}
	n := 0
	func() {
		defer func() {
			if p := recover(); p != nil {
				t.Fatalf("break dans range All a paniqué : %v", p)
			}
		}()
		for range All(tree) {
			n++
			if n == 3 {
				break
			}
		}
	}()
	if n != 3 {
		t.Fatalf("%d tours ; attendu 3", n)
	}
	for range All(nil) {
		t.Fatal("All(nil) ne doit rien produire")
	}
}

func TestFormat(t *testing.T) {
	tree := fmt.Errorf("top: %w", Join(ErrA, wrapper{"w", ErrC}))
	want := "*fmt.wrapError: top: a | w: c\n" +
		"  *lab.joined: a | w: c\n" +
		"    *errors.errorString: a\n" +
		"    lab.wrapper: w: c\n" +
		"      *errors.errorString: c\n"
	got := Format(tree)
	// Le nom du type de Join dépend de ton implémentation : on le neutralise.
	lines := strings.Split(got, "\n")
	if len(lines) > 1 {
		if i := strings.Index(lines[1], ": "); i > 0 {
			lines[1] = "  *lab.joined" + lines[1][i:]
		}
	}
	if strings.Join(lines, "\n") != want {
		t.Fatalf("Format =\n%s\nattendu\n%s", got, want)
	}
	if Format(nil) != "" {
		t.Fatal("Format(nil) doit renvoyer une chaîne vide")
	}
}

// ---- comparaison avec la bibliothèque standard sur des arbres aléatoires ----

func randomTree(r *rand.Rand, depth int, leaves []error) error {
	if depth == 0 || r.Intn(4) == 0 {
		return leaves[r.Intn(len(leaves))]
	}
	switch r.Intn(5) {
	case 0:
		return fmt.Errorf("w%d: %w", r.Intn(9), randomTree(r, depth-1, leaves))
	case 1:
		return fmt.Errorf("m: %w + %w", randomTree(r, depth-1, leaves), randomTree(r, depth-1, leaves))
	case 2:
		kids := make([]error, r.Intn(4))
		for i := range kids {
			if r.Intn(5) > 0 {
				kids[i] = randomTree(r, depth-1, leaves)
			}
		}
		if j := Join(kids...); j != nil {
			return j
		}
		return leaves[0]
	case 3:
		return wrapper{"wr", randomTree(r, depth-1, leaves)}
	default:
		return multi{[]error{randomTree(r, depth-1, leaves), nil, randomTree(r, depth-1, leaves)}}
	}
}

func TestMatchesStandardLibrary(t *testing.T) {
	r := rand.New(rand.NewSource(1))
	leaves := []error{ErrA, ErrB, &resErr{"db", 503}, &resErr{"cache", 404}, codeErr{[]int{7}}, legacy{9}, nilWrapper{}}
	targets := []error{ErrA, ErrB, ErrC, &resErr{Res: "db"}, &resErr{Code: 404}, &resErr{"db", 404}, codeErr{[]int{7}}, codeErr{[]int{8}}, nilWrapper{}}
	for i := range 3000 {
		tree := randomTree(r, 5, leaves)
		for _, target := range targets {
			if got, want := Is(tree, target), errors.Is(tree, target); got != want {
				t.Fatalf("arbre n°%d, cible %v : Is = %v, errors.Is = %v\n%s", i, target, got, want, Format(tree))
			}
		}
		g1, ok1 := AsType[*resErr](tree)
		w1, okw := errors.AsType[*resErr](tree)
		if ok1 != okw || (ok1 && *g1 != *w1) {
			t.Fatalf("arbre n°%d : AsType[*resErr] = %v, %v ; errors.AsType = %v, %v\n%s", i, g1, ok1, w1, okw, Format(tree))
		}
		g2, ok2 := AsType[codeErr](tree)
		w2, okw2 := errors.AsType[codeErr](tree)
		if ok2 != okw2 || (ok2 && !slices.Equal(g2.Codes, w2.Codes)) {
			t.Fatalf("arbre n°%d : AsType[codeErr] diffère de errors.AsType", i)
		}
	}
}
