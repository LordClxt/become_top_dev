package lab

import (
	"context"
	"errors"
	"fmt"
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
	// Les requêtes ne doivent pas être annulées dès le signal d'arrêt : elles partent d'un
	// contexte qui garde les valeurs de ctx, mais pas son annulation.
	base, cancelBase := context.WithCancelCause(context.WithoutCancel(ctx))
	defer cancelBase(nil)
	srv.BaseContext = func(net.Listener) context.Context { return base }

	errc := make(chan error, 1)
	go func() { errc <- srv.Serve(ln) }()

	select {
	case err := <-errc:
		return err
	case <-ctx.Done():
	}

	sctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), grace)
	defer cancel()
	if err := srv.Shutdown(sctx); err != nil {
		cancelBase(ErrShutdown)
		srv.Close()
		<-errc
		return fmt.Errorf("shutdown: %w", err)
	}
	<-errc
	return nil
}
