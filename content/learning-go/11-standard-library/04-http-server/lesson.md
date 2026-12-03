---
id: go-ch11-l04
title: "Un serveur HTTP avec net/http : handlers, routage et middlewares"
source: { chapter: 13, pages: "360-367" }
duration_min: 55
concepts:
  - id: go-http-server
    label: "http.Server écoute et sert les requêtes ; ses délais (ReadTimeout, WriteTimeout, IdleTimeout) valent zéro par défaut, donc aucun : il faut les fixer, et éviter ListenAndServe et DefaultServeMux du niveau paquet"
  - id: go-http-handler
    label: "http.Handler a une méthode, ServeHTTP(w, r) ; http.HandlerFunc transforme une fonction en Handler ; un handler qui dépend d'autre chose est une méthode d'une struct qui porte ses dépendances"
  - id: go-http-responsewriter
    label: "Une réponse s'écrit dans l'ordre : en-têtes (w.Header()), puis statut (WriteHeader), puis corps (Write) ; Write sans WriteHeader envoie 200 ; http.Error écrit une réponse mais n'arrête pas la fonction"
  - id: go-http-servemux
    label: "Depuis Go 1.22, ServeMux accepte une méthode et des jokers (GET /jobs/{id}, {rest...}, {$}), lus avec r.PathValue ; le motif le plus spécifique gagne, et deux motifs ambigus provoquent une panique à l'enregistrement"
  - id: go-http-middleware
    label: "Un middleware est une fonction func(http.Handler) http.Handler : il agit avant, appelle next.ServeHTTP (ou répond lui-même et s'arrête), puis agit après ; l'ordre d'empilement décide de ce qu'il voit"
  - id: go-http-responsecontroller
    label: "http.ResponseController donne accès aux fonctions optionnelles d'un ResponseWriter (Flush, délais) et renvoie http.ErrNotSupported si elles manquent ; une enveloppe de ResponseWriter doit avoir une méthode Unwrap"
glossary:
  - term: "handler"
    definition: "Code qui reçoit une requête HTTP et écrit la réponse. En Go, toute valeur qui implémente http.Handler."
  - term: "routeur"
    definition: "Handler qui choisit, selon la méthode et le chemin, quel autre handler appeler. http.ServeMux est celui de la bibliothèque standard."
  - term: "middleware"
    definition: "Couche qui enveloppe un handler pour ajouter un traitement commun à plusieurs routes : journal, authentification, rattrapage des paniques."
visuals: [go-ch11-middleware-onion]
labs: [go-ch11-l04-lab-middleware-chain, go-ch11-l04-lab-broken-handlers]
xp: 60
checkpoints:
  - id: c1
    type: single
    prompt: "Ce handler répond-il avec `Content-Type: application/json` ?\n\n`w.WriteHeader(201)` puis `w.Header().Set(\"Content-Type\", \"application/json\")` puis `json.NewEncoder(w).Encode(job)`"
    choices:
      - "Oui, l'ordre des appels n'a pas d'importance"
      - "Non : WriteHeader envoie déjà les en-têtes ; le Set qui suit n'a plus d'effet, et le client reçoit text/plain, deviné à partir du corps"
      - "Non, il répond 200"
      - "Le serveur panique"
    answer: 1
    explanation: "Vérifié avec Go 1.27 : les en-têtes modifiés après WriteHeader ne partent pas. Le serveur devine alors le type à partir des premiers octets du corps, ici text/plain; charset=utf-8."
    concept: go-http-responsewriter
  - id: c2
    type: code-output
    prompt: "Quatre motifs, quatre requêtes. Qu'affiche le programme ?"
    code: |
      package main

      import (
      	"fmt"
      	"net/http"
      	"net/http/httptest"
      )

      func main() {
      	mux := http.NewServeMux()
      	say := func(s string) http.HandlerFunc {
      		return func(w http.ResponseWriter, r *http.Request) {
      			fmt.Fprint(w, s, " ", r.PathValue("id"))
      		}
      	}
      	mux.HandleFunc("GET /jobs/{id}", say("get"))
      	mux.HandleFunc("GET /jobs/latest", say("latest"))
      	mux.HandleFunc("GET /jobs/", say("subtree"))
      	mux.HandleFunc("DELETE /jobs/{id}", say("delete"))
      	for _, req := range []string{"GET /jobs/7", "GET /jobs/latest", "GET /jobs/7/logs", "POST /jobs/7"} {
      		var m, p string
      		fmt.Sscan(req, &m, &p)
      		rec := httptest.NewRecorder()
      		mux.ServeHTTP(rec, httptest.NewRequest(m, p, nil))
      		fmt.Println(rec.Code, rec.Body.String())
      	}
      }
    answer: |
      200 get 7
      200 latest 
      200 subtree 
      405 Method Not Allowed
    explanation: "Le motif le plus spécifique gagne : /jobs/latest (littéral) bat /jobs/{id}. /jobs/7/logs ne correspond qu'au sous-arbre /jobs/. Un chemin connu avec une mauvaise méthode donne 405, avec l'en-tête Allow: DELETE, GET, HEAD."
    concept: go-http-servemux
  - id: c3
    type: single
    prompt: "Tu enregistres `GET /jobs/{id}`, puis `/jobs/latest` (sans méthode). Que se passe-t-il ?"
    choices:
      - "/jobs/latest gagne pour toutes les méthodes"
      - "Une panique au démarrage : /jobs/latest accepte plus de méthodes, mais a un chemin plus spécifique ; aucun des deux n'est plus spécifique que l'autre"
      - "Le dernier enregistré gagne"
      - "Le premier enregistré gagne"
    answer: 1
    explanation: "Vérifié avec Go 1.27 : « pattern \"/jobs/latest\" … conflicts with pattern \"GET /jobs/{id}\" … matches more methods than GET /jobs/{id}, but has a more specific path pattern ». ServeMux refuse les ambiguïtés dès l'enregistrement, au lieu de choisir au hasard."
    concept: go-http-servemux
  - id: c4
    type: single
    prompt: "`Chain(mux, Recover, AccessLog)` : Recover est le plus extérieur. Un handler panique. Que contient le journal d'accès ?"
    choices:
      - "Une ligne avec le statut 500"
      - "Rien pour cette requête : la panique traverse AccessLog, dont le code « après next » ne s'exécute pas, avant d'être rattrapée par Recover"
      - "Une ligne avec le statut 200"
      - "Deux lignes"
    answer: 1
    explanation: "Une panique remonte les appels sans exécuter la suite des fonctions, sauf leurs defer. Mets Recover à l'intérieur d'AccessLog (ou journalise dans un defer) pour voir les 500. Le visuel permet de l'essayer."
    concept: go-http-middleware
  - id: c5
    type: single
    prompt: "Pourquoi le livre déconseille-t-il `http.ListenAndServe(\":8080\", nil)` en production ?"
    choices:
      - "Il est lent"
      - "Il crée un http.Server sans délais (un client lent garde la connexion indéfiniment) et sert http.DefaultServeMux, où n'importe quelle dépendance peut avoir enregistré des routes"
      - "Il ne gère pas HTTP/2"
      - "Il est obsolète depuis Go 1.22"
    answer: 1
    explanation: "Crée ton propre http.Server avec ReadTimeout, WriteTimeout et IdleTimeout, et ton propre ServeMux. Vérifié : (&http.Server{}).ReadTimeout vaut 0s."
    concept: go-http-server
---

## Pourquoi c'est important

L'API de Relay tourne depuis une semaine. Un client mal écrit ouvre des connexions sans jamais rien envoyer, et le serveur finit par manquer de descripteurs de fichiers. Une route répond 404 à toutes les requêtes. Une autre envoie du JSON annoncé comme du texte. Et chaque handler recopie les mêmes vingt lignes de journalisation.

`net/http` est un serveur HTTP/2 de qualité production, dans la bibliothèque standard. Il suffit pour la plupart des services Go, y compris les frameworks comme Laravel Go, construits par-dessus. Cette leçon montre comment l'utiliser, et où sont ses pièges.

## Le serveur et ses délais

```go
s := http.Server{
	Addr:         ":8080",
	ReadTimeout:  30 * time.Second,
	WriteTimeout: 90 * time.Second,
	IdleTimeout:  120 * time.Second,
	Handler:      mux,
}
if err := s.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
	return err
}
```

Par défaut, les délais valent **zéro, c'est-à-dire aucun**. Un client lent ou malveillant peut alors garder une connexion ouverte indéfiniment. Fixe toujours les trois.

::checkpoint{id="c5"}

## Handlers et ResponseWriter

Une requête est servie par un `http.Handler` :

```go
type Handler interface {
	ServeHTTP(http.ResponseWriter, *http.Request)
}
```

`http.HandlerFunc` est un type fonction qui implémente cette interface : `mux.HandleFunc(motif, func(w, r) {…})` accepte donc une simple fonction. Pour un handler qui a besoin d'une base de données ou d'un service, le livre conseille une **méthode sur une struct** qui porte ces dépendances, comme `s.get` dans le lab de débogage.

La réponse s'écrit dans un ordre imposé :

1. les en-têtes, avec `w.Header().Set(…)` ;
2. le statut, avec `w.WriteHeader(code)`. Facultatif pour 200 : le premier `Write` l'envoie ;
3. le corps, avec `w.Write(…)`, ou un `json.Encoder` sur `w`.

::checkpoint{id="c1"}

`http.Error(w, "message", code)` écrit une réponse d'erreur en texte, mais **ne termine pas la fonction**. Sans `return` après lui, le code continue et écrit un second statut, ignoré par le serveur, qui journalise `http: superfluous response.WriteHeader call`, puis un second corps, qui s'ajoute au premier.

## Le routage avec ServeMux

`http.NewServeMux()` crée un routeur. Depuis **Go 1.22**, un motif peut préciser la méthode et contenir des **jokers** :

| Motif | Correspond à |
|---|---|
| `GET /jobs/{id}` | `GET /jobs/7` (et `HEAD`), avec `r.PathValue("id") == "7"` |
| `/files/{rest...}` | `/files/a/b.txt`, avec `rest == "a/b.txt"` |
| `GET /jobs/` | tout le sous-arbre `/jobs/…` ; `/jobs` est redirigé vers `/jobs/` |
| `GET /{$}` | seulement `/`, pas tout le site |

Quand plusieurs motifs correspondent, **le plus spécifique gagne** : un littéral bat un joker ; à chemin égal, un motif avec méthode bat un motif sans méthode ; `/jobs/{id}` bat le sous-arbre `/jobs/`. Un chemin connu avec une mauvaise méthode donne `405 Method Not Allowed` et un en-tête `Allow`.

::checkpoint{id="c2"}

Et si deux motifs se recouvrent sans que l'un soit plus spécifique ? ServeMux refuse de choisir, et panique **dès l'enregistrement**, avec une explication détaillée. L'erreur apparaît au démarrage, jamais en production à 3 h du matin.

::checkpoint{id="c3"}

Un `ServeMux` est lui-même un `Handler` : on peut en imbriquer un dans un autre, avec `http.StripPrefix("/person", person)` pour retirer le début du chemin déjà traité. Le livre déconseille les fonctions du niveau paquet (`http.HandleFunc`, `http.ListenAndServe`) : elles utilisent `http.DefaultServeMux`, un état global où n'importe quelle dépendance peut ajouter des routes.

## Les middlewares

Journaliser, authentifier ou rattraper les paniques concerne toutes les routes. En Go, on le fait avec des **middlewares** : des fonctions qui prennent un `Handler` et en renvoient un autre.

```go
func RequestTimer(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		h.ServeHTTP(w, r) // la suite de la chaîne
		slog.Info("request time", "path", r.URL.Path, "duration", time.Since(start))
	})
}
```

Un middleware fait ses vérifications, puis soit **répond lui-même et s'arrête** (avec `return`), soit appelle `h.ServeHTTP`. Au retour, il peut faire un travail de fin. Pour un middleware configurable, une fonction renvoie le middleware : `TerribleSecurityProvider(password)` dans le livre, `RequestID(gen)` dans le lab.

Les middlewares s'empilent comme les couches d'un oignon : `terribleSecurity(RequestTimer(mux))`. La requête traverse les couches de l'extérieur vers l'intérieur, et la réponse dans l'autre sens. **L'ordre compte** :

::visual{id="go-ch11-middleware-onion"}

::checkpoint{id="c4"}

Pour qu'un middleware connaisse le statut ou la taille de la réponse, il enveloppe le `ResponseWriter` dans son propre type. Le lab le fait.

## Les fonctions optionnelles : ResponseController

`http.ResponseWriter` est une interface : impossible de lui ajouter une méthode sans casser les implémentations existantes. Les fonctions venues plus tard sont donc **optionnelles** : `http.Flusher` pour envoyer tout de suite ce qui a été écrit, `http.Hijacker` pour récupérer la connexion.

Go 1.20 a ajouté un type concret pour y accéder, `http.ResponseController` :

```go
rc := http.NewResponseController(w)
if err := rc.Flush(); err != nil && !errors.Is(err, http.ErrNotSupported) {
	return err
}
```

Le livre y voit une leçon de conception : un type concret peut gagner des méthodes sans rien casser. Attention : si ton middleware enveloppe le `ResponseWriter`, ajoute une méthode `Unwrap() http.ResponseWriter`, sinon `ResponseController` ne trouve plus `Flush`.

> **Sous le capot :** plusieurs comportements vérifiés avec Go 1.27. Un handler qui écrit, puis modifie un en-tête, puis appelle `WriteHeader(418)` : le client reçoit 200 sans l'en-tête, et le serveur journalise `http: superfluous response.WriteHeader call from main.main.func3 (main.go:64)`, avec le fichier et la ligne fautifs. `http.Error` ajoute `X-Content-Type-Options: nosniff` à `Content-Type: text/plain; charset=utf-8`. Le chemin `/jobs/a%2Fb` donne `r.PathValue("id") == "a/b"` : le joker reçoit la valeur décodée. Une requête `/admin` pour le motif `/admin/` reçoit `307 Temporary Redirect` vers `/admin/`. Piège de test : `httptest.ResponseRecorder.Header()` renvoie la map **vivante** du handler, en-têtes ajoutés trop tard compris ; `rec.Result().Header` donne ceux réellement envoyés. Le lab de débogage s'en sert.

> **Si tu viens de Java/Groovy :** `http.Handler` joue le rôle d'un `Servlet` (ou d'un `@Controller` sans magie), `ResponseWriter` celui de `HttpServletResponse`, avec la même règle : une fois la réponse « committed », les en-têtes sont figés. Un middleware correspond à un `Filter` de servlet, et `next.ServeHTTP(w, r)` à `chain.doFilter(req, res)`. Le routage de Spring (`@GetMapping("/jobs/{id}")`) a son équivalent direct dans `GET /jobs/{id}` et `r.PathValue("id")`. Pas de conteneur : le serveur est une valeur `http.Server` dans ton `main`.

> **Dans Laravel Go :** le framework est bâti sur `net/http` : « A web.Request embeds Go's *http.Request, so the fields and methods you know from net/http keep their usual names, including r.Method, r.URL, r.Header, and r.PathValue » ([Requests](https://laravel.com/go/docs/requests)). Ses middlewares suivent le même oignon : « Within each step, middleware run in the order you added them. On the way out, they see the response in the reverse order » ([Middleware](https://laravel.com/go/docs/middleware)). Documentation 0.x consultée le 3 décembre 2026.

## Pièges fréquents

- **Laisser les délais du serveur à zéro**, ou utiliser `http.ListenAndServe` en production.
- **Modifier un en-tête après `WriteHeader` ou `Write`** : il ne part pas.
- **Oublier `return` après `http.Error`**, dans un handler ou un middleware.
- **Un nom de joker mal écrit dans `PathValue`** : chaîne vide, sans erreur.
- **Empiler les middlewares dans le mauvais ordre** : un journal qui ne voit pas les 401 ou les 500.
- **Envelopper le `ResponseWriter` sans `Unwrap`** : `Flush` devient indisponible.

## À retenir

- `http.Server` avec des délais, ton propre `ServeMux`, jamais `DefaultServeMux`.
- En-têtes, puis `WriteHeader`, puis `Write` ; `return` après chaque réponse d'erreur.
- `GET /jobs/{id}` et `r.PathValue("id")` ; le motif le plus spécifique gagne, les ambiguïtés paniquent au démarrage.
- Un middleware est un `func(http.Handler) http.Handler` ; l'ordre d'empilement compte.
- `http.ResponseController` pour `Flush` et les délais, et `Unwrap` dans tes enveloppes.

## Pour aller plus loin

- [La documentation de net/http](https://pkg.go.dev/net/http)
- [Le blog Go : Routing Enhancements for Go 1.22](https://go.dev/blog/routing-enhancements)
- [Les règles de priorité de ServeMux](https://pkg.go.dev/net/http#hdr-Precedence)

> **Source :** *Learning Go*, 2e éd., chapitre 13, pages 360 à 367.
