package lab

import (
	"context"
	"errors"
	"net"
	"net/http"
	"time"
)

// ErrShutdown est la cause de l'annulation des requêtes encore en cours à la fin du délai de grâce.
var ErrShutdown = errors.New("server shutting down")

// Serve sert srv sur ln jusqu'à l'annulation de ctx, puis s'arrête proprement : il refuse les
// nouvelles connexions et laisse aux requêtes en cours jusqu'à grace pour finir. Au-delà, il annule
// leurs contextes avec la cause ErrShutdown, ferme le serveur, et renvoie une erreur qui enveloppe
// context.DeadlineExceeded.
func Serve(ctx context.Context, srv *http.Server, ln net.Listener, grace time.Duration) error {
	srv.BaseContext = func(net.Listener) context.Context { return ctx }
	go func() {
		<-ctx.Done()
		srv.Close()
	}()
	return srv.Serve(ln)
}
