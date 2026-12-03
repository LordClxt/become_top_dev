package lab

import (
	"errors"
	"testing"
)

func TestValidConfig(t *testing.T) {
	cfg, err := Parse("# planificateur\nname = relay-eu\n\nworkers= 8\nqueue =mail\n")
	if err != nil {
		t.Fatalf("Parse d'une configuration valide : erreur %v", err)
	}
	if want := (Config{Name: "relay-eu", Workers: 8, Queue: "mail"}); cfg != want {
		t.Fatalf("Parse = %+v ; attendu %+v", cfg, want)
	}
	cfg, err = Parse("name=solo")
	if err != nil || cfg != (Config{Name: "solo", Workers: 4, Queue: "default"}) {
		t.Fatalf("valeurs par défaut : %+v, %v ; attendu workers 4 et queue default", cfg, err)
	}
}

func TestSentinels(t *testing.T) {
	if ErrEmpty == nil || ErrNoName == nil || ErrEmpty == ErrNoName {
		t.Fatal("ErrEmpty et ErrNoName doivent être deux erreurs distinctes, créées avec errors.New")
	}
	if ErrEmpty.Error() != "config: no settings" || ErrNoName.Error() != "config: name is required" {
		t.Fatalf("messages : %q et %q", ErrEmpty.Error(), ErrNoName.Error())
	}
	for _, in := range []string{"", "\n\n", "# seulement\n  # des commentaires\n"} {
		cfg, err := Parse(in)
		if err != ErrEmpty {
			t.Errorf("Parse(%q) : erreur %v ; attendu ErrEmpty (comparée avec ==)", in, err)
		}
		if cfg != (Config{}) {
			t.Errorf("Parse(%q) en erreur doit renvoyer Config{}, pas %+v", in, cfg)
		}
	}
	if _, err := Parse("workers=2\nqueue=pdf"); err != ErrNoName {
		t.Errorf("sans name : erreur %v ; attendu ErrNoName", err)
	}
}

func TestSyntaxErrors(t *testing.T) {
	cases := []struct {
		in   string
		line int
		text string
		msg  string
	}{
		{"name=a\nworkers 4\n", 2, "workers 4", `line 2: expected key=value: "workers 4"`},
		{"name=a\n\n  =oops  \n", 3, "=oops", `line 3: expected key=value: "=oops"`},
		{"name=a\nworkers=zero", 2, "workers=zero", `line 2: workers must be a positive integer: "workers=zero"`},
		{"workers=-1\nname=a", 1, "workers=-1", `line 1: workers must be a positive integer: "workers=-1"`},
		{"name=a\ncolor=blue", 2, "color=blue", `line 2: unknown key "color": "color=blue"`},
	}
	for _, c := range cases {
		cfg, err := Parse(c.in)
		var se *SyntaxError
		if !errors.As(err, &se) {
			t.Errorf("Parse(%q) : erreur %v (%T) ; attendu un *SyntaxError", c.in, err, err)
			continue
		}
		if se.Line != c.line || se.Text != c.text {
			t.Errorf("Parse(%q) : Line %d, Text %q ; attendu %d, %q", c.in, se.Line, se.Text, c.line, c.text)
		}
		if err.Error() != c.msg {
			t.Errorf("Parse(%q) : message %q ; attendu %q", c.in, err.Error(), c.msg)
		}
		if cfg != (Config{}) {
			t.Errorf("Parse(%q) en erreur doit renvoyer Config{}", c.in)
		}
	}
}
