## Hint 1
Ajoute à `*Error` les méthodes `Unwrap() error` et `StatusCode() int`. Puis cherche dans la chaîne avec une interface : `type statusError interface { error; StatusCode() int }` et `errors.AsType[statusError](err)` (ou `errors.As` avec un pointeur vers cette interface).

## Hint 2
Le titre est `http.StatusText(status)`. Pour le détail d'un `*Error`, fais une assertion de type sur la valeur trouvée par `AsType` : c'est elle qui a choisi le statut, pas l'erreur extérieure qui porte le contexte.

## Hint 3
Pour savoir si le handler a écrit, enveloppe `w` dans une structure dont `WriteHeader` et `Write` notent `started = true` avant de déléguer, et qui a `Unwrap() http.ResponseWriter`. Passe cette enveloppe au handler.
