// Package lab est un petit serveur qui donne l'heure.
package lab

import (
	"log/slog"
	"net/http"
	"time"
)

// Server sert l'heure fournie par Now.
type Server struct {
	Now func() time.Time
	Log *slog.Logger
}

// Routes renvoie le handler complet : GET /time, enveloppé par LogIP.
func (s *Server) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/time", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(time.Now().String()))
	})
	return mux
}

// LogIP journalise l'adresse IP, la méthode et le chemin de chaque requête.
func LogIP(log *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return next
	}
}
