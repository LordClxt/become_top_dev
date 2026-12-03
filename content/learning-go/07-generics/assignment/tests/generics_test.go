package lab

import (
	"fmt"
	"slices"
	"testing"
	"time"
)

type Score int

func TestDouble(t *testing.T) {
	if got := Double(21); got != 42 {
		t.Errorf("Double(21) = %d ; attendu 42", got)
	}
	if got := Double(1.25); got != 2.5 {
		t.Errorf("Double(1.25) = %g ; attendu 2.5", got)
	}
	if got := Double(float32(0.5)); got != 1 {
		t.Errorf("Double(float32(0.5)) = %g ; attendu 1", got)
	}
	if got := Double(uint8(200)); got != 144 {
		t.Errorf("Double(uint8(200)) = %d ; attendu 144 (l'arithmétique de uint8 boucle)", got)
	}
	var s Score = 7
	if got := Double(s); got != 14 {
		t.Errorf("Double(Score(7)) = %d ; attendu 14", got)
	}
	if got := Double(1500 * time.Millisecond); got != 3*time.Second {
		t.Errorf("Double(1.5s) = %v ; attendu 3s (time.Duration est un int64)", got)
	}
}

func TestPrintable(t *testing.T) {
	if got := Celsius(21.5).String(); got != "21.5°C" {
		t.Errorf("Celsius(21.5).String() = %q", got)
	}
	if got := Priority(3).String(); got != "P3" {
		t.Errorf("Priority(3).String() = %q", got)
	}
	if got := Describe(Celsius(21.5)); got != "21.5°C (21.5)" {
		t.Errorf("Describe(Celsius(21.5)) = %q ; attendu \"21.5°C (21.5)\"", got)
	}
	if got := Describe(Priority(3)); got != "P3 (3)" {
		t.Errorf("Describe(Priority(3)) = %q ; attendu \"P3 (3)\"", got)
	}
	if got := fmt.Sprint(Priority(5)); got != "P5" {
		t.Errorf("fmt.Sprint(Priority(5)) = %q : Priority doit satisfaire fmt.Stringer", got)
	}
}

func collect[T comparable](l *List[T]) []T {
	var out []T
	for v := range l.All() {
		out = append(out, v)
	}
	return out
}

func TestListAddIndex(t *testing.T) {
	var l List[string] // valeur zéro utilisable
	if l.Len() != 0 || l.Index("x") != -1 || len(collect(&l)) != 0 {
		t.Fatal("une liste vide doit avoir Len 0, Index -1 et rien à parcourir")
	}
	for _, s := range []string{"go", "relay", "go", "laravel"} {
		l.Add(s)
	}
	if got := collect(&l); !slices.Equal(got, []string{"go", "relay", "go", "laravel"}) {
		t.Fatalf("après Add : %v", got)
	}
	if l.Len() != 4 {
		t.Fatalf("Len = %d ; attendu 4", l.Len())
	}
	for v, want := range map[string]int{"go": 0, "relay": 1, "laravel": 3, "java": -1} {
		if got := l.Index(v); got != want {
			t.Errorf("Index(%q) = %d ; attendu %d", v, got, want)
		}
	}
}

func TestListInsert(t *testing.T) {
	var l List[int]
	l.Insert(10, 0) // liste vide
	l.Add(30)
	l.Insert(20, 1) // au milieu
	l.Insert(5, -3) // en tête
	l.Insert(40, 4) // à la fin (pos == Len)
	l.Insert(50, 99)
	if got := collect(&l); !slices.Equal(got, []int{5, 10, 20, 30, 40, 50}) {
		t.Fatalf("après Insert : %v ; attendu [5 10 20 30 40 50]", got)
	}
	l.Add(60) // la queue doit suivre les insertions en fin
	if got := collect(&l); !slices.Equal(got, []int{5, 10, 20, 30, 40, 50, 60}) || l.Len() != 7 {
		t.Fatalf("Add après Insert en fin : %v (Len %d)", got, l.Len())
	}
	var single List[int]
	single.Insert(1, 0)
	single.Add(2)
	if got := collect(&single); !slices.Equal(got, []int{1, 2}) {
		t.Fatalf("Insert en tête d'une liste vide puis Add : %v ; attendu [1 2]", got)
	}
}

func TestListAllBreak(t *testing.T) {
	var l List[int]
	for i := range 5 {
		l.Add(i)
	}
	defer func() {
		if p := recover(); p != nil {
			t.Fatalf("break dans range l.All() a paniqué : %v", p)
		}
	}()
	n := 0
	for range l.All() {
		n++
		if n == 2 {
			break
		}
	}
	if n != 2 {
		t.Fatalf("%d tours ; attendu 2", n)
	}
}

func BenchmarkAdd(b *testing.B) {
	for range b.N {
		var l List[int]
		for i := range 10_000 {
			l.Add(i)
		}
	}
}
