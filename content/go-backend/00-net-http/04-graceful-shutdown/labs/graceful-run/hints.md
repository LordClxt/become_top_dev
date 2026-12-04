## Hint 1
Lance `srv.Serve(ln)` dans une goroutine qui envoie son résultat dans un canal à un élément, puis `select` entre ce canal (échec de `Serve`) et `ctx.Done()` (arrêt demandé).

## Hint 2
`Serve` renvoie `http.ErrServerClosed` dès que `Shutdown` commence : ce n'est pas le signal de fin. C'est le retour de `Shutdown` qui dit que les requêtes sont terminées. Son contexte part de `context.Background()`, pas de `ctx`, qui est déjà annulé.

## Hint 3
Avant `Serve` : `base, cancelBase := context.WithCancelCause(context.Background())` et `srv.BaseContext = func(net.Listener) context.Context { return base }`. Chaque `r.Context()` en dérive. Si `Shutdown` renvoie une erreur : `cancelBase(ErrShutdown)`, `srv.Close()`, puis `fmt.Errorf("graceful shutdown: %w", err)`.
