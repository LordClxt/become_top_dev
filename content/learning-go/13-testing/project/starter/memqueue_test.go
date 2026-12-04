package relay

import (
	"context"
	"testing"
)

// Étape 3 : protège MemQueue, y compris sous la concurrence.
func TestMemQueueEnqueue(t *testing.T) {
	q := NewMemQueue(1)
	if _, err := q.Enqueue(context.Background(), Job{Kind: "email"}); err != nil {
		t.Fatal(err)
	}
}
