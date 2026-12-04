package notify

import (
	"context"
	"errors"
	"fmt"
)

// Store donne les abonnés d'un job et garde la trace des jobs notifiés.
type Store interface {
	Subscribers(ctx context.Context, jobID string) ([]string, error)
	MarkNotified(ctx context.Context, jobID string) error
}

// Sender envoie un événement. WebhookClient en est l'implémentation réelle.
type Sender interface {
	Send(ctx context.Context, e Event) error
}

// Service relie le stockage et l'envoi.
type Service struct {
	Store  Store
	Sender Sender
}

// NotifyDone envoie un événement « done » à chaque abonné du job, puis marque
// le job comme notifié. Un abonné qui refuse l'événement (ErrRejected) est
// ignoré. Un webhook indisponible arrête tout et renvoie l'erreur, sans marquer
// le job : il sera retenté. Renvoie le nombre d'abonnés prévenus.
func (s Service) NotifyDone(ctx context.Context, jobID string) (int, error) {
	subs, err := s.Store.Subscribers(ctx, jobID)
	if err != nil {
		return 0, fmt.Errorf("notify: subscribers: %w", err)
	}
	sent := 0
	for _, sub := range subs {
		err := s.Sender.Send(ctx, Event{JobID: jobID, Status: "done", Subscriber: sub})
		switch {
		case errors.Is(err, ErrRejected):
			continue
		case err != nil:
			return sent, err
		}
		sent++
	}
	if err := s.Store.MarkNotified(ctx, jobID); err != nil {
		return sent, fmt.Errorf("notify: mark: %w", err)
	}
	return sent, nil
}
