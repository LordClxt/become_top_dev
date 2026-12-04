## Hint 1
`type ctxKey struct{}` puis `context.WithValue(ctx, ctxKey{}, id)`. Pour lire sans paniquer : `id, ok := ctx.Value(ctxKey{}).(string)`, la forme à deux valeurs de l'assertion de type.

## Hint 2
`r.WithContext(ctx)` renvoie une **copie** de la requête : c'est elle qu'il faut passer à `next.ServeHTTP`. Pose l'en-tête de réponse avant `next`. Pour la validation, parcours les octets de la chaîne : un caractère non ASCII comme `é` fait plusieurs octets, tous hors de la liste.

## Hint 3
Dans `Handle`, `rec = rec.Clone()` puis `rec.AddAttrs(slog.String("request_id", id))` avant de déléguer. `WithAttrs` renvoie `&Handler{inner: h.inner.WithAttrs(attrs)}`, et de même pour `WithGroup` : renvoyer `h.inner.WithAttrs(attrs)` tout court perd ton enveloppe.
