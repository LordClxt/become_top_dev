package lab

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
)

// exportJobs écrit les jobs en NDJSON, un par ligne, en envoyant chaque ligne tout de suite.
func (a *API) exportJobs(w http.ResponseWriter, r *http.Request) {
	kind := r.URL.Query().Get("kind")
	w.Header().Set("Content-Type", "application/x-ndjson")
	rc := http.NewResponseController(w)
	enc := json.NewEncoder(w)
	for _, j := range a.Store.All() {
		if kind != "" && j.Kind != kind {
			continue
		}
		if err := enc.Encode(j); err != nil {
			return
		}
		if err := rc.Flush(); err != nil && !errors.Is(err, http.ErrNotSupported) {
			return
		}
	}
}

// importJobs lit un corps NDJSON et ajoute tous les jobs, ou aucun.
func (a *API) importJobs(w http.ResponseWriter, r *http.Request) {
	if !hasType(r, "application/x-ndjson") {
		writeError(w, http.StatusUnsupportedMediaType, "content type must be application/x-ndjson")
		return
	}
	sc := bufio.NewScanner(http.MaxBytesReader(w, r.Body, MaxBody))
	sc.Buffer(make([]byte, 64*1024), MaxBody)
	var jobs []Job
	line := 0
	for sc.Scan() {
		line++
		b := bytes.TrimSpace(sc.Bytes())
		if len(b) == 0 {
			continue
		}
		dec := json.NewDecoder(bytes.NewReader(b))
		dec.DisallowUnknownFields()
		var n newJob
		err := dec.Decode(&n)
		if err == nil {
			err = n.validate()
		}
		if err != nil {
			writeError(w, http.StatusBadRequest, fmt.Sprintf("line %d: %v", line, err))
			return
		}
		jobs = append(jobs, n.job())
	}
	if err := sc.Err(); err != nil {
		bodyError(w, err)
		return
	}
	a.Store.Add(jobs...)
	writeJSON(w, http.StatusOK, map[string]int{"imported": len(jobs)})
}
