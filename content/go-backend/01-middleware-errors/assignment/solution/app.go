// Package comptoir est l'API de commandes de Comptoir.
package comptoir

import (
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
)

// HandlerFunc est un handler qui peut échouer.
type HandlerFunc func(http.ResponseWriter, *http.Request) error

// Error porte un statut et un message public ; Err reste privé.
type Error struct {
	Status int
	Msg    string
	Err    error
}

func (e *Error) Error() string {
	if e.Err == nil {
		return e.Msg
	}
	return e.Msg + ": " + e.Err.Error()
}
func (e *Error) Unwrap() error   { return e.Err }
func (e *Error) StatusCode() int { return e.Status }

// Problem est une réponse RFC 9457, avec l'extension request_id.
type Problem struct {
	Type      string `json:"type"`
	Title     string `json:"title"`
	Status    int    `json:"status"`
	Detail    string `json:"detail,omitempty"`
	Instance  string `json:"instance"`
	RequestID string `json:"request_id"`
}

// publicError traduit une erreur en statut et message public. C'est le seul
// endroit qui connaît à la fois le domaine et HTTP.
func publicError(err error) (int, string) {
	if e, ok := errors.AsType[*Error](err); ok {
		return e.Status, e.Msg
	}
	if se, ok := errors.AsType[*StockError](err); ok {
		return http.StatusConflict, fmt.Sprintf("only %d left of %q", se.Left, se.SKU)
	}
	if _, ok := errors.AsType[*http.MaxBytesError](err); ok {
		return http.StatusRequestEntityTooLarge, "request body too large"
	}
	return http.StatusInternalServerError, ""
}

func writeProblem(w http.ResponseWriter, r *http.Request, status int, detail string) {
	p := Problem{Type: "about:blank", Title: http.StatusText(status), Status: status,
		Instance: r.URL.Path, RequestID: RequestIDFrom(r.Context())}
	if status < 500 {
		p.Detail = detail
	}
	w.Header().Set("Content-Type", "application/problem+json")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(p)
}

type startedWriter struct {
	http.ResponseWriter
	started bool
}

func (s *startedWriter) WriteHeader(c int) { s.started = true; s.ResponseWriter.WriteHeader(c) }
func (s *startedWriter) Write(b []byte) (int, error) {
	s.started = true
	return s.ResponseWriter.Write(b)
}
func (s *startedWriter) Unwrap() http.ResponseWriter { return s.ResponseWriter }

func handle(log *slog.Logger, h HandlerFunc) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		sw := &startedWriter{ResponseWriter: w}
		err := h(sw, r)
		if err == nil {
			return
		}
		if sw.started {
			log.ErrorContext(r.Context(), "error after response started", "method", r.Method, "path", r.URL.Path, "error", err.Error())
			return
		}
		status, detail := publicError(err)
		if status >= 500 {
			log.ErrorContext(r.Context(), "request failed", "method", r.Method, "path", r.URL.Path, "status", status, "error", err.Error())
		}
		writeProblem(w, r, status, detail)
	})
}

type api struct {
	store *Store
}

func orderID(r *http.Request) (int, error) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || id <= 0 {
		return 0, &Error{Status: http.StatusNotFound, Msg: fmt.Sprintf("order %q not found", r.PathValue("id"))}
	}
	return id, nil
}

// notFound donne un message public aux erreurs ErrNotFound du stockage.
func notFound(err error, id int) error {
	if errors.Is(err, ErrNotFound) {
		return &Error{Status: http.StatusNotFound, Msg: fmt.Sprintf("order %d not found", id), Err: err}
	}
	return err
}

func writeJSON(w http.ResponseWriter, status int, v any) error {
	b, err := json.Marshal(v)
	if err != nil {
		return fmt.Errorf("encode response: %w", err)
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_, err = w.Write(append(b, '\n'))
	return err
}

func (a *api) show(w http.ResponseWriter, r *http.Request) error {
	id, err := orderID(r)
	if err != nil {
		return err
	}
	o, err := a.store.Get(r.Context(), id)
	if err != nil {
		return fmt.Errorf("show order: %w", notFound(err, id))
	}
	return writeJSON(w, http.StatusOK, o)
}

func (a *api) place(w http.ResponseWriter, r *http.Request) error {
	var in struct {
		SKU string `json:"sku"`
		Qty int    `json:"qty"`
	}
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<10))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&in); err != nil {
		if _, ok := errors.AsType[*http.MaxBytesError](err); ok {
			return err
		}
		return &Error{Status: http.StatusBadRequest, Msg: "invalid JSON body", Err: err}
	}
	switch {
	case in.SKU == "":
		return &Error{Status: http.StatusUnprocessableEntity, Msg: "sku is required"}
	case in.Qty <= 0:
		return &Error{Status: http.StatusUnprocessableEntity, Msg: "qty must be positive"}
	}
	o, err := a.store.Place(r.Context(), in.SKU, in.Qty)
	if err != nil {
		return fmt.Errorf("place order: %w", err)
	}
	w.Header().Set("Location", fmt.Sprintf("/orders/%d", o.ID))
	return writeJSON(w, http.StatusCreated, o)
}

func (a *api) cancel(w http.ResponseWriter, r *http.Request) error {
	id, err := orderID(r)
	if err != nil {
		return err
	}
	o, err := a.store.Cancel(r.Context(), id)
	if errors.Is(err, ErrCancelled) {
		return &Error{Status: http.StatusConflict, Msg: fmt.Sprintf("order %d is already cancelled", id), Err: err}
	}
	if err != nil {
		return fmt.Errorf("cancel order: %w", notFound(err, id))
	}
	return writeJSON(w, http.StatusOK, o)
}

func (a *api) invoice(w http.ResponseWriter, r *http.Request) error {
	id, err := orderID(r)
	if err != nil {
		return err
	}
	inv, err := a.store.Invoice(r.Context(), id)
	if err != nil {
		return fmt.Errorf("invoice: %w", notFound(err, id))
	}
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	_, err = w.Write([]byte(inv))
	return err
}

func (a *api) export(w http.ResponseWriter, r *http.Request) error {
	rc := http.NewResponseController(w)
	header := false
	return a.store.Each(r.Context(), func(o Order) error {
		if !header {
			w.Header().Set("Content-Type", "text/csv; charset=utf-8")
			fmt.Fprintln(w, "id,sku,qty,status")
			header = true
		}
		if _, err := fmt.Fprintf(w, "%d,%s,%d,%s\n", o.ID, o.SKU, o.Qty, o.Status); err != nil {
			return err
		}
		return rc.Flush()
	})
}

// NewApp assemble l'application : routes, adaptateur d'erreurs et
// middlewares (RequestID, puis AccessLog, puis Recover, de l'extérieur
// vers l'intérieur).
func NewApp(log *slog.Logger, st *Store) http.Handler {
	a := &api{store: st}
	mux := http.NewServeMux()
	mux.Handle("GET /orders/{id}", handle(log, a.show))
	mux.Handle("POST /orders", handle(log, a.place))
	mux.Handle("POST /orders/{id}/cancel", handle(log, a.cancel))
	mux.Handle("GET /orders/{id}/invoice", handle(log, a.invoice))
	mux.Handle("GET /orders.csv", handle(log, a.export))
	internal := func(w http.ResponseWriter, r *http.Request) {
		writeProblem(w, r, http.StatusInternalServerError, "")
	}
	return RequestID(AccessLog(log)(Recover(log, internal)(mux)))
}
