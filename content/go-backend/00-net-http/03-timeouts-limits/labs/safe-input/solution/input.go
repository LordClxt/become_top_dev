// Package web contient les aides HTTP de Comptoir.
package web

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"strings"
	"time"
)

// NewServer renvoie le serveur HTTP de Comptoir, avec des délais et des
// limites qui le protègent des clients lents ou trop gourmands.
func NewServer(addr string, h http.Handler) *http.Server {
	return &http.Server{
		Addr:              addr,
		Handler:           h,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      60 * time.Second,
		IdleTimeout:       2 * time.Minute,
		MaxHeaderBytes:    32 << 10,
	}
}

// RequestError est une erreur due à la requête du client : Status est le
// statut HTTP à renvoyer, Msg un message sûr à lui montrer.
type RequestError struct {
	Status int
	Msg    string
}

func (e *RequestError) Error() string { return fmt.Sprintf("%d %s", e.Status, e.Msg) }

func bad(msg string) *RequestError { return &RequestError{Status: http.StatusBadRequest, Msg: msg} }

// DecodeJSON lit le corps JSON de r dans dst. Le corps est limité à max
// octets. Toute erreur renvoyée est un *RequestError.
func DecodeJSON(w http.ResponseWriter, r *http.Request, dst any, max int64) error {
	mt, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || mt != "application/json" {
		return &RequestError{Status: http.StatusUnsupportedMediaType, Msg: "Content-Type must be application/json"}
	}
	r.Body = http.MaxBytesReader(w, r.Body, max)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		return decodeError(err, max)
	}
	if err := dec.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		var mbe *http.MaxBytesError
		if errors.As(err, &mbe) {
			return decodeError(err, max)
		}
		return bad("body must contain a single JSON value")
	}
	return nil
}

func decodeError(err error, max int64) *RequestError {
	var (
		syntax *json.SyntaxError
		typ    *json.UnmarshalTypeError
		mbe    *http.MaxBytesError
	)
	switch {
	case errors.As(err, &mbe):
		return &RequestError{Status: http.StatusRequestEntityTooLarge, Msg: fmt.Sprintf("body exceeds %d bytes", max)}
	case errors.Is(err, io.EOF):
		return bad("empty body")
	case errors.Is(err, io.ErrUnexpectedEOF):
		return bad("malformed JSON")
	case errors.As(err, &syntax):
		return bad(fmt.Sprintf("malformed JSON at byte %d", syntax.Offset))
	case errors.As(err, &typ):
		return bad(fmt.Sprintf("field %q has the wrong type", typ.Field))
	case strings.HasPrefix(err.Error(), "json: unknown field "):
		return bad("unknown field " + strings.TrimPrefix(err.Error(), "json: unknown field "))
	default:
		return bad("malformed JSON")
	}
}
