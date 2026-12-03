package lab

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"time"
)

// ErrNotFound signale un job inconnu du serveur.
var ErrNotFound = errors.New("job not found")

// HTTPError décrit une réponse inattendue du serveur.
type HTTPError struct {
	Code int
	Body string // au plus 200 octets du corps
}

func (e *HTTPError) Error() string { return fmt.Sprintf("unexpected status %d: %s", e.Code, e.Body) }

// Status est l'état d'un job.
type Status struct {
	ID       string  `json:"id"`
	State    string  `json:"state"`
	Progress float64 `json:"progress"`
}

// Client interroge l'API de statut de Relay.
type Client struct {
	HTTP    *http.Client
	BaseURL string
	Log     *slog.Logger
}

// New crée un client.
func New(baseURL string, timeout time.Duration, log *slog.Logger) *Client {
	return &Client{HTTP: http.DefaultClient, BaseURL: baseURL, Log: log}
}

// JobStatus lit GET {BaseURL}/jobs/{id}/status.
func (c *Client) JobStatus(ctx context.Context, id string) (Status, error) {
	res, err := c.HTTP.Get(c.BaseURL + "/jobs/" + id + "/status")
	if err != nil {
		return Status{}, err
	}
	var s Status
	err = json.NewDecoder(res.Body).Decode(&s)
	return s, err
}
