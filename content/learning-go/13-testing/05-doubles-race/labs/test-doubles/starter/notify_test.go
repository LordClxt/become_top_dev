package notify

import (
	"context"
	"testing"
)

// StoreStub renvoie à des champs de type fonction : chaque test choisit
// le comportement dont il a besoin. Garde-le, et écris SenderStub sur le même modèle.
type StoreStub struct {
	subscribers  func(ctx context.Context, jobID string) ([]string, error)
	markNotified func(ctx context.Context, jobID string) error
}

func (s StoreStub) Subscribers(ctx context.Context, jobID string) ([]string, error) {
	return s.subscribers(ctx, jobID)
}

func (s StoreStub) MarkNotified(ctx context.Context, jobID string) error {
	return s.markNotified(ctx, jobID)
}

// Un premier test, beaucoup trop pauvre.
func TestNotifyDoneNoSubscriber(t *testing.T) {
	store := StoreStub{
		subscribers:  func(context.Context, string) ([]string, error) { return nil, nil },
		markNotified: func(context.Context, string) error { return nil },
	}
	n, err := Service{Store: store}.NotifyDone(context.Background(), "job-1")
	if n != 0 || err != nil {
		t.Errorf("NotifyDone = %d, %v ; want 0, nil", n, err)
	}
}
