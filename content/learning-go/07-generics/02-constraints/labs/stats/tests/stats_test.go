package lab

import (
	"maps"
	"slices"
	"testing"
	"time"
)

type Celsius float64

type job struct {
	ID     string
	Status string
	Took   time.Duration
}

func TestSumKeepsType(t *testing.T) {
	lat := []time.Duration{120 * time.Millisecond, 80 * time.Millisecond, 1 * time.Second}
	var total time.Duration = Sum(lat)
	if total != 1200*time.Millisecond {
		t.Fatalf("Sum des latences = %v", total)
	}
	if Sum([]int{}) != 0 || Sum([]uint8{200, 50}) != 250 {
		t.Fatal("Sum d'entiers incorrecte")
	}
	if got := Sum([]Celsius{20.5, 21.5}); got != 42 {
		t.Fatalf("Sum de Celsius = %v", got)
	}
}

func TestMean(t *testing.T) {
	if m, ok := Mean([]int{1, 2}); !ok || m != 1.5 {
		t.Fatalf("Mean([1 2]) = %v, %v ; attendu 1.5 (pas de division entière)", m, ok)
	}
	if m, ok := Mean([]time.Duration{time.Second, 2 * time.Second}); !ok || time.Duration(m) != 1500*time.Millisecond {
		t.Fatalf("Mean des durées = %v", m)
	}
	if _, ok := Mean([]float64{}); ok {
		t.Fatal("Mean d'une slice vide doit renvoyer false")
	}
}

func TestMax(t *testing.T) {
	if v, ok := Max([]int{-5, -2, -9}); !ok || v != -2 {
		t.Fatalf("Max de négatifs = %v, %v ; attendu -2", v, ok)
	}
	if v, ok := Max([]string{"pear", "apple", "zucchini"}); !ok || v != "zucchini" {
		t.Fatalf("Max de chaînes = %q", v)
	}
	if v, ok := Max([]Celsius{}); ok || v != 0 {
		t.Fatalf("Max vide = %v, %v", v, ok)
	}
}

func TestMinMax(t *testing.T) {
	lo, hi, ok := MinMax([]time.Duration{3 * time.Second, time.Second, 2 * time.Second})
	if !ok || lo != time.Second || hi != 3*time.Second {
		t.Fatalf("MinMax = %v %v %v", lo, hi, ok)
	}
	if _, _, ok := MinMax([]int(nil)); ok {
		t.Fatal("MinMax vide doit renvoyer false")
	}
	lo2, hi2, _ := MinMax([]int{-3})
	if lo2 != -3 || hi2 != -3 {
		t.Fatalf("un seul élément : %v %v", lo2, hi2)
	}
}

func TestClamp(t *testing.T) {
	if Clamp(15, 0, 10) != 10 || Clamp(-1, 0, 10) != 0 || Clamp(5, 0, 10) != 5 {
		t.Fatal("Clamp sur des int")
	}
	if Clamp(Celsius(-40), -20, 50) != -20 {
		t.Fatal("Clamp sur des Celsius")
	}
	if Clamp("m", "b", "k") != "k" {
		t.Fatal("Clamp sur des chaînes")
	}
}

func TestSortedKeys(t *testing.T) {
	m := map[string]int{"workers": 4, "retries": 3, "batch": 50}
	if got := SortedKeys(m); !slices.Equal(got, []string{"batch", "retries", "workers"}) {
		t.Fatalf("SortedKeys = %v", got)
	}
	if got := SortedKeys(map[int]bool{3: true, 1: true}); !slices.Equal(got, []int{1, 3}) {
		t.Fatalf("SortedKeys d'une map[int]bool = %v", got)
	}
}

func TestCountBy(t *testing.T) {
	jobs := []job{{"a", "done", 0}, {"b", "failed", 0}, {"c", "done", 0}}
	got := CountBy(jobs, func(j job) string { return j.Status })
	if !maps.Equal(got, map[string]int{"done": 2, "failed": 1}) {
		t.Fatalf("CountBy statut = %v", got)
	}
	slow := CountBy(jobs, func(j job) bool { return j.Took > time.Second })
	if slow[false] != 3 {
		t.Fatalf("CountBy booléen = %v", slow)
	}
	type key struct{ status string }
	byStruct := CountBy([]string{"x", "y", "x"}, func(s string) key { return key{s} })
	if byStruct[key{"x"}] != 2 {
		t.Fatalf("CountBy avec une clé struct = %v", byStruct)
	}
}
