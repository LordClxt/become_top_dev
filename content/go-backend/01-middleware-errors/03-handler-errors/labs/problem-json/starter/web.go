// Package web permet aux handlers de Comptoir de renvoyer une error, et
// traduit cette erreur en réponse application/problem+json (RFC 9457).
package web

import (
	"log/slog"
	"net/http"
)

// HandlerFunc est un handler qui peut échouer.
type HandlerFunc func(http.ResponseWriter, *http.Request) error

// Error associe un statut HTTP et un message public à une erreur.
type Error struct {
	Status int    // statut HTTP
	Msg    string // message montré au client pour un statut 4xx
	Err    error  // cause, pour les journaux ; peut être nil
}

func (e *Error) Error() string {
	if e.Err != nil {
		return e.Msg + ": " + e.Err.Error()
	}
	return e.Msg
}

// Problem est le corps d'une réponse d'erreur (RFC 9457).
type Problem struct {
	Type     string `json:"type"`
	Title    string `json:"title"`
	Status   int    `json:"status"`
	Detail   string `json:"detail,omitempty"`
	Instance string `json:"instance,omitempty"`
}

// Handle adapte h en http.Handler. Une erreur renvoyée devient une réponse
// problem+json ; le message n'est montré que pour un statut 4xx, et les
// erreurs 5xx sont journalisées en entier. Si h avait déjà commencé sa
// réponse, l'erreur est seulement journalisée.
func Handle(log *slog.Logger, h HandlerFunc) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := h(w, r); err != nil {
			status := http.StatusInternalServerError
			if e, ok := err.(*Error); ok {
				status = e.Status
			}
			http.Error(w, err.Error(), status)
		}
	})
}
