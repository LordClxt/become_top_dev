## Hint 1
Pour que le premier middleware soit le plus extérieur, il doit envelopper **en dernier** : parcours la liste à l'envers, `for i := len(mws) - 1; i >= 0; i--`.

## Hint 2
Une struct qui intègre `http.ResponseWriter` hérite de ses méthodes ; redéfinis seulement `WriteHeader` (retiens le premier code) et `Write` (compte les octets, et retiens 200 si aucun code n'a été donné). Ajoute `func (r *recorder) Unwrap() http.ResponseWriter` : `http.ResponseController` s'en sert pour trouver `Flush` sur le `ResponseWriter` d'origine.

## Hint 3
Dans `Recover`, place le `defer func() { if p := recover(); p != nil { … } }()` **avant** d'appeler `next.ServeHTTP`, et passe au handler ton enveloppe : elle te dit si un statut est déjà parti. `if p == http.ErrAbortHandler { panic(p) }` relance cette panique particulière.
