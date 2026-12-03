## Hint 1
Jalon 1 : `mime.ParseMediaType(r.Header.Get("Content-Type"))` sépare le type de ses paramètres. `json.NewDecoder(http.MaxBytesReader(w, r.Body, MaxBody))`, puis `dec.DisallowUnknownFields()`. Après le `Decode`, un second appel `dec.Token()` doit renvoyer `io.EOF` : sinon il reste des données. Une erreur de taille se reconnaît avec `errors.AsType[*http.MaxBytesError](err)`.

## Hint 2
Jalon 2 : pour que `AccessLog` voie le 500 écrit par `Recover`, `Recover` doit être **à l'intérieur** : `RequestID(AccessLog(log)(Recover(log)(h)))`. Les deux ont besoin de connaître le statut écrit : réutilise une enveloppe de `ResponseWriter` qui retient le premier statut et compte les octets, avec une méthode `Unwrap`. `slog.NewLogLogger(log.Handler(), slog.LevelError)` donne le `*log.Logger` attendu par `ErrorLog`.

## Hint 3
Jalon 3 : pour l'import, un `bufio.Scanner` sur `http.MaxBytesReader(…)`, avec `sc.Buffer(make([]byte, 64*1024), MaxBody)` pour accepter de longues lignes. Accumule les jobs validés dans une tranche et n'appelle `a.Store.Add(jobs...)` qu'après la boucle et `sc.Err()`. Pour l'export, `json.NewEncoder(w).Encode(j)` ajoute déjà le saut de ligne ; ignore `http.ErrNotSupported` au moment du `Flush`.
