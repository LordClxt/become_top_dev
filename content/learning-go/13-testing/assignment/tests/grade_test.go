package calc

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"testing"
)

// --- Exercice 1 et 2 : le code corrigé -----------------------------------

func TestGradeCalcFixed(t *testing.T) {
	if got, err := Calc(Input{"*", 6, 7}); got != 42 || err != nil {
		t.Errorf("Calc(6 * 7) = %d, %v ; want 42", got, err)
	}
	func() {
		defer func() {
			if p := recover(); p != nil {
				t.Errorf("Calc(1 / 0) panique : %v", p)
			}
		}()
		if _, err := Calc(Input{"/", 1, 0}); !errors.Is(err, ErrDivByZero) {
			t.Errorf("Calc(1 / 0) : err = %v, want ErrDivByZero", err)
		}
	}()
}

func TestGradeParseFixed(t *testing.T) {
	for _, in := range []string{"", "+", "+\n1", "+\n1\n2\n3"} {
		func() {
			defer func() {
				if p := recover(); p != nil {
					t.Errorf("Parse(%q) panique : %v", in, p)
				}
			}()
			if _, err := Parse([]byte(in)); !errors.Is(err, ErrSyntax) {
				t.Errorf("Parse(%q) : err = %v, want ErrSyntax", in, err)
			}
		}()
	}
}

func TestGradeNoRace(t *testing.T) {
	s := NewServer()
	var wg sync.WaitGroup
	for range 4 {
		wg.Go(func() {
			for range 50 {
				rec := httptest.NewRecorder()
				s.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/calc", strings.NewReader("+\n1\n1")))
				rec = httptest.NewRecorder()
				s.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/stats", nil))
			}
		})
	}
	wg.Wait()
	rec := httptest.NewRecorder()
	s.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/stats", nil))
	if body := rec.Body.String(); body != `{"+":200}` {
		t.Errorf("GET /stats = %s ; want {\"+\":200}", body)
	}
}

// --- Exercice 1 : tes tests, sur le code de référence ---------------------

var refMutants = []mutant{
	{"+ devient -", "app.go", "return in.A + in.B, nil", "return in.A - in.B, nil"},
	{"* devient + (le bug du livre)", "app.go", "return in.A * in.B, nil", "return in.A + in.B, nil"},
	{"la soustraction est inversée", "app.go", "return in.A - in.B, nil", "return in.B - in.A, nil"},
	{"/ devient *", "app.go", "return in.A / in.B, nil", "return in.A * in.B, nil"},
	{"la division par zéro n'est plus vérifiée", "app.go", "if in.B == 0 {", "if in.B == -1 {"},
	{"un opérateur inconnu donne 0 sans erreur", "app.go", `return 0, fmt.Errorf("%w: %q", ErrUnknownOp, in.Op)`, "return 0, nil"},
	{"une entrée invalide donne 500 au lieu de 400", "app.go", "in, err := Parse(data)\n\tif err != nil {\n\t\thttp.Error(w, err.Error(), http.StatusBadRequest)", "in, err := Parse(data)\n\tif err != nil {\n\t\thttp.Error(w, err.Error(), http.StatusInternalServerError)"},
	{"les opérations ne sont plus comptées", "app.go", "s.stats[in.Op]++", "s.stats[in.Op] += 0"},
	{"GET /calc est accepté", "app.go", "if r.Method != http.MethodPost {", "if r.Method == http.MethodDelete {"},
	{"Parse accepte plus de trois lignes", "parser.go", "if len(lines) != 3 {", "if len(lines) < 3 {"},
	{"Parse ignore une erreur sur le second nombre", "parser.go", `return Input{}, fmt.Errorf("%w: second number: %v", ErrSyntax, err)`, `return Input{Op: "+"}, nil`},
	{"Parse garde les espaces autour de l'opérateur", "parser.go", "Op: strings.TrimSpace(lines[0])", "Op: lines[0]"},
}

func referenceCopy(t *testing.T, m *mutant) string {
	t.Helper()
	dir := copyModule(t, []string{"app_test.go"})
	for _, f := range []string{"parser.go", "app.go"} {
		b, err := os.ReadFile(filepath.Join("testdata", "reference_"+f+".txt"))
		if err != nil {
			t.Fatal(err)
		}
		src := string(b)
		if m != nil && m.file == f {
			if !strings.Contains(src, m.old) {
				t.Fatalf("mutant %q introuvable", m.name)
			}
			src = strings.Replace(src, m.old, m.new, 1)
		}
		if err := os.WriteFile(filepath.Join(dir, f), []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

var coverRe = regexp.MustCompile(`coverage: ([\d.]+)% of statements`)

func TestGradeYourTests(t *testing.T) {
	ok, out := goTest(t, referenceCopy(t, nil), "-cover")
	if !ok {
		t.Fatalf("tes tests (app_test.go) échouent sur le code de référence. Ils ne doivent utiliser que Parse, Calc, Input, NewServer, ServeHTTP et les erreurs exportées :\n%s", out)
	}
	m := coverRe.FindStringSubmatch(out)
	if m == nil {
		t.Fatalf("couverture introuvable :\n%s", out)
	}
	if c, _ := strconv.ParseFloat(m[1], 64); c < 80 {
		t.Errorf("tes tests couvrent %.1f %% du code de référence ; il en faut au moins 80 %%", c)
	}
	for i := range refMutants {
		mu := &refMutants[i]
		ok, out := goTest(t, referenceCopy(t, mu))
		switch {
		case buildFailed(out):
			t.Errorf("mutant %q : la compilation échoue\n%s", mu.name, out)
		case ok:
			t.Errorf("mutant survivant : %s", mu.name)
		}
	}
}

// --- Exercice 3 : la cible de fuzz ----------------------------------------

func TestGradeFuzz(t *testing.T) {
	src, err := os.ReadFile("parser_fuzz_test.go")
	if err != nil || !strings.Contains(string(src), "func(t *testing.T, data []byte)") {
		t.Fatal("garde FuzzParse avec f.Fuzz(func(t *testing.T, data []byte) { … })")
	}
	// Sur le Parse d'origine, sans vérification du nombre de lignes, ta cible doit échouer.
	bug := referenceCopy(t, nil)
	b, _ := os.ReadFile(filepath.Join(bug, "parser.go"))
	b = []byte(strings.Replace(string(b), "if len(lines) != 3 {", "if false {", 1))
	os.WriteFile(filepath.Join(bug, "parser.go"), b, 0o644)
	os.Remove(filepath.Join(bug, "app_test.go"))
	pf, _ := os.ReadFile("parser_fuzz_test.go")
	os.WriteFile(filepath.Join(bug, "parser_fuzz_test.go"), pf, 0o644)
	bdir := filepath.Join(bug, "testdata", "fuzz", "FuzzParse")
	os.MkdirAll(bdir, 0o755)
	os.WriteFile(filepath.Join(bdir, "short"), []byte("go test fuzz v1\n[]byte(\"+\\n1\")\n"), 0o644)
	if ok, out := goTest(t, bug, "-run=^FuzzParse$"); ok || buildFailed(out) {
		t.Errorf("ta cible ne voit pas le bug d'origine de Parse (panique sur \"+\\n1\") : elle doit appeler Parse sur data\n%s", out)
	}
	if testing.Short() {
		return
	}
	dir := copyModule(t, []string{"parser.go", "app.go", "parser_fuzz_test.go"})
	// Avec le Parse d'origine, ta cible doit échouer sur l'entrée qui le fait paniquer.
	cdir := filepath.Join(dir, "testdata", "fuzz", "FuzzParse")
	os.MkdirAll(cdir, 0o755)
	os.WriteFile(filepath.Join(cdir, "short"), []byte("go test fuzz v1\n[]byte(\"+\\n1\")\n"), 0o644)
	if ok, out := goTest(t, dir, "-run=^FuzzParse$"); !ok {
		t.Fatalf("ta cible échoue sur ton code avec l'entrée \"+\\n1\" :\n%s", out)
	}
	ok, out := goTest(t, dir, "-run=^$", "-fuzz=^FuzzParse$", "-fuzztime=6s")
	if !ok {
		found, _ := filepath.Glob(filepath.Join(cdir, "*"))
		for _, f := range found {
			b, _ := os.ReadFile(f)
			t.Logf("%s", b)
		}
		if len(out) > 3000 {
			out = out[:3000]
		}
		t.Errorf("en 6 secondes, le fuzzer a trouvé une entrée qui casse Parse ou ta cible :\n%s", out)
	}
}
