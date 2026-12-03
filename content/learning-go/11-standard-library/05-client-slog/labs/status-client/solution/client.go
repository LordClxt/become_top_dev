package lab

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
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

// New crée un client avec son propre http.Client, limité à timeout par requête.
func New(baseURL string, timeout time.Duration, log *slog.Logger) *Client {
	return &Client{HTTP: &http.Client{Timeout: timeout}, BaseURL: baseURL, Log: log}
}

// JobStatus lit GET {BaseURL}/jobs/{id}/status.
func (c *Client) JobStatus(ctx context.Context, id string) (Status, error) {
	u := c.BaseURL + "/jobs/" + url.PathEscape(id) + "/status"
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return Status{}, err
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "relay-client/1.0")

	start := time.Now()
	res, err := c.HTTP.Do(req)
	if err != nil {
		c.Log.LogAttrs(ctx, slog.LevelWarn, "http request failed",
			slog.String("url", u), slog.String("error", err.Error()))
		return Status{}, fmt.Errorf("job %s: %w", id, err)
	}
	defer res.Body.Close()
	c.Log.LogAttrs(ctx, slog.LevelDebug, "http request",
		slog.String("method", req.Method), slog.String("url", u),
		slog.Int("status", res.StatusCode), slog.Duration("duration", time.Since(start)))

	switch {
	case res.StatusCode == http.StatusNotFound:
		return Status{}, fmt.Errorf("job %s: %w", id, ErrNotFound)
	case res.StatusCode != http.StatusOK:
		body, _ := io.ReadAll(io.LimitReader(res.Body, 200))
		return Status{}, fmt.Errorf("job %s: %w", id, &HTTPError{Code: res.StatusCode, Body: string(body)})
	}
	var s Status
	if err := json.NewDecoder(res.Body).Decode(&s); err != nil {
		return Status{}, fmt.Errorf("job %s: decode: %w", id, err)
	}
	return s, nil
}
