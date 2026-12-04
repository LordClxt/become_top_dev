## Hint 1
Lis `statusWriter.WriteHeader` : il retient le code mais ne le transmet pas. Un handler qui appelle `WriteHeader(204)` sans écrire de corps n'envoie donc jamais son statut, et le serveur répond 200. Et un `Write` sans `WriteHeader` laisse `status` à 0.

## Hint 2
`http.NewResponseController(w).Flush()` cherche `Flush` sur `w`, puis remonte par `Unwrap() http.ResponseWriter`. L'enveloppe n'a ni l'un ni l'autre. Et une fois le flux commencé, `http.Error` ne peut plus changer le statut : il ajoute du texte au flux.

## Hint 3
`Store.Get` renvoie `fmt.Errorf("store: get %q: %w", id, ErrNotFound)` : ce n'est pas `ErrNotFound`, c'est une erreur qui l'enveloppe. `err == ErrNotFound` est faux, `errors.Is(err, ErrNotFound)` est vrai. Même problème dans `DELETE`, qui répond 404 à toute erreur.
