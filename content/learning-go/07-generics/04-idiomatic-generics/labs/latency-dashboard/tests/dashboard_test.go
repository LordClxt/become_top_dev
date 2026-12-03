package lab

import (
	"slices"
	"testing"
	"time"
)

func ms(n int) time.Duration { return time.Duration(n) * time.Millisecond }

func sample() []Request {
	return []Request{
		{"/jobs", ms(120)},
		{"/jobs/42", ms(35)},
		{"/health", ms(2)},
		{"/jobs", ms(480)},
		{"/jobs/42", ms(15)},
		{"/health", ms(3)},
	}
}

func TestMinUsesValues(t *testing.T) {
	if got, ok := Min([]int{7, 3, 9}); !ok || got != 3 {
		t.Fatalf("Min([7 3 9]) = %d, %v ; attendu 3, true", got, ok)
	}
	if got, _ := Min([]int{-4, -2}); got != -4 {
		t.Fatalf("Min([-4 -2]) = %d ; attendu -4", got)
	}
	if got, _ := Min([]string{"relay", "go"}); got != "go" {
		t.Fatalf("Min([relay go]) = %q ; attendu \"go\"", got)
	}
	if _, ok := Min([]int(nil)); ok {
		t.Fatal("Min(nil) doit renvoyer false")
	}
}

func TestSummaryMinLatency(t *testing.T) {
	d := NewDashboard(sample())
	got := d.Summarize("")
	want := Summary{Count: 6, Min: ms(2), Max: ms(480)}
	if got != want {
		t.Fatalf("Summarize(\"\") = %+v ; attendu %+v", got, want)
	}
	got = d.Summarize("/jobs/42")
	want = Summary{Count: 2, Min: ms(15), Max: ms(35)}
	if got != want {
		t.Fatalf("Summarize(\"/jobs/42\") = %+v ; attendu %+v", got, want)
	}
}

func TestFilterKeepsInput(t *testing.T) {
	xs := []int{1, 2, 3, 4, 5, 6}
	evens := Filter(xs, func(x int) bool { return x%2 == 0 })
	if !slices.Equal(evens, []int{2, 4, 6}) {
		t.Fatalf("Filter = %v ; attendu [2 4 6]", evens)
	}
	if !slices.Equal(xs, []int{1, 2, 3, 4, 5, 6}) {
		t.Fatalf("Filter a modifié l'entrée : %v", xs)
	}
}

func TestSlowKeepsRequests(t *testing.T) {
	d := NewDashboard(sample())
	slow := d.Slow(ms(100))
	if len(slow) != 2 || slow[0].Latency != ms(120) || slow[1].Latency != ms(480) {
		t.Fatalf("Slow(100ms) = %v", slow)
	}
	if !slices.Equal(d.Requests(), sample()) {
		t.Fatalf("après Slow, la liste complète est corrompue : %v", d.Requests())
	}
	_ = d.Summarize("/health")
	if !slices.Equal(d.Requests(), sample()) {
		t.Fatalf("après Summarize(\"/health\"), la liste complète est corrompue : %v", d.Requests())
	}
}

func TestCachedRouteDetail(t *testing.T) {
	d := NewDashboard(sample())
	var got Summary
	func() {
		defer func() {
			if r := recover(); r != nil {
				t.Fatalf("Cached(\"/jobs\") a paniqué : %v", r)
			}
		}()
		got = d.Cached("/jobs")
		_ = d.Cached("/jobs")
		_ = d.Cached("/health")
	}()
	if want := (Summary{Count: 2, Min: ms(120), Max: ms(480)}); got != want {
		t.Fatalf("Cached(\"/jobs\") = %+v ; attendu %+v", got, want)
	}
	if d.Misses() != 2 {
		t.Fatalf("Misses = %d ; attendu 2 (un calcul par route)", d.Misses())
	}
}

func TestCacheGeneric(t *testing.T) {
	c := NewCache[string, int]()
	n := 0
	for range 3 {
		if v := c.GetOrCompute("k", func() int { n++; return 7 }); v != 7 {
			t.Fatalf("GetOrCompute = %d ; attendu 7", v)
		}
	}
	if n != 1 || c.Misses() != 1 {
		t.Fatalf("compute appelé %d fois, Misses = %d ; attendu 1 et 1", n, c.Misses())
	}
}
