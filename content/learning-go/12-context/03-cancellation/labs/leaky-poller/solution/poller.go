package lab

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"
)

// ErrStopped signale un appel interrompu parce que le poller s'arrête.
var ErrStopped = errors.New("poller stopped")

// Source renvoie les identifiants des jobs prêts.
type Source func(ctx context.Context) ([]string, error)

// Poller interroge Source toutes les Interval et publie les identifiants sur un canal.
type Poller struct {
	Source   Source
	Interval time.Duration
}

// Start lance la boucle. Elle s'arrête quand ctx est annulé ou quand stop est appelée ;
// le canal est alors fermé.
func (p *Poller) Start(ctx context.Context) (ids <-chan string, stop func()) {
	ctx, cancel := context.WithCancel(ctx)
	out := make(chan string)
	go p.loop(ctx, out)
	return out, cancel
}

func (p *Poller) loop(ctx context.Context, out chan<- string) {
	defer close(out)
	t := time.NewTicker(p.Interval)
	defer t.Stop()
	for {
		ids, err := p.Source(ctx)
		if err == nil {
			for _, id := range ids {
				select {
				case out <- id:
				case <-ctx.Done():
					return
				}
			}
		}
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
	}
}

// Drain passe chaque identifiant à handle, jusqu'à la fermeture du canal ou l'annulation de ctx.
func Drain(ctx context.Context, in <-chan string, handle func(string)) {
	for {
		select {
		case id, ok := <-in:
			if !ok {
				return
			}
			handle(id)
		case <-ctx.Done():
			return
		}
	}
}

// Fetch lit la liste des jobs prêts sur url. Si ctx a été annulé, l'erreur enveloppe ErrStopped.
func Fetch(ctx context.Context, client *http.Client, url string) ([]string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	res, err := client.Do(req)
	if err != nil {
		if errors.Is(err, context.Canceled) {
			return nil, fmt.Errorf("fetch: %w", ErrStopped)
		}
		return nil, err
	}
	defer res.Body.Close()
	var ids []string
	err = json.NewDecoder(res.Body).Decode(&ids)
	return ids, err
}
