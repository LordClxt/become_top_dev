## Hint 1
`rec.Header()` renvoie la table que le handler modifie, même après l'envoi. `rec.Result().Header` est la copie prise au moment de `WriteHeader` : c'est elle que le client aurait reçue. Remplace l'un par l'autre dans le test, et il échoue.

## Hint 2
Un `defer` s'exécute après le dernier `Write` : trop tard pour un en-tête. Calcule la durée juste avant `WriteHeader(201)`. Et après `http.Error`, le handler continue tant que tu n'écris pas `return`.

## Hint 3
Dans `Show`, `Write` avant `WriteHeader` envoie un 200 implicite : utilise `http.Error(w, "order not found", http.StatusNotFound)`. `Cache-Control` doit être posé avant `Encode`.
