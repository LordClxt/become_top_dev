package relay

import (
	"context"
	"errors"
	"sync"
	"testing"
)

func TestMemQueueEnqueue(t *testing.T) {
	q := NewMemQueue(1)
	if _, err := q.Enqueue(context.Background(), Job{Kind: "email"}); err != nil {
		t.Fatal(err)
	}
}

func TestMemQueueCapacityAndIDs(t *testing.T) {
	ctx := context.Background()
	q := NewMemQueue(2)
	for _, want := range []string{"job-1", "job-2"} {
		id, err := q.Enqueue(ctx, Job{Kind: "email"})
		if err != nil || id != want {
			t.Fatalf("Enqueue = %q, %v ; want %q", id, err, want)
		}
	}
	if _, err := q.Enqueue(ctx, Job{Kind: "email"}); !errors.Is(err, ErrFull) {
		t.Fatalf("third Enqueue: err = %v, want ErrFull", err)
	}
	if _, ok := q.Take(); !ok {
		t.Fatal("Take on a full queue")
	}
	if id, err := q.Enqueue(ctx, Job{Kind: "email"}); err != nil || id != "job-3" {
		t.Fatalf("Enqueue after Take = %q, %v ; want job-3", id, err)
	}
	if got := q.Len(); got != 2 {
		t.Errorf("Len = %d, want 2", got)
	}
}

func TestMemQueueGet(t *testing.T) {
	ctx := context.Background()
	q := NewMemQueue(5)
	id, _ := q.Enqueue(ctx, Job{Kind: "resize", Payload: "a.png"})
	j, err := q.Get(ctx, id)
	if err != nil || j != (Job{ID: id, Kind: "resize", Payload: "a.png"}) {
		t.Errorf("Get(%q) = %+v, %v", id, j, err)
	}
	if _, err := q.Get(ctx, "job-99"); !errors.Is(err, ErrNotFound) {
		t.Errorf("Get(job-99): err = %v, want ErrNotFound", err)
	}
}

func TestMemQueueTakeOrder(t *testing.T) {
	ctx := context.Background()
	q := NewMemQueue(10)
	for _, p := range []int{1, 5, 5, 0} {
		q.Enqueue(ctx, Job{Kind: "email", Priority: p})
	}
	var got []string
	for {
		j, ok := q.Take()
		if !ok {
			break
		}
		got = append(got, j.ID)
	}
	want := []string{"job-2", "job-3", "job-1", "job-4"} // priorité d'abord, puis le plus ancien
	if len(got) != len(want) {
		t.Fatalf("Take order = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("Take order = %v, want %v", got, want)
		}
	}
}

func TestMemQueueConcurrent(t *testing.T) {
	ctx := context.Background()
	q := NewMemQueue(1000)
	var wg sync.WaitGroup
	for range 8 {
		wg.Go(func() {
			for range 50 {
				q.Enqueue(ctx, Job{Kind: "email"})
				q.Len()
				q.Get(ctx, "job-1")
			}
		})
	}
	wg.Go(func() {
		for range 100 {
			q.Take()
		}
	})
	wg.Wait()
	taken := 0
	for {
		if _, ok := q.Take(); !ok {
			break
		}
		taken++
	}
	if total := taken; total > 400 {
		t.Errorf("%d jobs left, more than enqueued", total)
	}
}
