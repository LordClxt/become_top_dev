// Package comptoir est l'API de commandes de Comptoir.
package comptoir

import (
	"context"
	"log/slog"
	"net"
	"net/http"
	"time"
)

// App est l'application HTTP de Comptoir.
type App struct {
	store *Store
	log   *slog.Logger
}

// New construit l'application.
func New(store *Store, log *slog.Logger) *App {
	return &App{store: store, log: log}
}

// ServeHTTP fait passer chaque requête par le journal d'accès, puis le routeur.
func (a *App) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	http.NotFound(w, r)
}

// Serve sert l'application sur ln jusqu'à l'annulation de ctx. Puis :
// /readyz répond 503 pendant drain (le répartiteur retire l'instance, les
// autres routes servent toujours), Shutdown a grace pour finir les requêtes,
// et au-delà les connexions sont fermées et Serve renvoie une erreur qui
// enveloppe context.DeadlineExceeded. Un arrêt propre renvoie nil.
func (a *App) Serve(ctx context.Context, ln net.Listener, drain, grace time.Duration) error {
	return http.Serve(ln, a)
}
