package lab

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"mime"
	"net/http"
)

// MaxBody est la taille maximale d'un corps de requête.
const MaxBody = 1 << 20

// API sert les routes HTTP de Relay.
type API struct {
	Store *Store
	Log   *slog.Logger
}

// Routes renvoie le routeur complet, middlewares compris.
func (a *API) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /jobs", a.createJob)
	mux.HandleFunc("GET /jobs/{id}", a.getJob)
	mux.HandleFunc("GET /jobs/export", a.exportJobs)
	mux.HandleFunc("POST /jobs/import", a.importJobs)
	return a.Wrap(mux)
}

// newJob est le corps accepté par POST /jobs.
type newJob struct {
	Kind     string          `json:"kind"`
	Priority int             `json:"priority"`
	Payload  json.RawMessage `json:"payload"`
}

func (n newJob) validate() error {
	switch {
	case n.Kind == "":
		return errors.New("kind is required")
	case n.Priority < 0 || n.Priority > 9:
		return fmt.Errorf("priority %d out of range 0-9", n.Priority)
	}
	return nil
}

func (n newJob) job() Job { return Job{Kind: n.Kind, Priority: n.Priority, Payload: n.Payload} }

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

// bodyError choisit le statut d'une erreur de lecture du corps.
func bodyError(w http.ResponseWriter, err error) {
	if _, ok := errors.AsType[*http.MaxBytesError](err); ok {
		writeError(w, http.StatusRequestEntityTooLarge, "request body too large")
		return
	}
	writeError(w, http.StatusBadRequest, err.Error())
}

func hasType(r *http.Request, want string) bool {
	mt, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	return err == nil && mt == want
}

func (a *API) createJob(w http.ResponseWriter, r *http.Request) {
	if !hasType(r, "application/json") {
		writeError(w, http.StatusUnsupportedMediaType, "content type must be application/json")
		return
	}
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, MaxBody))
	dec.DisallowUnknownFields()
	var n newJob
	if err := dec.Decode(&n); err != nil {
		bodyError(w, err)
		return
	}
	if _, err := dec.Token(); err != io.EOF {
		writeError(w, http.StatusBadRequest, "body must contain a single JSON object")
		return
	}
	if err := n.validate(); err != nil {
		writeError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	j := a.Store.Add(n.job())[0]
	w.Header().Set("Location", "/jobs/"+j.ID)
	writeJSON(w, http.StatusCreated, j)
}

func (a *API) getJob(w http.ResponseWriter, r *http.Request) {
	j, ok := a.Store.Get(r.PathValue("id"))
	if !ok {
		writeError(w, http.StatusNotFound, "job not found")
		return
	}
	writeJSON(w, http.StatusOK, j)
}
