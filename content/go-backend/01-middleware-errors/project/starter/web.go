package atelier

import (
	"context"
	"log/slog"
	"net/http"
)

// HandlerFunc est un handler Atelier : il renvoie une erreur au lieu de
// l'écrire.
type HandlerFunc func(w http.ResponseWriter, r *http.Request) error

// Error est une erreur qui choisit son statut. Msg est public, Err privé.
type Error struct {
	Status int
	Msg    string
	Err    error
}

func (e *Error) Error() string { return e.Msg }

// Problem est la réponse d'erreur (RFC 9457) d'Atelier.
type Problem struct {
	Type      string `json:"type"`
	Title     string `json:"title"`
	Status    int    `json:"status"`
	Detail    string `json:"detail,omitempty"`
	Instance  string `json:"instance"`
	RequestID string `json:"request_id,omitempty"`
}

// Renderer écrit une réponse d'erreur. Il ne reçoit que le Problem, déjà
// débarrassé de tout ce qui est interne.
type Renderer func(w http.ResponseWriter, r *http.Request, p Problem)

type webState struct {
	log    *slog.Logger
	render Renderer
}

// SetLogger choisit le journal de l'application. Les messages écrits avec
// un contexte de requête reçoivent l'attribut request_id.
func (a *App) SetLogger(l *slog.Logger) { a.web.log = l }

// Logger renvoie le journal de l'application (slog.Default, avec
// request_id, si SetLogger n'a pas été appelé).
func (a *App) Logger() *slog.Logger {
	if a.web.log == nil {
		return slog.Default()
	}
	return a.web.log
}

// RenderErrors remplace l'écriture des réponses d'erreur.
func (a *App) RenderErrors(f Renderer) { a.web.render = f }

// RequestID renvoie l'identifiant de la requête dont ctx est le contexte.
func RequestID(ctx context.Context) string {
	// TODO (jalon 2)
	return ""
}

// endpoint construit le handler d'une route enregistrée sous pattern.
func (a *App) endpoint(pattern string, h HandlerFunc, mws []Middleware) http.Handler {
	// TODO (jalon 1) : adaptateur d'erreurs
	adapter := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := h(w, r); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
	})
	return chain(adapter, mws)
}

// stack enveloppe les middlewares globaux et le routeur.
func (a *App) stack(h http.Handler) http.Handler {
	// TODO (jalons 2 et 3)
	return h
}
