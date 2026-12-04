## Hint 1
Garde la fonction d'annulation dans le `Group` : `ctx, cancel := context.WithCancelCause(ctx)` puis `&Group{cancel: cancel}`. Un `sync.Once` garantit que seule la première erreur est retenue et transmise à `cancel(err)`.

## Hint 2
Le sémaphore : `g.sem = make(chan struct{}, n)`. Dans `Go`, `g.sem <- struct{}{}` **avant** de lancer la goroutine (c'est là qu'on attend une place), et `<-g.sem` dans un `defer` de la goroutine.

## Hint 3
Dans `FetchAll`, la variable `ctx` renvoyée par `WithContext` doit remplacer celle reçue : `g, ctx := WithContext(ctx)`. Chaque goroutine écrit dans `jobs[i]`, une case différente : pas besoin de verrou.
