package lab

import "net/http"

// exportJobs écrit les jobs en NDJSON, un par ligne, en envoyant chaque ligne tout de suite.
func (a *API) exportJobs(w http.ResponseWriter, r *http.Request) {
	http.Error(w, "not implemented", http.StatusNotImplemented)
}

// importJobs lit un corps NDJSON et ajoute tous les jobs, ou aucun.
func (a *API) importJobs(w http.ResponseWriter, r *http.Request) {
	http.Error(w, "not implemented", http.StatusNotImplemented)
}
