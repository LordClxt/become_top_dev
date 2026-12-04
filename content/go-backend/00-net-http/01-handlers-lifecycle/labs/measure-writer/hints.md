## Hint 1
L'ordre d'une réponse ne se négocie pas : en-têtes dans `w.Header()`, puis `WriteHeader(status)`, puis `Write(corps)`. Tout ce que tu mets dans `w.Header()` après `WriteHeader` ou après le premier `Write` reste en mémoire et ne part jamais.

## Hint 2
Pour ne rien envoyer quand l'encodage échoue, encode d'abord dans une `[]byte` avec `json.Marshal`. Tant que tu n'as appelé ni `WriteHeader` ni `Write`, tu peux encore choisir le statut 500.

## Hint 3
Dans l'enveloppe, le premier statut gagne : retiens `code` seulement si tu n'as encore rien retenu, et considère qu'un `Write` sans `WriteHeader` vaut 200. Après le handler, un statut encore à zéro veut dire 200 aussi. Ajoute `func (m *measuredWriter) Unwrap() http.ResponseWriter { return m.ResponseWriter }` pour que `ResponseController` trouve `Flush`.
