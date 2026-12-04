package summary

import (
	"fmt"
	"testing"
)

func benchJobs(n int) []Job {
	jobs := make([]Job, n)
	for i := range jobs {
		jobs[i] = Job{ID: 1000 + i, Name: fmt.Sprintf("job-%d", i), Done: i%2 == 0}
	}
	return jobs
}

func BenchmarkSummary(b *testing.B) {
	jobs := benchJobs(50) // la préparation reste hors de la boucle mesurée
	b.ReportAllocs()
	for b.Loop() {
		Summary(jobs)
	}
}
