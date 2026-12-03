package lab

import (
	"cmp"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestZeroValue(t *testing.T) {
	var s Set[string]
	if s.Has("x") || s.Len() != 0 {
		t.Fatal("un Set zéro est vide")
	}
	s.Remove("x")
	s.Add("x")
	s.Add("x")
	if !s.Has("x") || s.Len() != 1 {
		t.Fatalf("après Add : Has=%v Len=%d", s.Has("x"), s.Len())
	}
}

func TestNewSetAndRemove(t *testing.T) {
	s := NewSet(3, 1, 3, 2)
	if s.Len() != 3 || !s.Has(1) || s.Has(4) {
		t.Fatalf("NewSet(3,1,3,2) : Len=%d", s.Len())
	}
	s.Remove(3)
	s.Remove(42)
	if s.Has(3) || s.Len() != 2 {
		t.Fatal("Remove")
	}
}

func TestSetOperations(t *testing.T) {
	expected := NewSet("w1", "w2", "w3", "w4")
	alive := NewSet("w2", "w4", "w9")
	if got := Sorted(expected.Intersect(alive)); !slices.Equal(got, []string{"w2", "w4"}) {
		t.Errorf("Intersect = %v", got)
	}
	if got := Sorted(expected.Difference(alive)); !slices.Equal(got, []string{"w1", "w3"}) {
		t.Errorf("Difference = %v", got)
	}
	if got := Sorted(expected.Union(alive)); !slices.Equal(got, []string{"w1", "w2", "w3", "w4", "w9"}) {
		t.Errorf("Union = %v", got)
	}
	if expected.Len() != 4 || alive.Len() != 3 {
		t.Error("les opérations ne doivent pas modifier leurs opérandes")
	}
	var empty Set[string]
	if expected.Intersect(&empty).Len() != 0 || expected.Union(&empty).Len() != 4 || empty.Difference(expected).Len() != 0 {
		t.Error("opérations avec un ensemble zéro")
	}
}

func TestEqual(t *testing.T) {
	if !NewSet(1, 2).Equal(NewSet(2, 1)) || NewSet(1, 2).Equal(NewSet(1, 3)) || NewSet(1).Equal(NewSet(1, 2)) {
		t.Fatal("Equal")
	}
	var a, b Set[int]
	if !a.Equal(&b) {
		t.Fatal("deux ensembles zéro sont égaux")
	}
}

type machine struct {
	Region string
	Name   string
}

func TestStructElementsAndSortedFunc(t *testing.T) {
	s := NewSet(machine{"eu", "b"}, machine{"us", "a"}, machine{"eu", "a"}, machine{"eu", "b"})
	if s.Len() != 3 {
		t.Fatalf("Len = %d", s.Len())
	}
	got := SortedFunc(s, func(x, y machine) int {
		return cmp.Or(strings.Compare(x.Region, y.Region), strings.Compare(x.Name, y.Name))
	})
	want := []machine{{"eu", "a"}, {"eu", "b"}, {"us", "a"}}
	if !slices.Equal(got, want) {
		t.Fatalf("SortedFunc = %v", got)
	}
}

func TestSortedFuncWithTime(t *testing.T) {
	base := time.Date(2026, 12, 3, 6, 30, 0, 0, time.UTC)
	s := NewSet(base.Add(time.Hour), base, base.Add(-time.Hour))
	got := SortedFunc(s, time.Time.Compare)
	if !got[0].Equal(base.Add(-time.Hour)) || !got[2].Equal(base.Add(time.Hour)) {
		t.Fatalf("SortedFunc avec time.Time.Compare = %v", got)
	}
}

type Region string

func TestSortedNamedType(t *testing.T) {
	if got := Sorted(NewSet[Region]("us", "eu", "ap")); !slices.Equal(got, []Region{"ap", "eu", "us"}) {
		t.Fatalf("Sorted de Region = %v", got)
	}
}

func TestValuesIsACopy(t *testing.T) {
	s := NewSet(1, 2)
	v := s.Values()
	v[0] = 99
	if s.Has(99) {
		t.Fatal("modifier Values() ne doit pas modifier l'ensemble")
	}
}
