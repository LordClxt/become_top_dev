## Hint 1
Une seule enveloppe sert aux deux middlewares : un `recorder` avec `status` et `bytes`, dont `WriteHeader` note le premier code et `Write` note 200 s'il n'y a pas encore de code, puis ajoute `n` à `bytes`. `status != 0` veut dire « la réponse a commencé ».

## Hint 2
Dans `Recover`, copie les en-têtes avec `w.Header().Clone()` **avant** d'appeler `next`. Dans le `defer`, si rien n'est parti, vide `w.Header()` et remets la copie avant `http.Error`. Compare la valeur rattrapée à `http.ErrAbortHandler` avant de journaliser.

## Hint 3
Pour `AccessLog`, écris la ligne dans un `defer` : il s'exécute aussi pendant une panique. Un booléen `aborted := true`, passé à `false` juste après `next.ServeHTTP`, dit si `next` est revenu normalement. Ne rattrape pas la panique dans `AccessLog`.
