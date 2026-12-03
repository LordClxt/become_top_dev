package lab

import (
	"fmt"
	"strings"
	"testing"
)

func TestZeroValueIsUnknown(t *testing.T) {
	var l Level
	if l != LevelUnknown {
		t.Fatalf("la valeur zéro de Level vaut %d, attendu LevelUnknown", int(l))
	}
	if int(LevelDebug) != 1 || int(LevelError) != 4 {
		t.Fatalf("LevelDebug=%d LevelError=%d, attendu 1 et 4", int(LevelDebug), int(LevelError))
	}
}

func TestLevelString(t *testing.T) {
	cases := map[Level]string{
		LevelUnknown: "unknown", LevelDebug: "debug", LevelInfo: "info",
		LevelWarn: "warn", LevelError: "error", Level(42): "Level(42)",
	}
	for l, want := range cases {
		if got := l.String(); got != want {
			t.Errorf("Level(%d).String() = %q, attendu %q", int(l), got, want)
		}
	}
	if got := fmt.Sprint(LevelWarn); got != "warn" {
		t.Errorf("fmt.Sprint(LevelWarn) = %q : Level doit satisfaire fmt.Stringer", got)
	}
}

func TestParseLevel(t *testing.T) {
	ok := map[string]Level{"debug": LevelDebug, "INFO": LevelInfo, "  Warn ": LevelWarn, "error": LevelError}
	for in, want := range ok {
		got, err := ParseLevel(in)
		if err != nil || got != want {
			t.Errorf("ParseLevel(%q) = %v, %v ; attendu %v, nil", in, got, err, want)
		}
	}
	for _, in := range []string{"warning", "", "unknown", "Level(2)"} {
		got, err := ParseLevel(in)
		if err == nil {
			t.Errorf("ParseLevel(%q) : erreur attendue", in)
			continue
		}
		if got != LevelUnknown {
			t.Errorf("ParseLevel(%q) renvoie %v avec l'erreur, attendu LevelUnknown", in, got)
		}
		if !strings.Contains(err.Error(), fmt.Sprintf("%q", in)) {
			t.Errorf("l'erreur %q doit citer le texte reçu entre guillemets", err)
		}
	}
}

func TestParseRoundTrip(t *testing.T) {
	for _, l := range []Level{LevelDebug, LevelInfo, LevelWarn, LevelError} {
		got, err := ParseLevel(l.String())
		if err != nil || got != l {
			t.Errorf("ParseLevel(%q) = %v, %v", l.String(), got, err)
		}
	}
}

func TestEnabled(t *testing.T) {
	cases := []struct {
		l, min Level
		want   bool
	}{
		{LevelError, LevelWarn, true},
		{LevelWarn, LevelWarn, true},
		{LevelDebug, LevelInfo, false},
		{LevelUnknown, LevelDebug, false},
		{LevelError, LevelUnknown, false},
	}
	for _, c := range cases {
		if got := c.l.Enabled(c.min); got != c.want {
			t.Errorf("%v.Enabled(%v) = %v, attendu %v", c.l, c.min, got, c.want)
		}
	}
}

func TestPermValues(t *testing.T) {
	if PermRead != 1 || PermWrite != 2 || PermAdmin != 4 {
		t.Fatalf("PermRead=%d PermWrite=%d PermAdmin=%d, attendu 1, 2, 4", PermRead, PermWrite, PermAdmin)
	}
}

func TestPermHas(t *testing.T) {
	p := PermRead | PermAdmin
	if !p.Has(PermRead) || !p.Has(PermAdmin) || p.Has(PermWrite) {
		t.Errorf("Has incorrect pour read|admin")
	}
	if !p.Has(PermRead | PermAdmin) {
		t.Errorf("p.Has(PermRead|PermAdmin) doit être vrai")
	}
	if p.Has(PermRead | PermWrite) {
		t.Errorf("p.Has(PermRead|PermWrite) doit être faux : write manque")
	}
}

func TestPermString(t *testing.T) {
	cases := map[Perm]string{
		0: "none", PermRead: "read", PermRead | PermAdmin: "read|admin",
		PermAdmin | PermWrite | PermRead: "read|write|admin",
	}
	for p, want := range cases {
		if got := fmt.Sprint(p); got != want {
			t.Errorf("Perm(%d) affiche %q, attendu %q", uint8(p), got, want)
		}
	}
}
