package lab

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
)

// ErrNotFound signale un job inconnu.
var ErrNotFound = errors.New("job not found")

// Job est un travail de Relay.
type Job struct {
	ID   string `json:"id"`
	Kind string `json:"kind"`
}

// Store retrouve les jobs. Une implémentation lente doit pouvoir être interrompue par ctx.
type Store interface {
	Find(ctx context.Context, id string) (Job, error)
}

// Notifier prévient un service distant qu'un job est relancé.
type Notifier struct {
	Client *http.Client
	URL    string
}

// Notify envoie POST {URL} avec le job en JSON.
func (n Notifier) Notify(ctx context.Context, j Job) error {
	body, err := json.Marshal(j)
	if err != nil {
		return err
	}
	req, err := http.NewRequest(http.MethodPost, n.URL, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	res, err := n.Client.Do(req)
	if err != nil {
		return fmt.Errorf("notify %s: %w", j.ID, err)
	}
	defer res.Body.Close()
	if res.StatusCode >= 300 {
		return fmt.Errorf("notify %s: unexpected status %s", j.ID, res.Status)
	}
	return nil
}

// Service relance des jobs.
type Service struct {
	Store    Store
	Notifier Notifier
}

// Retry retrouve le job id puis prévient le service distant.
func (s Service) Retry(ctx context.Context, id string) error {
	j, err := s.Store.Find(context.Background(), id)
	if err != nil {
		return err
	}
	return s.Notifier.Notify(context.TODO(), j)
}

// Handler sert POST /jobs/{id}/retry.
func (s Service) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /jobs/{id}/retry", func(w http.ResponseWriter, r *http.Request) {
		ctx := context.Background()
		err := s.Retry(ctx, r.PathValue("id"))
		switch {
		case err == nil:
			w.WriteHeader(http.StatusNoContent)
		case errors.Is(err, ErrNotFound):
			http.Error(w, err.Error(), http.StatusNotFound)
		case ctx.Err() != nil:
			http.Error(w, "request canceled", http.StatusServiceUnavailable)
		default:
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
	})
	return mux
}
