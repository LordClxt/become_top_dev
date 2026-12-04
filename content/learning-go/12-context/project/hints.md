## Hint 1
Jalon 1 : la boucle d'un worker est un `for { select { case <-ctx.Done(): return; case j, ok := <-jobs: … } }`, et l'envoi du résultat est lui aussi un `select` avec `<-ctx.Done()`. Mets l'exécution d'un job dans une méthode à part : `ctx, cancel := context.WithTimeoutCause(ctx, timeout, ErrJobTimeout)` puis `defer cancel()` s'y placent naturellement.

## Hint 2
Jalon 2 : `base, cancelBase := context.WithCancelCause(context.WithoutCancel(ctx))`, puis `srv.BaseContext = func(net.Listener) context.Context { return base }`. Lance `srv.Serve(ln)` dans une goroutine qui renvoie son erreur sur un canal, attends `ctx.Done()`, puis `srv.Shutdown(sctx)` avec `sctx` limité à `grace`. Si `Shutdown` échoue : `cancelBase(ErrShutdown)`, `srv.Close()`, et attends la fin de `Serve`.

## Hint 3
Jalon 3 : `select { case a.Queue <- j: …202… case <-r.Context().Done(): …503… }`. Dans le worker, `if j.RequestID != "" { ctx = ContextWithRequestID(ctx, j.RequestID) }` avant de créer le contexte du job, et `p.Log.LogAttrs(ctx, …)` avec ce contexte.
