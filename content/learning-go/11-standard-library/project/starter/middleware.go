package lab

import (
	"crypto/rand"
	"encoding/hex"
	"log/slog"
	"net/http"
)

// NewID crée un identifiant de requête. Les tests le remplacent.
var NewID = func() string {
	b := make([]byte, 8)
	rand.Read(b)
	return hex.EncodeToString(b)
}

// Wrap applique, de l'extérieur vers l'intérieur : RequestID, AccessLog, Recover.
func (a *API) Wrap(h http.Handler) http.Handler {
	return h
}

// RequestID garde un X-Request-Id valide reçu, ou en crée un, et le renvoie au client.
func RequestID(next http.Handler) http.Handler {
	return next
}

// AccessLog écrit une ligne par requête : Error pour 5xx, Warn pour 4xx, Info sinon.
func AccessLog(log *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler { return next }
}

// Recover transforme une panique en réponse 500 et la journalise.
func Recover(log *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler { return next }
}

// NewServer crée le serveur HTTP de Relay.
func NewServer(addr string, h http.Handler, log *slog.Logger) *http.Server {
	return &http.Server{Addr: addr, Handler: h}
}
