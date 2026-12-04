package inspect_test

import (
	"reflect"
	"testing"

	"relay/inspect"
)

type Token string

type Worker struct {
	Name     string
	Queue    string `reset:"true"`
	Done     int    `reset:"true"`
	attempts int    `reset:"true"`
	Password string `secret:"true"`
	APIKey   Token  `secret:"true"`
	note     string `secret:"true"`
}

func noPanic(t *testing.T, name string, f func()) {
	t.Helper()
	defer func() {
		if r := recover(); r != nil {
			t.Errorf("%s : panique %q", name, r)
		}
	}()
	f()
}

func TestFields(t *testing.T) {
	w := Worker{Name: "w1", Queue: "mail", Done: 3, attempts: 2}
	want := []inspect.Field{{"Name", "w1"}, {"Queue", "mail"}, {"Done", "3"}, {"Password", ""}, {"APIKey", ""}}
	noPanic(t, "Fields(struct)", func() {
		if got := inspect.Fields(w); !reflect.DeepEqual(got, want) {
			t.Errorf("Fields(w) = %v, want %v", got, want)
		}
	})
	noPanic(t, "Fields(&struct)", func() {
		if got := inspect.Fields(&w); !reflect.DeepEqual(got, want) {
			t.Errorf("Fields(&w) = %v, want %v", got, want)
		}
	})
	var nilW *Worker
	n := 3
	for name, v := range map[string]any{"nil": nil, "*Worker nil": nilW, "int": 3, "*int": &n, "slice": []int{1}} {
		noPanic(t, "Fields("+name+")", func() {
			if got := inspect.Fields(v); got != nil {
				t.Errorf("Fields(%s) = %v, want nil", name, got)
			}
		})
	}
}

func TestIsNil(t *testing.T) {
	var p *Worker
	var s []int
	var m map[string]int
	var f func()
	var ch chan int
	var e error
	var boxed any = p
	cases := []struct {
		name string
		v    any
		want bool
	}{
		{"nil", nil, true}, {"*Worker nil", p, true}, {"interface contenant un pointeur nil", boxed, true},
		{"slice nil", s, true}, {"map nil", m, true}, {"func nil", f, true}, {"chan nil", ch, true},
		{"error nil", e, true}, {"0", 0, false}, {"chaîne vide", "", false}, {"Worker{}", Worker{}, false},
		{"slice vide", []int{}, false}, {"&Worker{}", &Worker{}, false}, {"false", false, false},
	}
	for _, c := range cases {
		noPanic(t, "IsNil("+c.name+")", func() {
			if got := inspect.IsNil(c.v); got != c.want {
				t.Errorf("IsNil(%s) = %v, want %v", c.name, got, c.want)
			}
		})
	}
}

func TestReset(t *testing.T) {
	w := Worker{Name: "w1", Queue: "mail", Done: 3, attempts: 2}
	noPanic(t, "Reset", func() {
		if err := inspect.Reset(&w); err != nil {
			t.Fatalf("Reset: %v", err)
		}
		if w.Queue != "" || w.Done != 0 || w.Name != "w1" {
			t.Errorf("après Reset : %+v (Queue et Done à zéro, Name intact)", w)
		}
		if w.attempts != 2 {
			t.Errorf("attempts = %d : un champ non exporté ne doit pas être touché", w.attempts)
		}
	})
	noPanic(t, "Reset(struct par valeur)", func() {
		if err := inspect.Reset(w); err == nil {
			t.Error("Reset(w) par valeur : want une erreur")
		}
	})
}

func TestRedact(t *testing.T) {
	w := Worker{Password: "hunter2", APIKey: "tok-abc", note: "private"}
	noPanic(t, "Redact", func() {
		inspect.Redact(&w)
	})
	if w.Password != "***" {
		t.Errorf("Password = %q, want ***", w.Password)
	}
	if w.APIKey != "***" {
		t.Errorf("APIKey = %q, want *** : son type s'appelle Token, mais son kind est string", w.APIKey)
	}
	if w.note != "private" {
		t.Errorf("note = %q : champ non exporté, à laisser", w.note)
	}
}
