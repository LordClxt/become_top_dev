## Contexte

Relay reçoit désormais ses jobs par HTTP. La première version a tenu une journée :

- un client a envoyé `{"kind": "email", "prio": 3}` : la faute de frappe est passée inaperçue, et le job est parti avec la priorité 0 ;
- un script a posté un fichier de 2 Go par erreur : le serveur a tout chargé en mémoire avant de s'arrêter ;
- une panique dans un handler a coupé la connexion sans réponse, et rien dans les journaux ne permettait de retrouver la requête ;
- l'équipe données veut exporter tous les jobs, et en importer des milliers d'un coup.

`store.go` est fourni : un stockage en mémoire, sûr en concurrence. Ne le modifie pas. Tu travailles dans `api.go`, `middleware.go` et `stream.go`.

Toutes les réponses d'erreur sont en JSON, `{"error": "message"}`, avec `Content-Type: application/json`.

## Jalon 1 : des routes qui valident ce qu'elles reçoivent (`api.go`)

**`POST /jobs`** accepte `{"kind": "email", "priority": 3, "payload": {…}}` :

| Situation | Statut |
|---|---|
| `Content-Type` absent ou différent de `application/json` (les paramètres comme `; charset=utf-8` sont acceptés) | 415 |
| JSON illisible, champ inconnu, ou plus d'un objet dans le corps | 400 |
| corps de plus de `MaxBody` octets (1 Mio) | 413 |
| `kind` vide, ou `priority` hors de 0 à 9 | 422 |
| sinon : le job est ajouté au `Store` | 201, `Location: /jobs/j1`, le job en JSON |

Aucune requête refusée ne doit ajouter de job.

**`GET /jobs/{id}`** renvoie le job, ou 404 en JSON.

## Jalon 2 : tracer chaque requête (`middleware.go`)

- **`RequestID`** : si la requête porte un `X-Request-Id` de 1 à 64 caractères parmi lettres, chiffres et `-` (un équilibreur de charge l'a peut-être déjà créé), garde-le. Sinon, crée-en un avec `NewID()` et **remplace** l'en-tête de la requête. Dans les deux cas, renvoie-le au client dans l'en-tête de réponse `X-Request-Id`.
- **`AccessLog(log)`** : une ligne `request` par requête, avec `request_id`, `method`, `path`, `status`, `bytes` et `duration`. Le niveau dépend du statut : Error pour 5xx, Warn pour 4xx, Info sinon.
- **`Recover(log)`** : rattrape une panique, la journalise (message `panic`, niveau Error, attributs `request_id` et `value`), et répond `500 {"error": "internal error"}` si rien n'a encore été envoyé. Le client ne doit jamais voir le détail de la panique. Relance `http.ErrAbortHandler`.
- **`(*API).Wrap(h)`** applique les trois dans le bon ordre, pour que **la requête qui panique apparaisse dans le journal d'accès avec le statut 500**. `Routes` l'utilise déjà.
- **`NewServer(addr, h, log)`** renvoie un `*http.Server` dont aucun délai ne vaut zéro (`ReadHeaderTimeout`, `ReadTimeout`, `WriteTimeout`, `IdleTimeout`), et dont `ErrorLog` écrit dans `log` au niveau Error.

## Jalon 3 : exporter et importer en flux (`stream.go`)

- **`GET /jobs/export`** écrit tous les jobs en **NDJSON** (`Content-Type: application/x-ndjson`), un objet JSON par ligne, et **envoie chaque ligne tout de suite** avec `http.NewResponseController(w).Flush()`. Un `?kind=email` ne garde que ces jobs.
- **`POST /jobs/import`** (`Content-Type: application/x-ndjson`, sinon 415) lit au plus 1 Mio. Chaque ligne non vide est un job, validé comme pour `POST /jobs`. À la première ligne fautive, réponds 400 avec un message qui commence par `line N: ` et **n'ajoute aucun job**. Un corps trop gros donne 413. Sinon, ajoute tous les jobs d'un coup et réponds `{"imported": N}`.

Lance `go test ./... -run TestM1` (puis `TestM2`, `TestM3`) pour valider jalon par jalon.
