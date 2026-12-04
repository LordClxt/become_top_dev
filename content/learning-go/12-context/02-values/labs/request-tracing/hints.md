## Hint 1
```go
type ctxKey int

const (
	_ ctxKey = iota
	requestIDKey
	userKey
)
```
`ctx.Value(requestIDKey)` ne trouvera jamais une valeur rangée sous la clé `1` d'un autre package : les clés sont comparées avec leur type.

## Hint 2
Dans `Trace` : `next.ServeHTTP(w, r.WithContext(ContextWithRequestID(r.Context(), id)))`. Pour `Detach`, le package `context` a exactement ce qu'il faut depuis Go 1.21 : `context.WithoutCancel`.

## Hint 3
Une struct qui intègre `slog.Handler` hérite de `WithAttrs` et `WithGroup`, mais ces méthodes renvoient le handler **intérieur**. Redéfinis-les : `return ContextHandler{h.Handler.WithAttrs(attrs)}`. Dans `Handle`, `r.AddAttrs(slog.String("request_id", id))` avant d'appeler `h.Handler.Handle(ctx, r)`.
