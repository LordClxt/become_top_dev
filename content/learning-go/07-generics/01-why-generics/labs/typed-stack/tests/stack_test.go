package lab

import (
	"slices"
	"testing"
)

type change struct{ Key, Old, New string }

func TestStackOfStructs(t *testing.T) {
	var s Stack[change]
	s.Push(change{"timeout", "30s", "60s"})
	s.Push(change{"workers", "4", "8"})
	if s.Len() != 2 {
		t.Fatalf("Len = %d", s.Len())
	}
	top, ok := s.Peek()
	if !ok || top.Key != "workers" || s.Len() != 2 {
		t.Fatalf("Peek = %+v, %v ; Len = %d", top, ok, s.Len())
	}
	c, ok := s.Pop()
	if !ok || c.Key != "workers" {
		t.Fatalf("Pop = %+v, %v", c, ok)
	}
	c, _ = s.Pop()
	if c.New != "60s" || s.Len() != 0 {
		t.Fatalf("second Pop = %+v", c)
	}
}

func TestEmptyStackReturnsZero(t *testing.T) {
	var ints Stack[int]
	if v, ok := ints.Pop(); ok || v != 0 {
		t.Fatalf("Pop sur pile vide = %v, %v", v, ok)
	}
	var strs Stack[string]
	if v, ok := strs.Peek(); ok || v != "" {
		t.Fatalf("Peek sur pile vide = %q, %v", v, ok)
	}
	var ptrs Stack[*change]
	if v, ok := ptrs.Pop(); ok || v != nil {
		t.Fatalf("Pop sur pile vide de pointeurs = %v, %v", v, ok)
	}
}

func TestStackLIFO(t *testing.T) {
	var s Stack[int]
	for i := range 100 {
		s.Push(i)
	}
	for i := 99; i >= 0; i-- {
		if v, ok := s.Pop(); !ok || v != i {
			t.Fatalf("Pop = %d, %v ; attendu %d", v, ok, i)
		}
	}
}

func TestIndex(t *testing.T) {
	if Index([]string{"a", "b", "b"}, "b") != 1 {
		t.Error("Index de b doit valoir 1 (première occurrence)")
	}
	if Index([]change{{Key: "x"}}, change{Key: "x"}) != 0 {
		t.Error("Index doit comparer des structs")
	}
	if Index([]float64{1.5, 2}, 3) != -1 || Index[int](nil, 1) != -1 {
		t.Error("absent : -1")
	}
}

func TestReverse(t *testing.T) {
	in := []int{1, 2, 3}
	out := Reverse(in)
	if !slices.Equal(out, []int{3, 2, 1}) || !slices.Equal(in, []int{1, 2, 3}) {
		t.Fatalf("Reverse(%v) = %v ; l'entrée ne doit pas changer", in, out)
	}
	nested := Reverse([][]int{{1}, {2, 3}})
	if len(nested) != 2 || nested[0][0] != 2 {
		t.Fatalf("Reverse de slices de slices = %v", nested)
	}
	if got := Reverse([]string{}); got == nil || len(got) != 0 {
		t.Fatalf("Reverse d'une slice vide = %#v, attendu une slice vide non nil", got)
	}
}
