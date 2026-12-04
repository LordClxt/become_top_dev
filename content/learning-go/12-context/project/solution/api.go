package lab

import (
	"encoding/json"
	"net/http"
	"time"
)

// API reçoit des jobs par HTTP et les place dans Queue.
type API struct {
	Queue chan<- Job
	NewID func() string
}

// Enqueue sert POST /jobs : {"id": "...", "timeout_ms": 500}.
// Le job garde l'en-tête X-Request-Id de la requête. Si la file est pleine, Enqueue attend une place
// tant que la requête est active ; si elle se termine avant, il répond 503 sans rien ajouter.
func (a *API) Enqueue(w http.ResponseWriter, r *http.Request) {
	var body struct {
		ID        string `json:"id"`
		TimeoutMS int    `json:"timeout_ms"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.ID == "" {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	id := r.Header.Get("X-Request-Id")
	if id == "" {
		id = a.NewID()
	}
	j := Job{ID: body.ID, Timeout: time.Duration(body.TimeoutMS) * time.Millisecond, RequestID: id}
	select {
	case a.Queue <- j:
		w.Header().Set("X-Request-Id", id)
		w.WriteHeader(http.StatusAccepted)
	case <-r.Context().Done():
		http.Error(w, "queue full", http.StatusServiceUnavailable)
	}
}
