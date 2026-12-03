---
id: go-ch11-l05
title: "Appeler d'autres services et journaliser : http.Client et log/slog"
source: { chapter: 13, pages: "360-371" }
duration_min: 50
concepts:
  - id: go-http-client
    label: "Un seul *http.Client par programme, partagé entre goroutines ; une requête se construit avec http.NewRequestWithContext puis client.Do ; un statut 404 ou 500 n'est pas une erreur de Do"
  - id: go-http-client-timeout
    label: "http.DefaultClient (et http.Get, http.Post) n'a aucun délai ; Client.Timeout couvre toute la requête, lecture du corps comprise, et le contexte de la requête l'arrête aussi"
  - id: go-http-body-close
    label: "Toujours fermer res.Body, même pour une réponse d'erreur : sinon la connexion et ses goroutines restent bloquées ; Close lit jusqu'à 256 Kio restants pour réutiliser la connexion"
  - id: go-slog
    label: "log/slog écrit des journaux structurés : un message fixe suivi de paires clé/valeur ; slog.New(handler) choisit le format (TextHandler, JSONHandler) et le niveau minimal"
  - id: go-slog-attrs
    label: "LogAttrs et les constructeurs slog.String, slog.Int, slog.Duration évitent les paires mal formées (!BADKEY) ; logger.With ajoute des champs à toutes les lignes suivantes"
  - id: go-slog-handler
    label: "Un slog.Handler décide du format et du filtrage ; HandlerOptions fixe Level (ou un LevelVar modifiable à chaud) et ReplaceAttr ; slog.NewLogLogger relie l'ancien package log à slog"
glossary:
  - term: "client HTTP"
    definition: "Code qui envoie des requêtes HTTP à un autre service et lit ses réponses. En Go, un *http.Client."
  - term: "pool de connexions"
    definition: "Ensemble de connexions TCP gardées ouvertes pour être réutilisées par les requêtes suivantes vers le même serveur, ce qui évite de rouvrir une connexion à chaque fois."
  - term: "journal structuré"
    definition: "Journal dont chaque ligne a un format documenté (texte clé=valeur ou JSON), qu'un programme peut lire, filtrer et compter."
  - term: "niveau de journal"
    definition: "Gravité d'un message : Debug, Info, Warn, Error. Un logger n'écrit que les messages au-dessus de son niveau minimal."
visuals: [go-ch11-connection-pool]
labs: [go-ch11-l05-lab-status-client]
xp: 60
checkpoints:
  - id: c1
    type: single
    prompt: "Le planificateur appelle `http.Get(url)` toutes les minutes. Un jour, le service distant accepte la connexion mais ne répond plus. Que se passe-t-il ?"
    choices:
      - "http.Get abandonne après 30 secondes"
      - "L'appel attend indéfiniment : http.Get utilise http.DefaultClient, dont le Timeout vaut 0, c'est-à-dire aucun délai"
      - "http.Get renvoie une erreur 504"
      - "Le système d'exploitation coupe la connexion après une minute"
    answer: 1
    explanation: "Vérifié avec Go 1.27 : http.DefaultClient.Timeout vaut 0s. Le livre le dit : n'utilise pas DefaultClient ni les fonctions http.Get, http.Head et http.Post en production. Crée ton propre client avec un Timeout."
    concept: go-http-client-timeout
  - id: c2
    type: code-output
    prompt: "Le serveur ne connaît pas ce job. Qu'affiche le programme ?"
    code: |
      package main

      import (
      	"fmt"
      	"net/http"
      	"net/http/httptest"
      	"time"
      )

      func main() {
      	srv := httptest.NewServer(http.NotFoundHandler())
      	defer srv.Close()
      	client := &http.Client{Timeout: 2 * time.Second}

      	res, err := client.Get(srv.URL + "/jobs/j9")
      	if err != nil {
      		fmt.Println("erreur :", err)
      		return
      	}
      	defer res.Body.Close()
      	fmt.Println(res.StatusCode, res.Status)
      }
    answer: |
      404 404 Not Found
    explanation: "Do (et Get) ne renvoie une erreur que si la requête n'a pas pu être envoyée ou n'a reçu aucune réponse. Un 404 est une réponse valide : c'est à toi de tester res.StatusCode. Status contient le code et son texte."
    concept: go-http-client
  - id: c3
    type: single
    prompt: "Une boucle fait 100 requêtes avec `client.Get` et ne ferme jamais `res.Body`. Qu'est-ce qui a été mesuré avec Go 1.27 ?"
    choices:
      - "Rien de particulier : le ramasse-miettes ferme les corps"
      - "100 connexions ouvertes au lieu d'une seule, et 300 goroutines de plus, qui restent bloquées"
      - "Une panique à la onzième requête"
      - "Les requêtes 2 à 100 échouent"
    answer: 1
    explanation: "Tant que le corps n'est ni lu jusqu'au bout ni fermé, la connexion reste réservée à cette réponse : la requête suivante en ouvre une nouvelle. Chaque connexion garde deux goroutines côté client et une côté serveur. Avec defer res.Body.Close(), les 100 requêtes réutilisent une connexion."
    concept: go-http-body-close
  - id: c4
    type: code-output
    prompt: "Ce programme retire l'heure des lignes pour que la sortie soit stable. Qu'affiche-t-il ?"
    code: |
      package main

      import (
      	"log/slog"
      	"os"
      	"time"
      )

      func main() {
      	opts := &slog.HandlerOptions{
      		ReplaceAttr: func(groups []string, a slog.Attr) slog.Attr {
      			if a.Key == slog.TimeKey {
      				return slog.Attr{} // retire l'heure pour un affichage stable
      			}
      			return a
      		},
      	}
      	log := slog.New(slog.NewTextHandler(os.Stdout, opts))

      	log.Debug("cache miss", "key", "j1")
      	log.Info("job done", "id", "j1", "tries")
      	log.With("request_id", "r1").Warn("slow", "took", 1500*time.Millisecond)
      }
    answer: |
      level=INFO msg="job done" id=j1 !BADKEY=tries
      level=WARN msg=slow request_id=r1 took=1.5s
    explanation: "Le niveau par défaut est Info : la ligne Debug disparaît. La clé tries n'a pas de valeur : slog n'échoue pas, il écrit !BADKEY=tries. With ajoute request_id avant les champs de l'appel, et une durée s'écrit avec time.Duration.String."
    concept: go-slog-attrs
  - id: c5
    type: multiple
    prompt: "Lesquels arrêtent une requête du client après 100 ms si le serveur ne répond pas ?"
    choices:
      - "`&http.Client{Timeout: 100 * time.Millisecond}`"
      - "Une requête créée avec `http.NewRequestWithContext(ctx, …)`, où ctx vient de `context.WithTimeout(ctx, 100*time.Millisecond)`"
      - "`http.Server{ReadTimeout: 100 * time.Millisecond}` dans le programme client"
      - "`http.DefaultClient.Do(req)` avec une requête créée par `http.NewRequest`"
    answer: [0, 1]
    explanation: "Vérifié : les deux premières renvoient une erreur qui vérifie errors.Is(err, context.DeadlineExceeded). http.Server ne concerne que les requêtes reçues. DefaultClient avec une requête sans contexte attend indéfiniment."
    concept: go-http-client-timeout
---

## Pourquoi c'est important

Relay ne vit pas seul. Son planificateur demande l'avancement des jobs à un service distant toutes les minutes. Un matin, ce service accepte les connexions mais ne répond plus : le planificateur se fige, sans une ligne d'erreur. L'enquête montre deux problèmes. Le client n'avait **aucun délai**. Et les journaux, écrits avec `fmt.Printf`, mélangeaient des phrases différentes à chaque fois : impossible de compter les échecs ou de suivre une requête.

Cette leçon couvre les deux outils de la bibliothèque standard qui répondent à ces problèmes : `http.Client` pour appeler un service, et `log/slog` pour écrire des journaux qu'un programme sait lire.

## Un client, réglé une fois

L'intuition d'abord : un client HTTP garde des connexions ouvertes vers les serveurs qu'il appelle, pour ne pas les rouvrir à chaque requête. C'est coûteux à créer, et il est fait pour être partagé. Crée donc **un seul client pour tout le programme**, et donne-lui un délai :

```go
client := &http.Client{
	Timeout: 30 * time.Second,
}
```

Un `*http.Client` peut servir à plusieurs goroutines en même temps.

Le package fournit aussi `http.DefaultClient`, et les raccourcis `http.Get`, `http.Head` et `http.Post`, qui l'utilisent. Le livre est clair : **ne t'en sers pas en production**, car ce client n'a aucun délai.

::checkpoint{id="c1"}

## Envoyer une requête

Une requête se construit en deux temps : on crée la requête, puis le client l'envoie.

```go
req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
if err != nil {
	return err
}
req.Header.Set("Accept", "application/json")

res, err := client.Do(req)
if err != nil {
	return err // pas de réponse du tout : réseau, délai, annulation
}
defer res.Body.Close()

if res.StatusCode != http.StatusOK {
	return fmt.Errorf("unexpected status: %s", res.Status)
}
var s Status
err = json.NewDecoder(res.Body).Decode(&s)
```

- Le **contexte** `ctx` permet d'arrêter la requête de l'extérieur : un utilisateur qui quitte la page, un arrêt du programme. Le chapitre suivant lui est consacré ; retiens pour l'instant qu'une requête doit toujours en recevoir un.
- Le dernier paramètre est le corps de la requête, un `io.Reader` : `nil` pour un GET, `bytes.NewReader(data)` ou `strings.NewReader(…)` pour un POST.
- `res.Body` est un `io.ReadCloser` : un `json.Decoder` le lit directement, sans tout charger en mémoire.

Attention : `Do` ne renvoie une erreur que s'il n'a **reçu aucune réponse**. Un 404 ou un 500 est une réponse comme une autre.

::checkpoint{id="c2"}

## Toujours fermer le corps

`defer res.Body.Close()` n'est pas une politesse. Tant que le corps d'une réponse n'est ni lu jusqu'au bout ni fermé, la connexion qui le transporte reste réservée : le client ne peut pas la rendre au pool. La requête suivante doit en ouvrir une autre.

::checkpoint{id="c3"}

Le visuel montre ce qui arrive aux connexions selon ce que tu fais du corps. Essaie les trois choix avec un petit corps, puis avec un corps de 1 Mo :

::visual{id="go-ch11-connection-pool"}

Place `defer res.Body.Close()` **juste après** avoir vérifié l'erreur de `Do`, avant de regarder le statut. Ainsi les retours anticipés (« statut inattendu ») ferment aussi le corps. Pour lire le corps d'une réponse d'erreur, limite sa taille : `io.ReadAll(io.LimitReader(res.Body, 4096))`. Un serveur en panne peut renvoyer une page HTML de plusieurs mégaoctets.

> **Sous le capot :** vérifié avec Go 1.27. Si tu fermes un corps sans l'avoir lu, `Close` essaie de lire lui-même ce qui reste, **au plus 256 Kio en 50 ms**, pour pouvoir réutiliser la connexion. Ces limites sont des constantes de `net/http/transport.go`, `maxPostCloseReadBytes = 256 << 10` et `maxPostCloseReadTime`. Mesure sur 20 requêtes fermées sans lecture : une seule connexion avec des corps de 100 000 octets, mais 18 connexions avec des corps de 1 Mio. Sans aucun `Close`, 100 requêtes ont laissé 300 goroutines de plus en mémoire.

## Les délais, en détail

`Client.Timeout` couvre **toute** la requête : connexion, redirections, attente des en-têtes et lecture du corps. Le chronomètre continue après le retour de `Do` :

```text
Do: <nil>
ReadAll: "début " context deadline exceeded (Client.Timeout or context cancellation while reading body)
```

Ce résultat vient d'un serveur qui envoie un début de corps puis attend 300 ms, avec un client réglé à 100 ms : `Do` réussit, et c'est la lecture du corps qui échoue.

Le contexte de la requête est un second moyen de l'arrêter, utile pour une limite propre à un appel ou pour une annulation. Les deux sont reconnaissables : l'erreur vérifie `errors.Is(err, context.DeadlineExceeded)`, et l'interface `interface{ Timeout() bool }` renvoie `true`.

::checkpoint{id="c5"}

Le client suit aussi les redirections, jusqu'à 10 : au-delà, `Do` renvoie `stopped after 10 redirects`.

## Des journaux structurés avec log/slog

Compare deux lignes :

```text
2026/12/03 10:14:02 job j1 failed after 3 tries: connection refused
time=2026-12-03T10:14:02Z level=WARN msg="job failed" id=j1 tries=3 error="connection refused"
```

La première est une phrase : pour compter les échecs, il faut une expression régulière, qui cassera le jour où quelqu'un change la phrase. La seconde est **structurée** : le message ne change jamais, et chaque donnée a sa clé. Un outil peut filtrer `msg="job failed"`, grouper par `id`, faire la moyenne de `tries`.

`log/slog`, arrivé avec Go 1.21, donne ce format à toute la communauté Go. Le livre souligne pourquoi c'est important : quand chaque bibliothèque utilisait son propre logger (zap, logrus…), un programme ne pouvait pas décider seul où allaient les journaux ni à quel niveau.

### Commencer simplement

```go
slog.Info("user login", "id", userID, "login_count", loginCount)
```

Après le message viennent des **paires clé/valeur**. Les fonctions `slog.Debug`, `slog.Info`, `slog.Warn` et `slog.Error` utilisent le logger par défaut, qui n'écrit pas les messages Debug.

### Choisir le format et le niveau

```go
log := slog.New(slog.NewJSONHandler(os.Stderr, &slog.HandlerOptions{
	Level: slog.LevelDebug,
}))
log.Debug("debug message", "id", "fred", "last_login", lastLogin)
// {"time":"…","level":"DEBUG","msg":"debug message","id":"fred","last_login":"2023-01-01T11:50:00Z"}
```

Le **handler** décide du format (`NewTextHandler` pour des lignes clé=valeur, `NewJSONHandler` pour du JSON) et filtre par niveau. Le **logger** est ce que ton code appelle. Pour changer de format, tu changes une ligne dans `main`, pas les appels.

### Les attributs typés

Les paires clé/valeur ont un piège : une valeur oubliée ne provoque aucune erreur de compilation. `LogAttrs` et les constructeurs typés l'empêchent :

```go
log.LogAttrs(ctx, slog.LevelInfo, "job done",
	slog.String("id", job.ID),
	slog.Int("tries", tries),
	slog.Duration("took", time.Since(start)),
)
```

Le livre présente aussi `LogAttrs` comme la forme la plus rapide, avec moins d'allocations. Avec Go 1.27 et des chaînes et des entiers, nous avons mesuré 0 allocation pour les deux formes : l'avantage qui reste, et qui suffit, est qu'une clé sans valeur devient impossible.

### Ajouter du contexte à toutes les lignes

`log.With("request_id", id)` renvoie un nouveau logger qui ajoute ce champ à toutes ses lignes. Un middleware peut le créer une fois par requête. `slog.Group("job", "id", "j1", "tries", 2)` regroupe des champs : `job.id=j1 job.tries=2` en texte, un objet `"job":{…}` en JSON.

::checkpoint{id="c4"}

### Changer le niveau sans redémarrer, et le vieux code

- `var level slog.LevelVar` passé en `HandlerOptions{Level: &level}` : un `level.Set(slog.LevelDebug)` active les messages Debug à chaud, par exemple depuis une route d'administration.
- `HandlerOptions.ReplaceAttr` modifie ou retire un attribut avant l'écriture : masquer un mot de passe, renommer `msg`, retirer l'heure dans un test.
- `slog.NewLogLogger(log.Handler(), slog.LevelWarn)` renvoie un `*log.Logger` qui écrit à travers ton handler. Pratique pour le champ `ErrorLog` d'un `http.Server`, qui attend encore un `*log.Logger`.

> **Si tu viens de Java/Groovy :** `slog` réunit SLF4J (l'interface que le code appelle) et Logback (le handler qui formate et filtre), mais dans la bibliothèque standard. `log.With("request_id", id)` remplace le `MDC` de SLF4J, avec une différence : pas de variable cachée par thread, le logger est une valeur que tu passes. Côté client, `http.Client` correspond au `HttpClient` de Java 11 : un seul, partagé, avec un délai. Mais là où `HttpClient.send` lit le corps pour toi, en Go c'est à toi de lire puis de fermer `res.Body`, comme un `InputStream` dans un try-with-resources.

> **Dans Laravel Go :** le client HTTP du framework repose sur `net/http` et donne un délai à chaque requête : « By default, a request waits up to 30 seconds for its whole response, and up to 10 seconds to connect » ([HTTP Client](https://laravel.com/go/docs/http-client)). Comme `Do`, il ne traite pas un statut d'échec comme une erreur : « You get the response back whatever its status, so a 404 or a 500 isn't an error ». Pour les journaux, il s'appuie sur `slog` : « You write log messages with log/slog, Go's structured logger » ([Logging](https://laravel.com/go/docs/logging)). Documentation 0.x consultée le 3 décembre 2026.

## Pièges fréquents

- **`http.Get` ou `http.DefaultClient` en production** : aucun délai.
- **Créer un `http.Client` par requête** : aucune connexion n'est réutilisée.
- **Oublier `res.Body.Close()`**, ou le placer après un `return` anticipé.
- **Traiter `err == nil` comme un succès** sans tester `res.StatusCode`.
- **Lire tout le corps d'une réponse d'erreur** sans limite de taille.
- **Formater les données dans le message** (`"job " + id + " failed"`) au lieu de les passer en attributs.
- **Une clé sans valeur** dans `slog.Info` : `!BADKEY` dans le journal, sans erreur à la compilation.

## À retenir

- Un `*http.Client` partagé, avec `Timeout` ; jamais `DefaultClient`.
- `http.NewRequestWithContext`, puis `client.Do`, puis `defer res.Body.Close()` tout de suite.
- `err == nil` veut dire « une réponse est arrivée », pas « la réponse est un succès ».
- `slog` : un message fixe, des attributs ; le handler choisit format et niveau.
- `LogAttrs` et `slog.String`, `slog.Int`… évitent les paires mal formées ; `With` ajoute un contexte à toutes les lignes.

## Pour aller plus loin

- [La documentation de net/http, type Client](https://pkg.go.dev/net/http#Client)
- [La documentation de log/slog](https://pkg.go.dev/log/slog)
- [Le blog Go : Structured Logging with slog](https://go.dev/blog/slog)

> **Source :** *Learning Go*, 2e éd., chapitre 13, pages 360-361 (le client) et 368 à 371 (log/slog).
