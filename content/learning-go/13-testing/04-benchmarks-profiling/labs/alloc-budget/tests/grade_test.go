package summary

import (
	"fmt"
	"math"
	"math/rand/v2"
	"os"
	"regexp"
	"strings"
	"testing"
)

// reference est la version d'origine, lente mais juste.
func reference(jobs []Job) string {
	s := ""
	for i, j := range jobs {
		if i > 0 {
			s += ", "
		}
		mark := " "
		if j.Done {
			mark = "x"
		}
		s += fmt.Sprintf("#%d %s [%s]", j.ID, j.Name, mark)
	}
	return s
}

func TestSameOutput(t *testing.T) {
	cases := [][]Job{
		nil,
		{{1, "send-email", true}},
		{{1, "send-email", true}, {42, "resize image", false}},
		{{-7, "", false}, {math.MaxInt, "x", true}, {math.MinInt, "é|ü", false}},
	}
	r := rand.New(rand.NewPCG(3, 4))
	for range 200 {
		jobs := make([]Job, r.IntN(30))
		for i := range jobs {
			jobs[i] = Job{ID: r.IntN(2_000_000) - 1_000_000, Name: strings.Repeat("ab ", r.IntN(6)), Done: r.IntN(2) == 0}
		}
		cases = append(cases, jobs)
	}
	for _, jobs := range cases {
		if got, want := Summary(jobs), reference(jobs); got != want {
			t.Fatalf("Summary(%v)\n got %q\nwant %q", jobs, got, want)
		}
	}
}

func TestAllocBudget(t *testing.T) {
	jobs := make([]Job, 50)
	for i := range jobs {
		jobs[i] = Job{ID: 1000 + i, Name: fmt.Sprintf("job-%d", i), Done: i%2 == 0}
	}
	if n := testing.AllocsPerRun(100, func() { Summary(jobs) }); n > 1 {
		t.Errorf("Summary alloue %v fois pour 50 jobs ; le budget est de 1 allocation", n)
	}
	if n := testing.AllocsPerRun(100, func() { Summary(nil) }); n > 0 {
		t.Errorf("Summary(nil) alloue %v fois ; le budget est de 0", n)
	}
}

var benchLine = regexp.MustCompile(`(?m)^BenchmarkSummary\S*\s+\d+\s+[\d.]+ ns/op\s+\d+ B/op\s+\d+ allocs/op`)

func TestBenchmark(t *testing.T) {
	src, err := os.ReadFile("summary_bench_test.go")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(src), "b.Loop()") {
		t.Error("le benchmark doit utiliser for b.Loop() { … }")
	}
	dir := copyModule(t, []string{"summary.go", "summary_bench_test.go"})
	ok, out := goTest(t, dir, "-run=^$", "-bench=^BenchmarkSummary$", "-benchtime=50x")
	if !ok {
		t.Fatalf("le benchmark ne tourne pas :\n%s", out)
	}
	if !benchLine.MatchString(out) {
		t.Errorf("la sortie du benchmark doit montrer B/op et allocs/op sans -benchmem : appelle b.ReportAllocs()\n%s", out)
	}
}
