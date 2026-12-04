---
id: gob-ch00-l01
title: "Handlers et trajet d'une requête : ce que net/http fait pour toi"
source: { book: go-docs, chapter: 1, pages: "#Handler", url: "https://pkg.go.dev/net/http#Handler" }
duration_min: 45
concepts:
  - id: gob-ch00-handler
    label: "Un http.Handler est n'importe quelle valeur qui a la méthode ServeHTTP(ResponseWriter, *Request) ; http.HandlerFunc transforme une fonction en Handler"
  - id: gob-ch00-conn-goroutine
    label: "Le serveur lance une goroutine par connexion ; une connexion keep-alive sert plusieurs requêtes l'une après l'autre ; des requêtes sur des connexions différentes appellent tes handlers en parallèle"
  - id: gob-ch00-response-order
    label: "Une réponse s'écrit dans un ordre fixe : en-têtes dans w.Header(), puis WriteHeader(statut), puis Write(corps) ; le premier WriteHeader ou Write fige le statut et les en-têtes, la suite est ignorée sans erreur"
  - id: gob-ch00-implicit-200
    label: "Un Write sans WriteHeader envoie 200 ; sans Content-Type, le serveur le devine sur les 512 premiers octets (le JSON devient text/plain) ; un handler vide répond 200 avec un corps vide"
  - id: gob-ch00-handler-panic
    label: "Une panique dans un handler est rattrapée par le serveur : trace dans le journal, connexion coupée, le client reçoit une erreur réseau et non un 500 ; le serveur continue"
  - id: gob-ch00-test-real-response
    label: "Avec httptest.ResponseRecorder, lis rec.Result() : c'est la réponse figée que le client aurait reçue ; rec.Header() est la table vivante, qui montre aussi les en-têtes ajoutés trop tard"
  - id: gob-ch00-wrap-writer
    label: "Envelopper un ResponseWriter pour mesurer ou modifier la réponse : retenir le premier statut, compter les octets, et exposer Unwrap() pour que http.ResponseController atteigne Flush et les délais"
glossary:
  - term: "handler"
    definition: "Le code qui traite une requête HTTP. En Go, toute valeur qui implémente l'interface http.Handler, c'est-à-dire la méthode ServeHTTP."
  - term: "keep-alive"
    definition: "Réutilisation d'une même connexion TCP pour plusieurs requêtes successives, au lieu d'en ouvrir une par requête. C'est le comportement par défaut de HTTP/1.1."
  - term: "reniflage du type (content sniffing)"
    definition: "Deviner le type d'un contenu en regardant ses premiers octets. net/http le fait avec DetectContentType quand le handler n'a pas posé Content-Type."
  - term: "ResponseRecorder"
    definition: "Le faux ResponseWriter de net/http/httptest : il enregistre ce que le handler écrit, pour le tester sans ouvrir de connexion."
visuals: [gob-ch00-response-writer]
labs: [gob-ch00-l01-lab-measure-writer, gob-ch00-l01-lab-lost-headers]
xp: 70
checkpoints:
  - id: c1
    type: code-output
    prompt: "Trois handlers, trois requêtes. Qu'affiche le programme ?"
    code: |
      package main

      import (
      	"fmt"
      	"io"
      	"net/http"
      	"net/http/httptest"
      )

      func main() {
      	mux := http.NewServeMux()
      	mux.HandleFunc("/json", func(w http.ResponseWriter, r *http.Request) {
      		w.WriteHeader(201)
      		io.WriteString(w, `{"id":1}`)
      	})
      	mux.HandleFunc("/empty", func(w http.ResponseWriter, r *http.Request) {})
      	mux.HandleFunc("/nocontent", func(w http.ResponseWriter, r *http.Request) {
      		w.WriteHeader(204)
      		_, err := io.WriteString(w, "x")
      		fmt.Println(err)
      	})
      	srv := httptest.NewServer(mux)
      	defer srv.Close()

      	for _, p := range []string{"/json", "/empty", "/nocontent"} {
      		resp, _ := http.Get(srv.URL + p)
      		body, _ := io.ReadAll(resp.Body)
      		resp.Body.Close()
      		fmt.Printf("%s %d %q %q\n", p, resp.StatusCode, resp.Header.Get("Content-Type"), body)
      	}
      }
    answer: "/json 201 \"text/plain; charset=utf-8\" \"{\\\"id\\\":1}\"\n/empty 200 \"\" \"\"\nhttp: request method or response status code does not allow body\n/nocontent 204 \"\" \"\""
    explanation: "/json : le statut 201 part, mais personne n'a posé Content-Type : le serveur le devine sur le corps, et DetectContentType ne connaît pas JSON, d'où text/plain. /empty : un handler qui n'écrit rien répond 200 avec un corps vide. /nocontent : un 204 n'a pas de corps ; Write renvoie http.ErrBodyNotAllowed, et le message est affiché par le handler, avant que le client lise la réponse. Vérifié avec Go 1.27."
    concept: gob-ch00-implicit-200
  - id: c2
    type: code-output
    prompt: "Le handler écrit le corps, puis pose un en-tête, puis choisit un statut. Le journal du serveur est la sortie standard d'erreur, sans date (log.SetFlags(0)). Qu'affiche le programme ?"
    code: |
      package main

      import (
      	"fmt"
      	"log"
      	"net/http"
      	"net/http/httptest"
      )

      func main() {
      	log.SetFlags(0)
      	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
      		w.Write([]byte("<h1>Comptoir</h1>"))
      		w.Header().Set("X-Late", "1")
      		w.WriteHeader(http.StatusTeapot)
      	}))
      	defer srv.Close()

      	resp, err := http.Get(srv.URL)
      	if err != nil {
      		panic(err)
      	}
      	resp.Body.Close()
      	fmt.Println(resp.StatusCode)
      	fmt.Println(resp.Header.Get("Content-Type"))
      	fmt.Printf("%q\n", resp.Header.Get("X-Late"))
      }
    answer: "http: superfluous response.WriteHeader call from main.main.func1 (main.go:15)\n200\ntext/html; charset=utf-8\n\"\""
    explanation: "Le premier Write fige tout : statut 200 implicite, et Content-Type deviné sur le corps (du HTML). X-Late est ajouté à une table qui ne partira plus. Le WriteHeader(418) arrive trop tard : le serveur l'ignore et l'écrit dans son journal, avec le fichier et la ligne de l'appel fautif. Aucune erreur n'est renvoyée au handler. Vérifié avec Go 1.27."
    concept: gob-ch00-response-order
  - id: c3
    type: single
    prompt: "Un handler fait `w.WriteHeader(201)` puis `w.Header().Set(\"Location\", \"/orders/7\")`. Son test fait `rec := httptest.NewRecorder()`, appelle le handler, puis vérifie l'en-tête. Quelle vérification échoue, comme le vrai client ?"
    choices:
      - "rec.Header().Get(\"Location\") == \"/orders/7\""
      - "rec.Result().Header.Get(\"Location\") == \"/orders/7\""
      - "Les deux échouent"
      - "Aucune : le recorder envoie tout"
    answer: 1
    explanation: "rec.Header() est la table que le handler modifie : elle contient Location, même posé trop tard, et ce test passe à tort. rec.Result() renvoie la réponse figée au moment du WriteHeader, comme le client la verrait : Location en est absent. Teste toujours rec.Result()."
    concept: gob-ch00-test-real-response
  - id: c4
    type: single
    prompt: "Un handler panique (accès à une map nil) pendant une requête GET. Que se passe-t-il ?"
    choices:
      - "Le programme entier s'arrête, comme pour toute panique non rattrapée"
      - "Le client reçoit un 500 Internal Server Error"
      - "Le serveur rattrape la panique, écrit la trace dans son journal et coupe la connexion : le client reçoit une erreur réseau ; les autres requêtes continuent"
      - "La requête reste bloquée jusqu'au délai du client"
    answer: 2
    explanation: "La documentation de Handler le dit : le serveur suppose que l'effet de la panique est limité à la requête, il la rattrape, journalise la trace et ferme la connexion (ou envoie RST_STREAM en HTTP/2). Aucun 500 n'est écrit : le client Go voit EOF. Si tu veux un 500 propre, c'est le rôle d'un middleware de récupération (module suivant). Attention aussi : pour un GET sur une connexion réutilisée, le client Go peut réessayer, et le handler s'exécuter plusieurs fois."
    concept: gob-ch00-handler-panic
  - id: c5
    type: multiple
    prompt: "Comptoir garde un compteur de commandes dans une variable `var count int` que son handler incrémente. Lesquelles de ces affirmations sont vraies ?"
    choices:
      - "Deux clients sur deux connexions différentes peuvent exécuter le handler en même temps"
      - "Les requêtes successives d'une même connexion keep-alive sont traitées l'une après l'autre"
      - "net/http protège les variables globales avec un verrou"
      - "go test -race peut détecter le problème si un test envoie des requêtes en parallèle"
    answer: [0, 1, 3]
    explanation: "Le serveur lance une goroutine par connexion : deux connexions, deux handlers en parallèle, et count++ est une course de données. Sur une même connexion HTTP/1.1, les requêtes se suivent. net/http ne protège rien : utilise sync.Mutex ou atomic, et vérifie avec -race."
    concept: gob-ch00-conn-goroutine
  - id: c6
    type: single
    prompt: "Pour mesurer le statut, tu enveloppes w dans une structure qui embarque http.ResponseWriter. Un handler enveloppé appelle `http.NewResponseController(w).Flush()` et reçoit une erreur. Pourquoi ?"
    choices:
      - "Flush n'existe plus depuis Go 1.20"
      - "Ton enveloppe n'a pas de méthode Flush ni Unwrap : le contrôleur ne peut pas atteindre le ResponseWriter d'origine"
      - "Il faut appeler WriteHeader avant Flush"
      - "Flush ne marche qu'en HTTP/2"
    answer: 1
    explanation: "Embarquer l'interface ResponseWriter ne donne que ses trois méthodes : Flush, Hijack ou SetWriteDeadline du vrai writer sont cachées. ResponseController cherche la méthode, sinon remonte la chaîne par Unwrap() http.ResponseWriter. Ajoute Unwrap à toute enveloppe."
    concept: gob-ch00-wrap-writer
---

## Le test passe, le client ne reçoit rien

Tu écris le premier point d'entrée de Comptoir, une API de commandes : `POST /orders` crée une commande et répond `201 Created` avec l'adresse de la nouvelle ressource dans l'en-tête `Location`. Ton test passe. Le lendemain, la développeuse du front t'écrit : « Je ne reçois pas `Location`, et le JSON arrive en `text/plain`. »

Le code ressemble à ceci :

```go
w.WriteHeader(http.StatusCreated)
w.Header().Set("Content-Type", "application/json")
w.Header().Set("Location", "/orders/7")
json.NewEncoder(w).Encode(order)
```

Aucune erreur, aucune panique, rien dans le journal. Le bug vient d'une règle de `net/http` que ni le compilateur ni le serveur ne signalent : **l'ordre d'écriture d'une réponse**. Cette leçon la rend visible, puis suit une requête de l'arrivée de la connexion jusqu'au retour de ton handler. Tout framework web Go, Laravel Go compris, est construit sur ce trajet.

## Un serveur en dix lignes

```go
package main

import (
	"fmt"
	"net/http"
)

func main() {
	http.HandleFunc("/hello", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "Bonjour %s\n", r.URL.Query().Get("name"))
	})
	http.ListenAndServe(":8080", nil)
}
```

Trois pièces suffisent :

- **`http.Handler`**, une interface à une méthode : `ServeHTTP(ResponseWriter, *Request)`. Toute valeur qui l'a peut répondre à une requête : une fonction, une structure avec des dépendances, un routeur entier.
- **`http.HandlerFunc`**, un type fonction qui a cette méthode. `http.HandlerFunc(f)` transforme une fonction ordinaire en `Handler` ; `HandleFunc` fait la conversion pour toi.
- **`http.Server`**, qui écoute, accepte les connexions, lit les requêtes et appelle le handler. `ListenAndServe(":8080", nil)` en crée un avec le routeur global `http.DefaultServeMux`. En production, tu créeras toujours ton propre `http.Server` (leçon 3) et ton propre `ServeMux` (leçon 2).

Un routeur est lui-même un `Handler` : il choisit un autre `Handler` et lui passe la requête. Un middleware aussi : il reçoit un `Handler` et en renvoie un autre. Tout l'écosystème web de Go s'emboîte grâce à cette seule interface.

## Le trajet d'une requête

Voici ce que fait le serveur, simplifié, d'après le code de `net/http` :

```text
Serve(listener)
 └─ boucle : conn := Accept()
     └─ go c.serve(ctx)            ← une goroutine par connexion
         └─ boucle (keep-alive) :
             req := readRequest()   lit la ligne de requête et les en-têtes
             handler.ServeHTTP(w, req)
             w.finishRequest()      envoie ce qui reste en tampon, complète le corps
             si la connexion ne peut pas resservir : fermer
```

Deux conséquences pratiques :

1. **Tes handlers tournent en parallèle.** Deux clients, deux connexions, deux goroutines : le même handler s'exécute en même temps dans les deux. Une variable partagée sans verrou est une course de données.
2. **Sur une connexion, les requêtes se suivent.** HTTP/1.1 réutilise la connexion (keep-alive) : dans notre essai, quatre `GET` successifs du même client Go ont utilisé une seule connexion. La requête suivante n'est lue qu'après le retour de ton handler. En HTTP/2, une connexion porte plusieurs requêtes simultanées, chacune dans sa goroutine.

Quand ton handler **retourne**, la requête est terminée. La documentation de `Handler` est formelle : « Returning signals that the request is finished; it is not valid to use the ResponseWriter or read from the Request.Body after or concurrently with the completion of the ServeHTTP call. » Une goroutine lancée par le handler ne doit donc plus toucher `w` ni `r.Body`.

::checkpoint{id="c5"}

## L'ordre d'une réponse

Une réponse HTTP part dans cet ordre sur le réseau : la ligne de statut, les en-têtes, une ligne vide, le corps. `ResponseWriter` suit le même ordre, avec trois méthodes :

| Appel | Effet |
|---|---|
| `w.Header()` | renvoie la table des en-têtes **à envoyer** ; tu la modifies tant que rien n'est parti |
| `w.WriteHeader(code)` | choisit le statut et **fige** les en-têtes |
| `w.Write(b)` | écrit le corps ; s'il n'y a pas eu de `WriteHeader`, appelle d'abord `WriteHeader(200)` |

La documentation de `ResponseWriter` le dit en une phrase : « Changing the header map after a call to WriteHeader (or Write) has no effect ». Ensuite, la table reste modifiable en mémoire, mais elle ne sera plus jamais lue. Un second `WriteHeader` est ignoré, avec une ligne dans le journal : `http: superfluous response.WriteHeader call`.

Le serveur complète aussi ce que tu n'as pas fourni :

- **Statut :** 200 si tu écris sans l'avoir choisi, ou si le handler n'écrit rien du tout.
- **`Content-Type` :** s'il manque, le serveur le devine sur les 512 premiers octets avec `DetectContentType`. Il reconnaît le HTML, les images, le PDF… mais pas le JSON, qui devient `text/plain; charset=utf-8`.
- **`Content-Length` :** ajouté si le corps entier tient dans le tampon (quelques kilo-octets) et que tu n'as pas appelé `Flush`. Sinon, la réponse est envoyée par morceaux (`Transfer-Encoding: chunked`).

Les statuts 204 et 304 n'ont pas de corps : `Write` renvoie alors l'erreur `http.ErrBodyNotAllowed`.

::visual{id="gob-ch00-response-writer"}

Avec ces règles, le bug de Comptoir s'explique : `WriteHeader(201)` a figé des en-têtes encore vides, et les deux `Set` suivants modifient une table que plus personne ne lit. Au premier `Encode`, le serveur devine le type sur `{"id":7}` : `text/plain`.

La correction tient dans l'ordre :

```go
w.Header().Set("Content-Type", "application/json")
w.Header().Set("Location", "/orders/7")
w.WriteHeader(http.StatusCreated)
json.NewEncoder(w).Encode(order)
```

::checkpoint{id="c1"}

::checkpoint{id="c2"}

## Encoder avant d'envoyer

Une dernière subtilité : si `Encode` échoue au milieu (une valeur `math.Inf` ou un canal dans la structure), le statut 201 est déjà parti. Impossible de répondre 500. Les frameworks résolvent ce problème en préparant toute la réponse en mémoire avant d'écrire quoi que ce soit :

```go
body, err := json.Marshal(order)
if err != nil {
	http.Error(w, "internal error", http.StatusInternalServerError)
	return
}
w.Header().Set("Content-Type", "application/json")
w.WriteHeader(http.StatusCreated)
w.Write(body)
```

`http.Error` pose `Content-Type: text/plain; charset=utf-8` et `X-Content-Type-Options: nosniff`, écrit le statut puis le message suivi d'un saut de ligne. Il ne fait **pas** `return` pour toi : un `http.Error` sans `return` laisse le handler continuer, et la suite écrit un second statut et un second corps derrière le premier.

## Tester ce que le client reçoit

`httptest.ResponseRecorder` est un faux `ResponseWriter` qui enregistre la réponse :

```go
rec := httptest.NewRecorder()
handler.ServeHTTP(rec, httptest.NewRequest("POST", "/orders", body))
res := rec.Result()          // la réponse figée, comme le client la verrait
if res.StatusCode != 201 { … }
if res.Header.Get("Location") != "/orders/7" { … }
```

Le piège : `rec.Header()` est la **table vivante** du handler. Avec le code fautif du début, `rec.Header().Get("Location")` renvoie bien `/orders/7`, et le test passe. Dans notre essai avec Go 1.27, un en-tête posé après `Write` apparaissait dans `rec.Header()` mais pas dans `rec.Result().Header`. Lis toujours `rec.Result()`, ou lance un vrai serveur avec `httptest.NewServer` quand la couche réseau compte (keep-alive, délais, arrêt).

::checkpoint{id="c3"}

## Quand un handler panique

La documentation de `Handler` décrit le comportement : le serveur suppose que la panique ne concerne que la requête en cours. Il la rattrape, écrit la trace dans son journal (`http: panic serving 127.0.0.1:…: …` suivi de la pile), et coupe la connexion. Le client ne reçoit **pas** de 500 : il voit une connexion fermée (`EOF` pour un client Go). Le serveur continue de servir les autres requêtes.

Dans notre essai, un détail a surpris : quand le `GET` qui panique passe par une connexion déjà utilisée, le client Go considère la coupure comme une connexion morte et **réessaie** la requête. Le handler a paniqué deux ou trois fois pour un seul appel du client. Le client ne réessaie ainsi que les requêtes idempotentes (GET, HEAD, OPTIONS, TRACE, ou une requête qui porte un en-tête `Idempotency-Key`) : un `POST` ne serait pas rejoué.

Pour répondre un vrai 500, il faut rattraper la panique soi-même avec un middleware de récupération, au module suivant. Pour interrompre volontairement une réponse, la documentation prévoit `panic(http.ErrAbortHandler)`, qui coupe la connexion sans écrire de trace.

::checkpoint{id="c4"}

## Envelopper le ResponseWriter

Pour journaliser le statut et la taille de chaque réponse, on enveloppe `w` :

```go
type measuredWriter struct {
	http.ResponseWriter
	status int
	bytes  int
}
```

L'enveloppe embarque l'interface et redéfinit `WriteHeader` et `Write`. Trois erreurs reviennent dans les middlewares qu'on trouve en ligne, et le premier lab les corrige :

- **oublier le 200 implicite :** un handler qui appelle seulement `Write` laisse `status` à zéro ;
- **croire le dernier `WriteHeader`** alors que le serveur garde le premier ;
- **cacher les méthodes du vrai writer :** embarquer `http.ResponseWriter` ne donne que ses trois méthodes. `Flush`, `Hijack` ou `SetWriteDeadline`, que le vrai writer possède, disparaissent.

Depuis Go 1.20, `http.NewResponseController(w)` cherche ces méthodes sur `w`, puis remonte la chaîne d'enveloppes par une méthode `Unwrap() http.ResponseWriter`. Toute enveloppe doit donc avoir :

```go
func (m *measuredWriter) Unwrap() http.ResponseWriter { return m.ResponseWriter }
```

::checkpoint{id="c6"}

> **Si tu viens de Java/Groovy :** `http.Handler` joue le rôle de `HttpServlet.service`, et `ResponseWriter` celui de `HttpServletResponse`, avec la même règle : une fois la réponse « committed » (`isCommitted()`), `setStatus` et `setHeader` sont ignorés. La différence est le modèle d'exécution : Tomcat prend un fil dans un pool borné (200 par défaut), Go lance une goroutine par connexion, sans pool à régler. Et il n'y a pas de conteneur : le serveur est une bibliothèque que ton `main` démarre, comme un Spring Boot dont on aurait retiré Tomcat embarqué.

> **Dans Laravel Go :** le framework se branche exactement là où cette leçon s'arrête. Le guide du cycle de vie décrit le point d'entrée : « Go's HTTP server calls your application with a standard *http.Request, and the kernel wraps it in a web.Request » ([Request Lifecycle](https://laravel.com/go/docs/lifecycle)). Ensuite, un handler Laravel ne reçoit pas de `ResponseWriter` : il **renvoie** une réponse (`func Show(r *web.Request) *web.Response`, [Handlers](https://laravel.com/go/docs/handlers)), et c'est le noyau qui l'écrit à la fin : « Once the outermost middleware returns, the kernel writes the response ». L'erreur d'ordre de cette leçon devient impossible, et un middleware peut encore changer le statut ou les en-têtes au retour. Les paniques sont rattrapées aussi : « One failing request never takes down the server. » Et l'application reste un `http.Handler` ordinaire : « Your application is itself an http.Handler. » Documentation 0.x consultée le 3 décembre 2026.

## Pièges fréquents

- **Poser un en-tête après `WriteHeader` ou `Write`** : ignoré sans erreur.
- **Un `defer` qui pose un en-tête** (durée, cookie) : il s'exécute après le corps, donc trop tard.
- **`http.Error` sans `return`** : la suite du handler écrit un second statut, journalisé comme superflu, et un second corps.
- **Compter sur le reniflage pour le JSON** : pose `Content-Type: application/json` toi-même.
- **Tester `rec.Header()`** au lieu de `rec.Result().Header`.
- **Partager une variable entre requêtes sans verrou** : chaque connexion a sa goroutine.
- **Utiliser `w` ou `r.Body` dans une goroutine après le retour du handler.**

## À retenir

- `Handler` est une interface à une méthode ; routeurs, middlewares et frameworks sont des `Handler` qui en appellent d'autres.
- Une goroutine par connexion ; les requêtes d'une même connexion HTTP/1.1 se suivent.
- En-têtes, puis statut, puis corps. Le premier `WriteHeader` ou `Write` fige tout.
- 200 implicite, `Content-Type` deviné, `Content-Length` ajouté pour les petits corps.
- Une panique coupe la connexion sans 500 ; le serveur continue.
- Teste `rec.Result()`, et donne `Unwrap` à chaque enveloppe de `ResponseWriter`.

## Pour aller plus loin

- [La documentation du paquet net/http](https://pkg.go.dev/net/http)
- [httptest.ResponseRecorder](https://pkg.go.dev/net/http/httptest#ResponseRecorder)
- [http.ResponseController](https://pkg.go.dev/net/http#ResponseController)
- [Le code de net/http/server.go](https://go.dev/src/net/http/server.go)

> **Source :** documentation de Go 1.27, paquet `net/http` (`Handler`, `ResponseWriter`, `Server`) ; documentation 0.x de Laravel Go, pages Request Lifecycle et Handlers.
