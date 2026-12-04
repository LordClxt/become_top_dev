// Package comptoir est l'API de commandes de Comptoir.
package comptoir

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
)

type api struct {
	store *Store
	log   *slog.Logger
}

func (a *api) show(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	o, err := a.store.Get(r.Context(), id)
	if err == ErrNotFound {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	json.NewEncoder(w).Encode(o)
}

func (a *api) place(w http.ResponseWriter, r *http.Request) {
	var in struct {
		SKU string `json:"sku"`
		Qty int    `json:"qty"`
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	o, err := a.store.Place(r.Context(), in.SKU, in.Qty)
	if err != nil {
		a.log.Error("place failed", "error", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusCreated)
	w.Header().Set("Location", fmt.Sprintf("/orders/%d", o.ID))
	json.NewEncoder(w).Encode(o)
}

func (a *api) cancel(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(r.PathValue("id"))
	o, err := a.store.Cancel(r.Context(), id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	json.NewEncoder(w).Encode(o)
}

func (a *api) invoice(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(r.PathValue("id"))
	inv, err := a.store.Invoice(r.Context(), id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	fmt.Fprint(w, inv)
}

func (a *api) export(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "id,sku,qty,status")
	err := a.store.Each(r.Context(), func(o Order) error {
		_, err := fmt.Fprintf(w, "%d,%s,%d,%s\n", o.ID, o.SKU, o.Qty, o.Status)
		return err
	})
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

// NewApp assemble l'application.
func NewApp(log *slog.Logger, st *Store) http.Handler {
	a := &api{store: st, log: log}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /orders/{id}", a.show)
	mux.HandleFunc("POST /orders", a.place)
	mux.HandleFunc("POST /orders/{id}/cancel", a.cancel)
	mux.HandleFunc("GET /orders/{id}/invoice", a.invoice)
	mux.HandleFunc("GET /orders.csv", a.export)
	internal := func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "internal error", http.StatusInternalServerError)
	}
	return Recover(log, internal)(AccessLog(log)(RequestID(mux)))
}
