package lab

import (
	"encoding/json"
	"log/slog"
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

func (a *API) createJob(w http.ResponseWriter, r *http.Request) {
	var j Job
	json.NewDecoder(r.Body).Decode(&j)
	j = a.Store.Add(j)[0]
	json.NewEncoder(w).Encode(j)
}

func (a *API) getJob(w http.ResponseWriter, r *http.Request) {
	j, _ := a.Store.Get(r.PathValue("id"))
	json.NewEncoder(w).Encode(j)
}
