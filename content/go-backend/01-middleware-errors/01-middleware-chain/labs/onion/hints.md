## Hint 1
Pour que le premier middleware soit le plus à l'extérieur, il doit envelopper en dernier : parcours `mws` de la fin vers le début.

## Hint 2
Dans `RequireToken`, `http.Error` n'arrête pas la fonction : écris `return`. `subtle.ConstantTimeCompare([]byte(got), []byte("Bearer "+token)) == 1`. Pose `WWW-Authenticate` avant `http.Error`.

## Hint 3
Pour `ServerTiming`, enveloppe `w` dans une structure dont `WriteHeader` et `Write` posent l'en-tête **une seule fois** juste avant de déléguer. Après `next.ServeHTTP`, si rien n'a été écrit, pose-le encore : le serveur n'enverra les en-têtes qu'après ton retour. Ajoute `Unwrap() http.ResponseWriter`.
