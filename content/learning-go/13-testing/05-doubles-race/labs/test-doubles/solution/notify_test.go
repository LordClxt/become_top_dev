package notify

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"
)

// StoreStub renvoie à des champs de type fonction : chaque test choisit
// le comportement dont il a besoin.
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

type SenderStub struct {
	send func(ctx context.Context, e Event) error
}

func (s SenderStub) Send(ctx context.Context, e Event) error { return s.send(ctx, e) }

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

func TestNotifyDone(t *testing.T) {
	errStore := errors.New("store down")
	tests := []struct {
		name       string
		subsErr    error
		sendErr    map[string]error // erreur renvoyée pour chaque abonné
		wantSent   int
		wantErr    error
		wantMarked bool
		wantEvents []Event
	}{
		{
			name:       "all subscribers notified",
			wantSent:   2,
			wantMarked: true,
			wantEvents: []Event{{"job-7", "done", "alice"}, {"job-7", "done", "bob"}},
		},
		{
			name:       "rejected subscriber is skipped",
			sendErr:    map[string]error{"alice": fmt.Errorf("%w: status 410", ErrRejected)},
			wantSent:   1,
			wantMarked: true,
			wantEvents: []Event{{"job-7", "done", "alice"}, {"job-7", "done", "bob"}},
		},
		{
			name:       "unavailable webhook stops and does not mark",
			sendErr:    map[string]error{"alice": ErrUnavailable},
			wantSent:   0,
			wantErr:    ErrUnavailable,
			wantMarked: false,
			wantEvents: []Event{{"job-7", "done", "alice"}},
		},
		{
			name:    "store error",
			subsErr: errStore,
			wantErr: errStore,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			marked := false
			var events []Event
			store := StoreStub{
				subscribers: func(_ context.Context, jobID string) ([]string, error) {
					if jobID != "job-7" {
						t.Errorf("Subscribers(%q), want job-7", jobID)
					}
					return []string{"alice", "bob"}, tt.subsErr
				},
				markNotified: func(_ context.Context, jobID string) error {
					marked = true
					return nil
				},
			}
			sender := SenderStub{send: func(_ context.Context, e Event) error {
				events = append(events, e)
				return tt.sendErr[e.Subscriber]
			}}
			n, err := Service{Store: store, Sender: sender}.NotifyDone(context.Background(), "job-7")
			if !errors.Is(err, tt.wantErr) || (tt.wantErr == nil && err != nil) {
				t.Errorf("err = %v, want %v", err, tt.wantErr)
			}
			if n != tt.wantSent {
				t.Errorf("sent = %d, want %d", n, tt.wantSent)
			}
			if marked != tt.wantMarked {
				t.Errorf("marked = %v, want %v", marked, tt.wantMarked)
			}
			if !slices.Equal(events, tt.wantEvents) {
				t.Errorf("events = %v, want %v", events, tt.wantEvents)
			}
		})
	}
}

func TestNotifyDoneMarkError(t *testing.T) {
	errMark := errors.New("cannot mark")
	store := StoreStub{
		subscribers:  func(context.Context, string) ([]string, error) { return nil, nil },
		markNotified: func(context.Context, string) error { return errMark },
	}
	if _, err := (Service{Store: store}).NotifyDone(context.Background(), "j"); !errors.Is(err, errMark) {
		t.Errorf("err = %v, want %v", err, errMark)
	}
}

func TestWebhookClient(t *testing.T) {
	tests := []struct {
		name    string
		status  int
		wantErr error
	}{
		{"ok", http.StatusOK, nil},
		{"accepted", http.StatusAccepted, nil},
		{"bad request is rejected", http.StatusBadRequest, ErrRejected},
		{"gone is rejected", http.StatusGone, ErrRejected},
		{"500 is unavailable", http.StatusInternalServerError, ErrUnavailable},
		{"503 is unavailable", http.StatusServiceUnavailable, ErrUnavailable},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got map[string]string // le JSON brut : un autre type Event cacherait un champ renommé
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method != http.MethodPost || r.URL.Path != "/hooks/job-done" {
					t.Errorf("request = %s %s, want POST /hooks/job-done", r.Method, r.URL.Path)
				}
				if ct := r.Header.Get("Content-Type"); ct != "application/json" {
					t.Errorf("Content-Type = %q", ct)
				}
				if h := r.Header.Get("X-Relay-Job"); h != "job-7" {
					t.Errorf("X-Relay-Job = %q", h)
				}
				if err := json.NewDecoder(r.Body).Decode(&got); err != nil {
					t.Errorf("body: %v", err)
				}
				w.WriteHeader(tt.status)
			}))
			defer srv.Close()

			c := WebhookClient{BaseURL: srv.URL, HTTP: srv.Client()}
			err := c.Send(context.Background(), Event{JobID: "job-7", Status: "done", Subscriber: "alice"})
			if !errors.Is(err, tt.wantErr) || (tt.wantErr == nil && err != nil) {
				t.Errorf("err = %v, want %v", err, tt.wantErr)
			}
			want := map[string]string{"job_id": "job-7", "status": "done", "subscriber": "alice"}
			if !maps.Equal(got, want) {
				t.Errorf("server received %v, want %v", got, want)
			}
		})
	}
}

func TestWebhookClientDown(t *testing.T) {
	srv := httptest.NewServer(http.NotFoundHandler())
	url := srv.URL
	srv.Close() // plus personne n'écoute à cette adresse
	err := WebhookClient{BaseURL: url, HTTP: http.DefaultClient}.Send(context.Background(), Event{JobID: "j"})
	if !errors.Is(err, ErrUnavailable) {
		t.Errorf("err = %v, want ErrUnavailable", err)
	}
}
