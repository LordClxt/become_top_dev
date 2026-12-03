package lab

import (
	"errors"
	"fmt"
	"math/rand/v2"
	"slices"
	"strings"
	"testing"
)

const relay = `
# Le module github.com/acme/relay
github.com/acme/relay/cmd/relay: github.com/acme/relay/web github.com/acme/relay/internal/config fmt os
github.com/acme/relay/web: github.com/acme/relay/jobs net/http
github.com/acme/relay/jobs: github.com/acme/relay/jobs/internal/codec errors
github.com/acme/relay/jobs/internal/codec: strconv
github.com/acme/relay/jobs/store: github.com/acme/relay/jobs github.com/acme/relay/jobs/internal/codec
github.com/acme/relay/internal/config:
github.com/acme/relay: github.com/acme/relay/jobs
`

func mustParse(t *testing.T, s string) []Package {
	t.Helper()
	p, err := Parse(s)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func TestParse(t *testing.T) {
	got := mustParse(t, "a: b c\n\n  # commentaire\nb:\nc:   d   d \n")
	want := []Package{{"a", []string{"b", "c"}}, {"b", nil}, {"c", []string{"d", "d"}}}
	if len(got) != len(want) {
		t.Fatalf("Parse = %v", got)
	}
	for i := range want {
		if got[i].Path != want[i].Path || !slices.Equal(got[i].Imports, want[i].Imports) {
			t.Fatalf("Parse[%d] = %+v ; attendu %+v", i, got[i], want[i])
		}
	}
	for _, bad := range []string{"a b", ": b", "a b: c"} {
		_, err := Parse("ok:\n" + bad)
		if !errors.Is(err, ErrSyntax) || !strings.HasPrefix(err.Error(), "line 2: ") {
			t.Errorf("Parse(%q) : err = %v ; attendu \"line 2: …\" qui enveloppe ErrSyntax", bad, err)
		}
	}
}

func TestOrderRelay(t *testing.T) {
	got, err := Check("github.com/acme/relay", mustParse(t, relay))
	if err != nil {
		t.Fatal(err)
	}
	want := []string{
		"github.com/acme/relay/internal/config",
		"github.com/acme/relay/jobs/internal/codec",
		"github.com/acme/relay/jobs",
		"github.com/acme/relay",
		"github.com/acme/relay/jobs/store",
		"github.com/acme/relay/web",
		"github.com/acme/relay/cmd/relay",
	}
	if !slices.Equal(got, want) {
		t.Fatalf("ordre =\n%s\nattendu\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

func TestViolations(t *testing.T) {
	src := `
m/a: m/b/internal/x m/ghost m/b/internal/x
m/b: m/b/internal/x
m/b/internal/x: m/b/internal/y/internal/z
m/b/internal/y: m/b/internal/y/internal/z
m/b/internal/y/internal/z:
m/b/c: m/b/internal/x m/b/internal/y/internal/z
m/b:
m/internal: m/internal/deep
m/internal/deep:
m/z: m/internal m/internalx
m/internalx:
m: m/internal
`
	_, err := Check("m", mustParse(t, src))
	want := []string{
		"m/a imports m/b/internal/x: use of internal package not allowed",
		"m/a imports m/ghost: no such package",
		"m/b/c imports m/b/internal/y/internal/z: use of internal package not allowed",
		"m/b/internal/x imports m/b/internal/y/internal/z: use of internal package not allowed",
		"m/b: duplicate package",
	}
	if err == nil {
		t.Fatal("Check : aucune erreur")
	}
	if got := strings.Split(err.Error(), "\n"); !slices.Equal(got, want) {
		t.Fatalf("erreurs =\n%s\nattendu\n%s", err, strings.Join(want, "\n"))
	}
	for _, target := range []error{ErrInternal, ErrMissing, ErrDuplicate} {
		if !errors.Is(err, target) {
			t.Errorf("errors.Is(err, %v) = false", target)
		}
	}
	if errors.Is(err, ErrCycle) {
		t.Error("pas de cycle ici")
	}
}

func TestCycles(t *testing.T) {
	cases := []struct{ src, want string }{
		{"m/a: m/b\nm/b: m/c\nm/c: m/a\n", "m/a -> m/b -> m/c -> m/a"},
		{"m/x: m/y\nm/y: m/b\nm/a: m/b\nm/b: m/c\nm/c: m/b\n", "m/b -> m/c -> m/b"},
		{"m/self: m/self fmt\n", "m/self -> m/self"},
		{"m/a: m/d m/b\nm/b: m/c\nm/c: m/a\nm/d:\n", "m/a -> m/b -> m/c -> m/a"},
	}
	for _, c := range cases {
		_, err := Check("m", mustParse(t, c.src))
		if !errors.Is(err, ErrCycle) || err.Error() != c.want+": import cycle not allowed" {
			t.Errorf("Check(%q) : err = %v ; attendu %q", c.src, err, c.want+": import cycle not allowed")
		}
	}
}

func TestExternalAndEmpty(t *testing.T) {
	got, err := Check("example.com/app", []Package{
		{"example.com/app", []string{"example.com/application", "fmt", "github.com/x/internal/y"}},
	})
	if err != nil || !slices.Equal(got, []string{"example.com/app"}) {
		t.Fatalf("Check = %v, %v : example.com/application est hors du module", got, err)
	}
	got, err = Check("m", nil)
	if err != nil || len(got) != 0 {
		t.Fatalf("Check(m, nil) = %v, %v", got, err)
	}
}

func TestDoesNotMutate(t *testing.T) {
	pkgs := []Package{{"m/a", []string{"m/c", "m/b"}}, {"m/b", nil}, {"m/c", nil}}
	if _, err := Check("m", pkgs); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(pkgs[0].Imports, []string{"m/c", "m/b"}) {
		t.Fatal("Check a modifié les imports reçus")
	}
}

// refOrder : à chaque étape, le plus petit chemin dont tous les imports sont déjà placés.
func refOrder(deps map[string][]string) []string {
	var out []string
	placed := map[string]bool{}
	for len(out) < len(deps) {
		var best string
		found := false
		for p, ds := range deps {
			if placed[p] {
				continue
			}
			ok := true
			for _, d := range ds {
				if !placed[d] {
					ok = false
				}
			}
			if ok && (!found || p < best) {
				best, found = p, true
			}
		}
		if !found {
			return nil
		}
		placed[best] = true
		out = append(out, best)
	}
	return out
}

func TestRandomGraphs(t *testing.T) {
	r := rand.New(rand.NewPCG(9, 27))
	for n := range 400 {
		size := 2 + r.IntN(14)
		names := r.Perm(size)
		deps := map[string][]string{}
		var pkgs []Package
		for i := range size {
			p := fmt.Sprintf("m/p%02d", names[i])
			var imps []string
			for j := range size {
				// Un DAG par construction (i importe des j > i), plus parfois une arête retour.
				if j > i && r.IntN(4) == 0 || n%3 == 0 && j < i && r.IntN(40) == 0 {
					imps = append(imps, fmt.Sprintf("m/p%02d", names[j]))
				}
			}
			imps = append(imps, "fmt")
			pkgs = append(pkgs, Package{p, imps})
			for _, imp := range imps {
				if imp != "fmt" && !slices.Contains(deps[p], imp) {
					deps[p] = append(deps[p], imp)
				}
			}
			if deps[p] == nil {
				deps[p] = []string{}
			}
		}
		got, err := Check("m", pkgs)
		want := refOrder(deps)
		if want == nil {
			if !errors.Is(err, ErrCycle) {
				t.Fatalf("graphe %d avec cycle : err = %v", n, err)
			}
			cyc := strings.Split(strings.TrimSuffix(err.Error(), ": import cycle not allowed"), " -> ")
			if len(cyc) < 2 || cyc[0] != cyc[len(cyc)-1] {
				t.Fatalf("graphe %d : cycle mal formé %q", n, err)
			}
			for k := 0; k+1 < len(cyc); k++ {
				if !slices.Contains(deps[cyc[k]], cyc[k+1]) {
					t.Fatalf("graphe %d : %s n'importe pas %s (cycle %q)", n, cyc[k], cyc[k+1], err)
				}
			}
			continue
		}
		if err != nil || !slices.Equal(got, want) {
			t.Fatalf("graphe %d : Check = %v, %v ; attendu %v", n, got, err, want)
		}
	}
}
