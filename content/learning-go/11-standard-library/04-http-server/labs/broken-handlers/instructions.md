## Le contexte

L'API de Relay a été écrite vite. Elle compile, `go vet` ne dit rien, et pourtant les rapports s'accumulent :

- `GET /jobs/j1` répond 404 alors que le job vient d'être créé ;
- les réponses JSON arrivent avec `Content-Type: text/plain; charset=utf-8` ;
- un `POST /jobs` invalide répond 400, mais le corps contient aussi du JSON, et un job vide est enregistré ;
- une requête **sans jeton** reçoit 401… et crée quand même le job.

Le journal du serveur répète aussi `http: superfluous response.WriteHeader call`.

## Ta mission

Trouve et corrige les **quatre** bugs dans `api.go`. Les routes, les formats et les messages ne changent pas.

Les tests vérifient :

- `POST /jobs` valide → 201, `Location: /jobs/<id>`, `Content-Type: application/json` ;
- `GET /jobs/<id>` → 200 et le job en JSON, ou 404 ;
- un job invalide (JSON cassé ou `id` vide) → 400 `invalid job`, **rien d'autre** dans le corps, et rien d'enregistré ;
- sans jeton ou avec un mauvais jeton → 401 `unauthorized`, **rien d'autre**, et rien d'enregistré.

Lance `go test ./...` pour vérifier.
