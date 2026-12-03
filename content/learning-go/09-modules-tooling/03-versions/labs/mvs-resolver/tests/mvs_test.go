package lab

import (
	"errors"
	"fmt"
	"slices"
	"testing"
)

func TestIsValid(t *testing.T) {
	for _, v := range []string{"v0.0.0", "v1.2.3", "v10.20.30", "v1.4.0-beta1", "v1.0.0-rc.1", "v2.0.0-alpha.0.x"} {
		if !IsValid(v) {
			t.Errorf("IsValid(%q) = false", v)
		}
	}
	for _, v := range []string{"", "1.2.3", "v1.2", "v1.2.3.4", "v01.2.3", "v1.02.3", "v1.2.3-", "v1.2.3-01", "v1.2.3-a..b", "va.b.c", "v1.2.3-é"} {
		if IsValid(v) {
			t.Errorf("IsValid(%q) = true", v)
		}
	}
}

func TestCompare(t *testing.T) {
	order := []string{"v0.9.9", "v1.0.0-alpha", "v1.0.0-alpha.1", "v1.0.0-alpha.beta", "v1.0.0-beta", "v1.0.0-beta.2", "v1.0.0-beta.11", "v1.0.0-rc.1", "v1.0.0", "v1.2.0", "v1.10.0", "v2.0.0"}
	for i := range order {
		for j := range order {
			want := 0
			if i < j {
				want = -1
			} else if i > j {
				want = 1
			}
			if got := Compare(order[i], order[j]); got != want {
				t.Errorf("Compare(%s, %s) = %d ; attendu %d", order[i], order[j], got, want)
			}
		}
	}
	if Compare("nope", "v0.0.0") != -1 || Compare("v0.0.0", "nope") != 1 || Compare("x", "y") != 0 {
		t.Error("une version invalide doit être plus ancienne que toute version valide")
	}
}

func TestCheckPath(t *testing.T) {
	ok := [][2]string{{"example.com/tax", "v1.4.0"}, {"example.com/tax", "v0.3.0"}, {"example.com/tax/v2", "v2.0.0"}, {"example.com/tax/v12", "v12.1.0-rc.1"}, {"example.com/devtools", "v1.0.0"}}
	for _, c := range ok {
		if err := CheckPath(c[0], c[1]); err != nil {
			t.Errorf("CheckPath(%s, %s) = %v", c[0], c[1], err)
		}
	}
	bad := [][2]string{{"example.com/tax", "v2.0.0"}, {"example.com/tax/v2", "v1.0.0"}, {"example.com/tax/v2", "v3.1.0"}, {"example.com/tax/v1", "v1.0.0"}}
	for _, c := range bad {
		if err := CheckPath(c[0], c[1]); !errors.Is(err, ErrPathMajor) {
			t.Errorf("CheckPath(%s, %s) = %v ; attendu ErrPathMajor", c[0], c[1], err)
		}
	}
	if err := CheckPath("example.com/tax", "2.0.0"); err == nil || errors.Is(err, ErrPathMajor) {
		t.Errorf("version invalide : %v", err)
	}
}

func m(s string) Module {
	for i := len(s) - 1; i >= 0; i-- {
		if s[i] == '@' {
			return Module{s[:i], s[i+1:]}
		}
	}
	panic(s)
}

func mods(ss ...string) []Module {
	var out []Module
	for _, s := range ss {
		out = append(out, m(s))
	}
	return out
}

func show(l []Module) string { return fmt.Sprint(l) }

func TestBuildListBook(t *testing.T) {
	// L'exemple du livre : A, B et C demandent D en v1.1.0, v1.2.0 et v1.2.3.
	g := Graph{
		m("app@"):     mods("a@v1.0.0", "b@v1.0.0", "c@v1.0.0"),
		m("a@v1.0.0"): mods("d@v1.1.0"),
		m("b@v1.0.0"): mods("d@v1.2.0"),
		m("c@v1.0.0"): mods("d@v1.2.3"),
		m("d@v1.1.0"): nil,
		m("d@v1.2.0"): nil,
		m("d@v1.2.3"): nil,
		m("d@v1.3.0"): nil, // existe, mais personne ne la demande
	}
	got, err := BuildList(m("app@"), g)
	want := mods("app@", "a@v1.0.0", "b@v1.0.0", "c@v1.0.0", "d@v1.2.3")
	if err != nil || !slices.Equal(got, want) {
		t.Fatalf("BuildList = %s, %v ; attendu %s", show(got), err, show(want))
	}
}

func TestBuildListOrdering(t *testing.T) {
	// Comparer des chaînes donnerait v1.9.0 > v1.10.0 ; et une pré-version précède la finale.
	g := Graph{
		m("app@"):           mods("a@v1.0.0", "b@v1.0.0", "c@v1.0.0"),
		m("a@v1.0.0"):       mods("lib@v1.9.0", "rc@v1.0.0"),
		m("b@v1.0.0"):       mods("lib@v1.10.0", "rc@v1.0.0-rc.2"),
		m("c@v1.0.0"):       mods("lib@v1.2.0"),
		m("lib@v1.9.0"):     nil,
		m("lib@v1.10.0"):    nil,
		m("lib@v1.2.0"):     nil,
		m("rc@v1.0.0"):      nil,
		m("rc@v1.0.0-rc.2"): nil,
	}
	got, err := BuildList(m("app@"), g)
	want := mods("app@", "a@v1.0.0", "b@v1.0.0", "c@v1.0.0", "lib@v1.10.0", "rc@v1.0.0")
	if err != nil || !slices.Equal(got, want) {
		t.Fatalf("BuildList = %s, %v ; attendu %s", show(got), err, show(want))
	}
}

func TestBuildListTransitive(t *testing.T) {
	// Les exigences d'une version dépassée comptent aussi : x arrive par p@v1.0.0.
	// Les cycles entre modules sont permis ; v2 est un autre module.
	g := Graph{
		m("app@"):          mods("p@v1.0.0", "e@v1.0.0", "tax@v1.1.0", "tax/v2@v2.0.0"),
		m("p@v1.0.0"):      mods("x@v1.5.0"),
		m("p@v1.1.0"):      mods("e@v1.0.0"),
		m("e@v1.0.0"):      mods("p@v1.1.0", "app@v0.9.0"),
		m("x@v1.5.0"):      nil,
		m("tax@v1.1.0"):    nil,
		m("tax/v2@v2.0.0"): mods("tax@v1.0.0"),
		m("tax@v1.0.0"):    nil,
	}
	got, err := BuildList(m("app@"), g)
	want := mods("app@", "e@v1.0.0", "p@v1.1.0", "tax@v1.1.0", "tax/v2@v2.0.0", "x@v1.5.0")
	if err != nil || !slices.Equal(got, want) {
		t.Fatalf("BuildList = %s, %v ; attendu %s", show(got), err, show(want))
	}
}

func TestBuildListExclude(t *testing.T) {
	// Depuis Go 1.16, une exigence vers une version exclue est ignorée (vérifié avec Go 1.27).
	g := Graph{
		m("app@"):     mods("a@v1.0.0", "b@v1.0.0", "c@v1.0.0"),
		m("a@v1.0.0"): mods("d@v1.1.0"),
		m("b@v1.0.0"): mods("d@v1.2.3"),
		m("c@v1.0.0"): mods("d@v1.2.0"),
		m("d@v1.1.0"): nil,
		m("d@v1.2.0"): nil,
		m("d@v1.2.3"): mods("boom@v1.0.0"),
	}
	got, err := BuildList(m("app@"), g, m("d@v1.2.3"))
	want := mods("app@", "a@v1.0.0", "b@v1.0.0", "c@v1.0.0", "d@v1.2.0")
	if err != nil || !slices.Equal(got, want) {
		t.Fatalf("BuildList(exclude d@v1.2.3) = %s, %v ; attendu %s", show(got), err, show(want))
	}
}

func TestBuildListMissing(t *testing.T) {
	g := Graph{
		m("app@"):     mods("a@v1.0.0"),
		m("a@v1.0.0"): mods("ghost@v0.1.0"),
	}
	_, err := BuildList(m("app@"), g)
	if !errors.Is(err, ErrMissing) {
		t.Fatalf("err = %v ; attendu ErrMissing", err)
	}
	if err != nil && err.Error() != "ghost@v0.1.0: missing go.mod" {
		t.Errorf("message = %q ; attendu \"ghost@v0.1.0: missing go.mod\"", err.Error())
	}
}
