// Package notify prévient les abonnés d'un job terminé par un webhook HTTP.
// Ce fichier est correct : ne le modifie pas, écris les tests qui le protègent.
package notify

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
)

// Event est le corps JSON envoyé au webhook.
type Event struct {
	JobID      string `json:"job_id"`
	Status     string `json:"status"`
	Subscriber string `json:"subscriber"`
}

var (
	// ErrRejected : le webhook a refusé l'événement (statut 4xx). Inutile de réessayer.
	ErrRejected = errors.New("notify: webhook rejected the event")
	// ErrUnavailable : le webhook n'a pas répondu, ou a répondu 5xx. On réessaiera.
	ErrUnavailable = errors.New("notify: webhook unavailable")
)

// WebhookClient envoie les événements en POST à BaseURL + "/hooks/job-done".
type WebhookClient struct {
	BaseURL string
	HTTP    *http.Client
}

// Send envoie e en JSON, avec les en-têtes Content-Type: application/json
// et X-Relay-Job: <identifiant du job>.
func (c WebhookClient) Send(ctx context.Context, e Event) error {
	body, err := json.Marshal(e)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.BaseURL+"/hooks/job-done", bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Relay-Job", e.JobID)
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrUnavailable, err)
	}
	defer resp.Body.Close()
	switch {
	case resp.StatusCode >= 500:
		return fmt.Errorf("%w: status %d", ErrUnavailable, resp.StatusCode)
	case resp.StatusCode >= 400:
		return fmt.Errorf("%w: status %d", ErrRejected, resp.StatusCode)
	}
	return nil
}
