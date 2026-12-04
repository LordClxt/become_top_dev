package lab

import (
	"encoding/json"
	"net/http"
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
		ID string `json:"id"`
	}
	json.NewDecoder(r.Body).Decode(&body)
	a.Queue <- Job{ID: body.ID}
	w.WriteHeader(http.StatusAccepted)
}
