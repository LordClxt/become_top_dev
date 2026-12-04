package relay

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type QueueStub struct {
	enqueue func(ctx context.Context, j Job) (string, error)
	get     func(ctx context.Context, id string) (Job, error)
}

func (q QueueStub) Enqueue(ctx context.Context, j Job) (string, error) { return q.enqueue(ctx, j) }
func (q QueueStub) Get(ctx context.Context, id string) (Job, error)    { return q.get(ctx, id) }

func TestCreateInvalidJSON(t *testing.T) {
	rec := httptest.NewRecorder()
	API{}.Handler().ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/jobs", strings.NewReader("{")))
	if rec.Code != http.StatusBadRequest {
		t.Errorf("code = %d, want 400", rec.Code)
	}
}

func TestCreate(t *testing.T) {
	tests := []struct {
		name       string
		body       string
		enqueueErr error
		wantCode   int
		wantQueued bool
	}{
		{"created", `{"kind":"email","payload":"hi","priority":3}`, nil, http.StatusCreated, true},
		{"invalid job", `{"kind":"sms"}`, nil, http.StatusBadRequest, false},
		{"queue full", `{"kind":"email"}`, ErrFull, http.StatusServiceUnavailable, true},
		{"queue broken", `{"kind":"email"}`, errors.New("disk on fire"), http.StatusInternalServerError, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var queued []Job
			q := QueueStub{enqueue: func(_ context.Context, j Job) (string, error) {
				queued = append(queued, j)
				return "job-7", tt.enqueueErr
			}}
			rec := httptest.NewRecorder()
			API{Queue: q}.Handler().ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/jobs", strings.NewReader(tt.body)))
			if rec.Code != tt.wantCode {
				t.Fatalf("code = %d, want %d (%s)", rec.Code, tt.wantCode, rec.Body)
			}
			if (len(queued) == 1) != tt.wantQueued {
				t.Fatalf("queued = %v, want queued %v", queued, tt.wantQueued)
			}
			if tt.wantCode != http.StatusCreated {
				return
			}
			if want := (Job{Kind: "email", Payload: "hi", Priority: 3}); queued[0] != want {
				t.Errorf("queued %+v, want %+v", queued[0], want)
			}
			if ct := rec.Header().Get("Content-Type"); ct != "application/json" {
				t.Errorf("Content-Type = %q", ct)
			}
			var body map[string]string
			if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil || body["id"] != "job-7" {
				t.Errorf("body = %s, want {\"id\":\"job-7\"}", rec.Body)
			}
		})
	}
}

func TestGet(t *testing.T) {
	tests := []struct {
		name     string
		err      error
		wantCode int
	}{
		{"found", nil, http.StatusOK},
		{"not found", ErrNotFound, http.StatusNotFound},
		{"broken", errors.New("boom"), http.StatusInternalServerError},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var asked string
			q := QueueStub{get: func(_ context.Context, id string) (Job, error) {
				asked = id
				return Job{ID: id, Kind: "resize", Priority: 2}, tt.err
			}}
			rec := httptest.NewRecorder()
			API{Queue: q}.Handler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/jobs/job-42", nil))
			if rec.Code != tt.wantCode {
				t.Fatalf("code = %d, want %d", rec.Code, tt.wantCode)
			}
			if asked != "job-42" {
				t.Errorf("Get(%q), want job-42", asked)
			}
			if tt.wantCode != http.StatusOK {
				return
			}
			var j Job
			if err := json.Unmarshal(rec.Body.Bytes(), &j); err != nil || j != (Job{ID: "job-42", Kind: "resize", Priority: 2}) {
				t.Errorf("body = %s (%v)", rec.Body, err)
			}
		})
	}
}
