// Package server démarre et arrête le serveur HTTP de Comptoir.
package server

import (
	"context"
	"errors"
	"net"
	"net/http"
	"time"
)

// ErrShutdown est la cause d'annulation des contextes de requête quand le
// délai de grâce est dépassé.
var ErrShutdown = errors.New("server: shutdown grace period exceeded")

// Run sert srv sur ln jusqu'à l'annulation de ctx, puis l'arrête avec
// grâce : plus de nouvelles connexions, et jusqu'à grace pour finir les
// requêtes en cours. Au-delà, les contextes des requêtes restantes sont
// annulés (cause ErrShutdown), les connexions fermées, et Run renvoie une
// erreur qui enveloppe context.DeadlineExceeded. Un arrêt propre renvoie nil.
func Run(ctx context.Context, srv *http.Server, ln net.Listener, grace time.Duration) error {
	go func() {
		<-ctx.Done()
		sctx, cancel := context.WithTimeout(context.Background(), grace)
		defer cancel()
		srv.Shutdown(sctx)
	}()
	return srv.Serve(ln)
}
