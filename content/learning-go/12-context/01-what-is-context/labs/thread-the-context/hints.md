## Hint 1
Un contexte se transmet comme n'importe quel paramètre : `s.Retry(r.Context(), id)`, puis `s.Store.Find(ctx, id)` et `s.Notifier.Notify(ctx, j)`. Si tu vois `context.Background()` ailleurs que dans `main` ou dans un test, c'est presque toujours un oubli.

## Hint 2
`http.NewRequestWithContext(ctx, http.MethodPost, n.URL, bytes.NewReader(body))` remplace `http.NewRequest`. Quand `ctx` expire, `Do` renvoie une erreur qui vérifie `errors.Is(err, context.DeadlineExceeded)`, à condition que tu l'enveloppes avec `%w`.

## Hint 3
Pour le 503, teste `r.Context().Err() != nil` **après** le cas `ErrNotFound`, et avant le cas général.
