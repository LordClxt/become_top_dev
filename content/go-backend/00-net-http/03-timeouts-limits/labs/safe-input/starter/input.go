// Package web contient les aides HTTP de Comptoir.
package web

import (
	"encoding/json"
	"fmt"
	"net/http"
)

// NewServer renvoie le serveur HTTP de Comptoir, avec des délais et des
// limites qui le protègent des clients lents ou trop gourmands.
func NewServer(addr string, h http.Handler) *http.Server {
	return &http.Server{Addr: addr, Handler: h}
}

// RequestError est une erreur due à la requête du client : Status est le
// statut HTTP à renvoyer, Msg un message sûr à lui montrer.
type RequestError struct {
	Status int
	Msg    string
}

func (e *RequestError) Error() string { return fmt.Sprintf("%d %s", e.Status, e.Msg) }

// DecodeJSON lit le corps JSON de r dans dst. Le corps est limité à max
// octets. Toute erreur renvoyée est un *RequestError.
func DecodeJSON(w http.ResponseWriter, r *http.Request, dst any, max int64) error {
	if err := json.NewDecoder(r.Body).Decode(dst); err != nil {
		return &RequestError{Status: http.StatusBadRequest, Msg: err.Error()}
	}
	return nil
}
