# Relay : une suite de tests qui tient la route

Le code de Relay est correct : `job.go` (validation des jobs, délai entre deux tentatives), `api.go` (l'API HTTP) et `memqueue.go` (la file en mémoire). Tu ne le modifies pas. Ton travail est d'écrire les trois fichiers de tests qui le protégeront de la prochaine modification malheureuse.

Chaque étape est notée par **mutation** : le correcteur introduit un petit bug à la fois dans le code, relance tes tests, et liste les mutants qui survivent. Tes tests doivent passer sur le code correct et échouer sur chaque mutant.

## Étape 1 : `job_test.go`

- Un test de table pour `Validate` : chaque sorte connue, une sorte inconnue, un payload **exactement** à la limite et un octet au-dessus, les priorités aux deux bornes et juste au-delà. Vérifie l'erreur avec `errors.Is`.
- Un test de table pour `Backoff` : avant la première reprise, les premières tentatives, et le plafond.

## Étape 2 : `api_test.go`

- Écris un `QueueStub` dont les méthodes appellent des champs de type fonction.
- Avec `httptest.NewRecorder` et `API{Queue: stub}.Handler()`, teste `POST /jobs` (créé, JSON illisible, job invalide, file pleine, autre erreur de la file) et `GET /jobs/{id}` (trouvé, absent, autre erreur).
- Le stub enregistre ce qu'il reçoit : le job transmis à la file doit être celui de la requête, et l'identifiant demandé celui de l'URL.
- Vérifie la réponse elle-même : statut, `Content-Type`, et le JSON décodé dans une `map` ou un `Job`.

## Étape 3 : `memqueue_test.go`

- La capacité : une file pleine renvoie `ErrFull`, et `Take` libère une place.
- Les identifiants `job-1`, `job-2`… et `Get`, y compris pour un identifiant absent.
- L'ordre de `Take` : la plus haute priorité d'abord, et à priorité égale le plus ancien.
- Un test **concurrent** : plusieurs goroutines appellent `Enqueue`, `Len`, `Get` et `Take` en même temps. Cette étape est notée avec `go test -race` : deux mutants retirent un verrou, et seul un test concurrent les élimine.
