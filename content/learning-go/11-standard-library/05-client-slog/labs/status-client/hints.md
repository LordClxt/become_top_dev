## Hint 1
Le délai se règle sur le client : `&http.Client{Timeout: timeout}`. Il couvre toute la requête, de la connexion jusqu'à la lecture du corps.

## Hint 2
Place `defer res.Body.Close()` juste après avoir vérifié l'erreur de `Do`, **avant** de regarder le statut : ainsi les retours anticipés (404, 502) ferment aussi le corps.

## Hint 3
`io.ReadAll(io.LimitReader(res.Body, 200))` lit au plus 200 octets. Pour le journal, `c.Log.LogAttrs(ctx, slog.LevelDebug, "http request", slog.String("method", req.Method), slog.Int("status", res.StatusCode), slog.Duration("duration", time.Since(start)), …)`.
