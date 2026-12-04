---
id: gob-ch00-l03
title: "Délais et limites : protéger le serveur des clients lents et gourmands"
source: { book: go-docs, chapter: 1, pages: "#Server", url: "https://pkg.go.dev/net/http#Server" }
duration_min: 45
concepts:
  - id: gob-ch00-server-timeouts
    label: "http.Server a quatre délais, tous à zéro (illimités) par défaut : ReadHeaderTimeout (en-têtes), ReadTimeout (requête entière), WriteTimeout (jusqu'à la fin de la réponse), IdleTimeout (attente entre deux requêtes d'une connexion keep-alive)"
  - id: gob-ch00-timeouts-dont-stop
    label: "Les délais du serveur coupent la connexion, pas le handler : il continue de tourner, et son contexte n'est pas annulé par WriteTimeout. Pour borner le travail, il faut un contexte avec échéance (TimeoutHandler ou context.WithTimeout) que le code écoute"
  - id: gob-ch00-request-context
    label: "r.Context() est annulé quand le client ferme la connexion ou quand ServeHTTP retourne : le passer aux requêtes SQL et aux appels HTTP arrête le travail que plus personne n'attend"
  - id: gob-ch00-body-limits
    label: "MaxBytesReader limite le corps (erreur *http.MaxBytesError, à traduire en 413) ; MaxHeaderBytes limite les en-têtes (431, avec une marge de 4096 octets) ; le décodeur JSON doit refuser les champs inconnus et les valeurs multiples"
glossary:
  - term: "slowloris"
    definition: "Attaque qui ouvre beaucoup de connexions et envoie les en-têtes très lentement, pour occuper toutes les ressources du serveur sans débit notable."
  - term: "échéance (deadline)"
    definition: "Instant au-delà duquel une opération réseau échoue. Les délais de http.Server posent des échéances sur la connexion TCP."
  - term: "413 Content Too Large"
    definition: "Statut renvoyé quand le corps de la requête dépasse la taille acceptée. Son nom était « Payload Too Large » ; Go l'appelle StatusRequestEntityTooLarge."
visuals: []
labs: [gob-ch00-l03-lab-safe-input]
xp: 60
checkpoints:
  - id: c1
    type: single
    prompt: "Comptoir démarre avec `http.ListenAndServe(\":8080\", mux)`. Un client ouvre une connexion, envoie `GET / HTTP/1.1` puis un octet d'en-tête toutes les 10 secondes. Combien de temps le serveur garde-t-il cette connexion ?"
    choices:
      - "30 secondes, le délai par défaut"
      - "Indéfiniment : ListenAndServe crée un serveur sans aucun délai"
      - "Jusqu'à 1 Mio d'en-têtes reçus, puis 431"
      - "5 secondes, le délai de lecture des en-têtes par défaut"
    answer: 1
    explanation: "Tous les délais de http.Server valent zéro par défaut, et zéro veut dire illimité. Dans notre essai, sans ReadHeaderTimeout, la connexion restait ouverte ; avec ReadHeaderTimeout à 300 ms, le serveur la fermait au bout de 300 ms, sans réponse. La limite de 1 Mio ne joue qu'à la taille, pas au débit."
    concept: gob-ch00-server-timeouts
  - id: c2
    type: code-output
    prompt: "Le serveur a un WriteTimeout de 200 ms ; le handler met 500 ms. Qu'affiche le programme ?"
    code: |
      package main

      import (
      	"fmt"
      	"io"
      	"net/http"
      	"net/http/httptest"
      	"time"
      )

      func main() {
      	report := make(chan string, 1)
      	srv := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
      		time.Sleep(500 * time.Millisecond) // une requête SQL lente
      		_, err := io.WriteString(w, "rapport")
      		report <- fmt.Sprintf("handler terminé, Write: %v, contexte: %v", err, r.Context().Err())
      	}))
      	srv.Config.WriteTimeout = 200 * time.Millisecond
      	srv.Start()
      	defer srv.Close()

      	_, err := http.Get(srv.URL)
      	fmt.Println("le client a une erreur :", err != nil)
      	fmt.Println(<-report)
      }
    answer: "le client a une erreur : true\nhandler terminé, Write: <nil>, contexte: <nil>"
    explanation: "WriteTimeout pose une échéance sur la connexion, rien de plus. Le handler n'est ni interrompu ni prévenu : son contexte n'est pas annulé, et Write réussit, parce qu'il écrit dans un tampon. C'est l'envoi final qui échoue, et le client reçoit une erreur (EOF), après que le handler a fini tout son travail. Vérifié avec Go 1.27."
    concept: gob-ch00-timeouts-dont-stop
  - id: c3
    type: single
    prompt: "`http.TimeoutHandler(h, 2*time.Second, \"trop lent\")` enveloppe un handler qui dépasse. Que se passe-t-il à 2 secondes ?"
    choices:
      - "La goroutine du handler est tuée"
      - "Le client reçoit 503 « trop lent » ; le contexte de la requête est annulé (DeadlineExceeded) ; le handler continue jusqu'à ce qu'il écoute ce contexte, et ses Write renvoient ErrHandlerTimeout"
      - "Le client reçoit 504 Gateway Timeout"
      - "Rien : TimeoutHandler ne fait que journaliser"
    answer: 1
    explanation: "Go ne peut pas tuer une goroutine. TimeoutHandler répond 503 avec le message, annule le contexte qu'il a donné au handler, et rend ses écritures inutiles. Le travail ne s'arrête que si le code passe r.Context() à ce qu'il appelle. Vérifié avec Go 1.27."
    concept: gob-ch00-timeouts-dont-stop
  - id: c4
    type: code-output
    prompt: "Qu'affiche ce programme ?"
    code: |
      package main

      import (
      	"fmt"
      	"io"
      	"net/http"
      	"net/http/httptest"
      	"strings"
      )

      func main() {
      	rec := httptest.NewRecorder()
      	req := httptest.NewRequest("POST", "/", strings.NewReader("hello, world"))
      	body := http.MaxBytesReader(rec, req.Body, 5)
      	b, err := io.ReadAll(body)
      	fmt.Printf("%q\n", b)
      	fmt.Println(err)
      }
    answer: "\"hello\"\nhttp: request body too large"
    explanation: "MaxBytesReader laisse passer les 5 premiers octets, puis renvoie une erreur *http.MaxBytesError au lieu de tronquer en silence comme io.LimitReader. Ton code doit la reconnaître avec errors.As et répondre 413. Vérifié avec Go 1.27."
    concept: gob-ch00-body-limits
  - id: c5
    type: multiple
    prompt: "Un handler d'export lance une requête SQL de 20 secondes avec `db.QueryContext(r.Context(), ...)`. Le client ferme son onglet après 2 secondes. Lesquelles de ces affirmations sont vraies ?"
    choices:
      - "r.Context() est annulé peu après la fermeture de la connexion, avec context.Canceled"
      - "Le pilote de base de données reçoit l'annulation et peut abandonner la requête"
      - "Avec db.Query(...) sans contexte, la requête continuerait ses 20 secondes pour rien"
      - "Le serveur tue la goroutine du handler"
    answer: [0, 1, 2]
    explanation: "Le contexte d'une requête entrante est annulé quand la connexion du client se ferme (notre essai : context canceled, dès l'abandon du client). Encore faut-il le transmettre : un appel sans contexte ne voit rien. Aucune goroutine n'est tuée ; c'est le code qui doit écouter."
    concept: gob-ch00-request-context
---

## Le serveur qui tombe sans qu'on l'attaque

Comptoir tourne depuis une semaine. Un matin, le serveur ne répond plus. Pas de pic de trafic, pas de panique dans les journaux, le processeur est au repos. Mais le processus a 50 000 goroutines et a atteint sa limite de descripteurs de fichiers.

La cause : des clients mobiles sur un réseau instable ouvrent des connexions et ne finissent jamais d'envoyer leurs requêtes. Chaque connexion garde sa goroutine, ses tampons et son descripteur de fichier. Le code de démarrage était :

```go
http.ListenAndServe(":8080", mux)
```

Le serveur créé par `ListenAndServe` n'a **aucun délai**. Le même trou permet une attaque à très faible débit, le **slowloris** : envoyer des en-têtes un octet à la fois sur des milliers de connexions. Le linter de sécurité `gosec` signale d'ailleurs `ListenAndServe` sans délais (règle G114).

Un second problème guette : un client qui envoie un JSON de 2 Gio à `POST /orders`. Sans limite, `json.Decoder` le lit et le serveur manque de mémoire.

Cette leçon règle les deux problèmes : les délais du serveur, puis les limites de taille.

## Les quatre délais de http.Server

Chaque délai couvre une phase de la vie d'une connexion :

```text
connexion   ligne + en-têtes      corps de la requête    handler + envoi de la réponse   attente de la requête suivante
acceptée ──────────────────────┬─────────────────────┬──────────────────────────────┬──────────────────────────────▶
           ReadHeaderTimeout   │                     │                              │
           ◀──────────────────▶│                     │                              │
           ReadTimeout (toute la requête)            │                              │
           ◀────────────────────────────────────────▶│                              │
                               WriteTimeout (repart à la lecture des en-têtes)      │
                               ◀───────────────────────────────────────────────────▶│
                                                                                     IdleTimeout
                                                                                     ◀────────────▶
```

| Champ | Ce qu'il borne | Si zéro |
|---|---|---|
| `ReadHeaderTimeout` | la lecture de la ligne de requête et des en-têtes | prend `ReadTimeout` |
| `ReadTimeout` | la lecture de toute la requête, corps compris | illimité |
| `WriteTimeout` | de la fin des en-têtes de la requête à la fin de la réponse | illimité |
| `IdleTimeout` | l'attente de la requête suivante sur une connexion keep-alive | prend `ReadTimeout` |

`ReadHeaderTimeout` est le plus important : il ferme les connexions slowloris. Dans notre essai, avec 300 ms, le serveur coupait une connexion aux en-têtes inachevés au bout de 300 ms, sans envoyer de réponse. `ReadTimeout` gêne les envois lents légitimes (une photo depuis un mobile) : la documentation conseille de lui préférer `ReadHeaderTimeout`, et de laisser chaque handler décider pour le corps. `IdleTimeout` libère les connexions keep-alive inactives.

Une configuration de départ raisonnable :

```go
srv := &http.Server{
	Addr:              ":8080",
	Handler:           mux,
	ReadHeaderTimeout: 5 * time.Second,
	ReadTimeout:       30 * time.Second,
	WriteTimeout:      60 * time.Second,
	IdleTimeout:       2 * time.Minute,
	MaxHeaderBytes:    32 << 10,
}
```

::checkpoint{id="c1"}

## Les délais coupent la connexion, pas le travail

L'erreur classique : croire que `WriteTimeout` arrête un handler trop long. C'est une **échéance sur la connexion TCP** : passé ce délai, les écritures sur le réseau échouent. Le handler n'en sait rien.

::checkpoint{id="c2"}

Le résultat est le pire des deux mondes : le travail est fait jusqu'au bout, et le client reçoit une erreur. Pour borner le **travail**, il faut un contexte avec échéance, et du code qui l'écoute. Deux façons de le poser :

```go
// 1. Pour un groupe de routes : 503 automatique à l'échéance
mux.Handle("/reports/", http.TimeoutHandler(reports, 10*time.Second, "rapport trop long"))

// 2. Dans le handler, pour une étape précise
ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
defer cancel()
rows, err := db.QueryContext(ctx, query)
```

`TimeoutHandler` lance le handler avec un contexte qui expire, le fait écrire dans un tampon, et répond **503** avec ton message si l'échéance passe avant la fin. Il ne peut pas arrêter la goroutine : dans notre essai, le handler continuait jusqu'à lire `ctx.Done()`, voyait `context deadline exceeded`, et ses `Write` renvoyaient `http: Handler timeout`. Autre limite : `TimeoutHandler` ne gère pas `Flush`, donc pas de réponse en continu derrière lui.

::checkpoint{id="c3"}

## Quand le client s'en va

Le contexte d'une requête entrante est annulé dans trois cas, d'après la documentation de `Request.Context` : la connexion du client se ferme, la requête est annulée (en HTTP/2), ou `ServeHTTP` retourne. Dans notre essai, un client qui abandonnait après 400 ms provoquait `context canceled` dans le handler, dès son départ.

C'est la raison de la règle d'or des handlers Go : **passe `r.Context()` à tout ce qui peut attendre** (base de données, appel HTTP sortant, file de messages). Une requête SQL lancée sans contexte continue pour un client parti.

::checkpoint{id="c5"}

## Étendre un délai pour une seule route

Un export CSV de 500 Mo ne tient pas dans un `WriteTimeout` de 60 secondes. Plutôt que de relever le délai pour tout le serveur, une route peut repousser sa propre échéance avec `http.ResponseController` (Go 1.20) :

```go
rc := http.NewResponseController(w)
rc.SetWriteDeadline(time.Now().Add(10 * time.Minute))
```

Dans notre essai, avec un `WriteTimeout` de 300 ms et un handler de 600 ms, la route qui repoussait son échéance répondait `200`, l'autre faisait échouer le client (`EOF`). `SetReadDeadline` fait de même pour un gros envoi. C'est pour cela que ton enveloppe de `ResponseWriter` doit avoir `Unwrap` (leçon 1) : sans elle, `SetWriteDeadline` renvoie une erreur.

## Les limites de taille

**Le corps.** `http.MaxBytesReader(w, r.Body, n)` remplace `r.Body` par un lecteur qui s'arrête à `n` octets. Contrairement à `io.LimitReader`, qui tronque en silence, il renvoie une erreur `*http.MaxBytesError` (« http: request body too large ») et demande au serveur de fermer la connexion après la réponse. À toi de la traduire en **413** :

```go
r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
var o Order
if err := json.NewDecoder(r.Body).Decode(&o); err != nil {
	var tooBig *http.MaxBytesError
	if errors.As(err, &tooBig) {
		http.Error(w, "body too large", http.StatusRequestEntityTooLarge)
		return
	}
	http.Error(w, "malformed JSON", http.StatusBadRequest)
	return
}
```

::checkpoint{id="c4"}

**Les en-têtes.** `MaxHeaderBytes` borne la ligne de requête et les en-têtes ; au-delà, le serveur répond **431 Request Header Fields Too Large** sans appeler ton handler. Le défaut, `DefaultMaxHeaderBytes`, est de 1 Mio : beaucoup pour une API. Une surprise relevée dans notre essai : avec `MaxHeaderBytes: 1024`, un en-tête de 3 000 octets passait encore, et un de 6 000 recevait 431. Le code de `net/http` ajoute une marge de 4096 octets à la limite pour son tampon de lecture.

**Le JSON lui-même.** Le décodeur de `encoding/json` est permissif. Pour une API, trois réglages s'ajoutent à la limite de taille :

- `dec.DisallowUnknownFields()` : un champ inconnu (`"price"` dans une commande) est une erreur au lieu d'être ignoré ;
- vérifier qu'il n'y a **qu'une** valeur : un second `Decode` doit renvoyer `io.EOF` ;
- ne jamais renvoyer le message brut de `encoding/json` (« cannot unmarshal string into Go struct field order.qty of type int ») : il montre tes types internes. Traduis-le.

Le lab de cette leçon construit ce décodeur strict.

> **Si tu viens de Java/Groovy :** Tomcat règle ces limites dans le connecteur : `connectionTimeout` (60 s par défaut dans Tomcat, proche de `ReadHeaderTimeout`), `keepAliveTimeout`, `maxHttpRequestHeaderSize` (8 Kio par défaut), et Spring Boot les expose sous `server.tomcat.*`. La différence de taille est l'absence de défauts sûrs en Go : un `http.Server` vide n'a aucun délai, là où Tomcat en a. Et comme une servlet bloquée sur JDBC, un handler Go ne s'arrête pas quand le client part ; Go te donne au moins un contexte annulé à transmettre.

> **Dans Laravel Go :** le framework pose ces protections par défaut, route par route. Pour le travail : « each route has 30 seconds to answer. If a route takes longer, the visitor gets a 503 Service Unavailable », et la page précise la même limite que `TimeoutHandler` : « At the deadline, Laravel answers the visitor and cancels the request's context, but it can't stop your handler. Pass r to every query and HTTP call, so their work stops too. » Pour la taille : « Laravel limits every request body, and responds with a 413 Content Too Large when a request goes over a limit », avec 2 Mio par défaut pour un corps JSON ou de formulaire, et `.Limits(web.Limits{...})` pour l'élargir sur une route. Le passage de `r` aux requêtes est d'ailleurs naturel : `*web.Request` embarque `*http.Request` et sert de contexte. Source : [Routing](https://laravel.com/go/docs/routing), sections Request limits et Timeouts. Documentation 0.x consultée le 3 décembre 2026.

## Pièges fréquents

- **`http.ListenAndServe` en production** : aucun délai.
- **Compter sur `WriteTimeout` pour arrêter un handler** : il coupe seulement la connexion.
- **Oublier `r.Context()`** dans les appels à la base ou aux API.
- **`io.LimitReader` au lieu de `MaxBytesReader`** : le corps est tronqué en silence, et le JSON tronqué donne une erreur trompeuse.
- **Un `TimeoutHandler` devant une route qui diffuse en continu** : il ne gère pas `Flush`.
- **Renvoyer les erreurs brutes du décodeur JSON** au client.

## À retenir

- Quatre délais, tous illimités par défaut ; `ReadHeaderTimeout` d'abord.
- Les délais coupent la connexion ; seul un contexte écouté arrête le travail.
- `r.Context()` est annulé quand le client part : transmets-le partout.
- `MaxBytesReader` et 413 pour le corps, `MaxHeaderBytes` et 431 pour les en-têtes, un décodeur JSON strict.

## Pour aller plus loin

- [La documentation de http.Server](https://pkg.go.dev/net/http#Server)
- [http.TimeoutHandler](https://pkg.go.dev/net/http#TimeoutHandler)
- [http.MaxBytesReader](https://pkg.go.dev/net/http#MaxBytesReader)
- [http.ResponseController](https://pkg.go.dev/net/http#ResponseController)

> **Source :** documentation de Go 1.27, paquet `net/http` (`Server`, `TimeoutHandler`, `MaxBytesReader`, `Request.Context`) ; documentation 0.x de Laravel Go, page Routing.
