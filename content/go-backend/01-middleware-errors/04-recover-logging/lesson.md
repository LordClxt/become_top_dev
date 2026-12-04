---
id: gob-ch01-l04
title: "Rattraper les paniques, journaliser chaque requête"
source: { book: laravel-go-docs, chapter: 14, pages: "#panics", url: "https://laravel.com/go/docs/errors" }
duration_min: 45
concepts:
  - id: gob-ch01-recover
    label: "Un middleware Recover appelle recover() dans un defer, journalise la valeur et la pile (debug.Stack) avec le contexte de la requête, et répond 500 : le client reçoit une vraie réponse, et la panique d'une requête n'atteint pas les autres"
  - id: gob-ch01-abort-after-write
    label: "Si la réponse a commencé quand la panique arrive, écrire un 500 la corrompt (le texte est collé au corps, le statut reste 200) : il faut couper la connexion avec panic(http.ErrAbortHandler), que le serveur ne journalise pas"
  - id: gob-ch01-goroutine-panic
    label: "recover ne rattrape que les paniques de sa propre goroutine : une panique non rattrapée dans une goroutine lancée par un handler arrête tout le processus, et aucun middleware ne peut l'empêcher"
  - id: gob-ch01-access-log
    label: "Le journal d'accès écrit une ligne par requête après la réponse (méthode, route r.Pattern, statut, octets, durée) depuis un defer, pour couvrir aussi les requêtes interrompues par une panique"
  - id: gob-ch01-stack-order
    label: "Ordre de la pile : identifiant de requête, puis journal d'accès, puis Recover, puis le routeur. Le journal voit ainsi le 500 de Recover, l'identifiant de requête dans le contexte, et le r.Pattern que le routeur pose sur la même requête"
glossary:
  - term: "panique"
    definition: "Arrêt du déroulement normal d'une goroutine (accès hors limites, map nil, panic explicite) ; les defer s'exécutent en remontant, jusqu'à un recover ou la fin du processus."
  - term: "recover"
    definition: "Fonction intégrée qui arrête une panique ; elle n'agit que si elle est appelée directement par une fonction différée, dans la goroutine qui panique."
  - term: "journal d'accès"
    definition: "Une ligne par requête HTTP avec son résultat (statut, taille, durée), pour compter, chercher et alerter."
visuals: []
labs: [gob-ch01-l04-lab-recover-log]
xp: 70
checkpoints:
  - id: c1
    type: code-output
    prompt: "Ce middleware Recover est celui de beaucoup de tutoriels. Qu'affiche le programme ?"
    code: |
      package main

      import (
      	"fmt"
      	"io"
      	"net/http"
      	"net/http/httptest"
      )

      func Recover(next http.Handler) http.Handler {
      	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
      		defer func() {
      			if v := recover(); v != nil {
      				http.Error(w, "internal error", http.StatusInternalServerError)
      			}
      		}()
      		next.ServeHTTP(w, r)
      	})
      }

      func main() {
      	early := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
      		var m map[string]int
      		m["hits"]++
      		io.WriteString(w, "ok")
      	})
      	late := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
      		io.WriteString(w, "id,item\n")
      		var m map[string]int
      		m["hits"]++
      	})
      	for _, h := range []http.Handler{early, late} {
      		rec := httptest.NewRecorder()
      		Recover(h).ServeHTTP(rec, httptest.NewRequest("GET", "/export", nil))
      		fmt.Printf("%d %q\n", rec.Code, rec.Body.String())
      	}
      }
    answer: "500 \"internal error\\n\"\n200 \"id,item\\ninternal error\\n\""
    explanation: "Écrire dans une map nil panique. Pour early, rien n'est parti : le 500 est correct. Pour late, le premier Write a figé le statut à 200 ; le WriteHeader(500) de http.Error est ignoré (un vrai serveur journalise « superfluous response.WriteHeader call ») et le texte est collé au CSV. Le client reçoit un fichier corrompu avec un statut de succès. Vérifié avec Go 1.27."
    concept: gob-ch01-abort-after-write
  - id: c2
    type: single
    prompt: "Un handler d'inscription lance `go sendWelcomeEmail(u)` pour répondre vite. Un jour, sendWelcomeEmail panique sur un pointeur nil. Que se passe-t-il, avec le middleware Recover en place ?"
    choices:
      - "Recover rattrape la panique et journalise la pile"
      - "Le serveur net/http rattrape la panique et ferme la connexion"
      - "Le processus entier s'arrête : recover n'agit que dans la goroutine qui panique, et cette goroutine n'a aucun defer avec recover"
      - "Seule la goroutine de l'e-mail s'arrête, avec un message dans le journal"
    answer: 2
    explanation: "Une panique non rattrapée dans n'importe quelle goroutine termine le programme, avec toutes les requêtes en cours. Le Recover du handler est dans une autre goroutine. Il faut un defer avec recover au début de chaque goroutine que l'on lance, ou un utilitaire qui le fait. Vérifié avec Go 1.27 : le serveur s'arrête avec « panic: background », code de sortie 2."
    concept: gob-ch01-goroutine-panic
  - id: c3
    type: code-output
    prompt: "logRoute journalise après le handler la route trouvée et l'identifiant mis dans le contexte par withID. Qu'affiche le programme ?"
    code: |
      package main

      import (
      	"context"
      	"fmt"
      	"net/http"
      	"net/http/httptest"
      )

      type key struct{}

      func withID(next http.Handler) http.Handler {
      	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
      		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), key{}, "r-1")))
      	})
      }

      func logRoute(name string, next http.Handler) http.Handler {
      	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
      		next.ServeHTTP(w, r)
      		fmt.Printf("%s route=%q id=%v\n", name, r.Pattern, r.Context().Value(key{}))
      	})
      }

      func main() {
      	mux := http.NewServeMux()
      	mux.HandleFunc("GET /orders/{id}", func(w http.ResponseWriter, r *http.Request) {})
      	req := func() *http.Request { return httptest.NewRequest("GET", "/orders/7", nil) }
      	logRoute("A", withID(mux)).ServeHTTP(httptest.NewRecorder(), req())
      	withID(logRoute("B", mux)).ServeHTTP(httptest.NewRecorder(), req())
      }
    answer: "A route=\"\" id=<nil>\nB route=\"GET /orders/{id}\" id=r-1"
    explanation: "ServeMux pose Pattern sur la requête qu'il reçoit. En A, withID passe une copie (WithContext) au routeur : logRoute garde l'original, sans route ni identifiant. En B, logRoute reçoit la copie qui porte l'identifiant, et la passe telle quelle au routeur, qui y écrit Pattern. Le journal d'accès se place donc après le middleware d'identifiant, sans copie de la requête entre lui et le routeur. Vérifié avec Go 1.27."
    concept: gob-ch01-stack-order
  - id: c4
    type: code-output
    prompt: "logRecover appelle recover. Qu'affiche le programme ?"
    code: |
      package main

      import "fmt"

      func logRecover(name string) {
      	if v := recover(); v != nil {
      		fmt.Println(name, "rattrape :", v)
      	}
      }

      func direct() {
      	defer logRecover("direct")
      	panic("a")
      }

      func nested() {
      	defer func() {
      		logRecover("nested")
      	}()
      	panic("b")
      }

      func main() {
      	direct()
      	fmt.Println("après direct")
      	defer func() { fmt.Println("main rattrape :", recover()) }()
      	nested()
      	fmt.Println("après nested")
      }
    answer: "direct rattrape : a\naprès direct\nmain rattrape : b"
    explanation: "recover n'arrête une panique que s'il est appelé directement par la fonction différée. Dans direct, logRecover est elle-même la fonction différée : elle rattrape « a ». Dans nested, la fonction différée est la closure, et logRecover est appelée par elle : son recover renvoie nil, la panique continue jusqu'au defer de main, et « après nested » ne s'affiche jamais. Vérifié avec Go 1.27."
    concept: gob-ch01-recover
---

## L'export qui renvoyait 200

Vendredi soir, l'export CSV de Comptoir rencontre une commande sans client. Un pointeur nil, une panique. Le serveur `net/http` la rattrape, coupe la connexion et écrit une pile dans la sortie d'erreur standard, que personne ne lit. Le journal d'accès, lui, ne voit rien : la ligne est écrite après `next.ServeHTTP`, qui n'est jamais revenu.

Lundi, quelqu'un ajoute le middleware Recover trouvé dans un tutoriel. Les paniques en début de handler donnent enfin des 500. Mais l'export, qui panique au milieu, renvoie maintenant **un statut 200** et un fichier terminé par `internal error`. Les clients l'importent dans leur comptabilité.

Cette leçon termine la pile de Comptoir : un Recover qui ne corrompt rien, et un journal d'accès qui voit toutes les requêtes.

## Panic, defer, recover

Une **panique** arrête la fonction en cours, exécute ses `defer`, puis remonte d'appelant en appelant en exécutant les leurs. Si une fonction différée appelle `recover()`, la panique s'arrête là, et la fonction qui contenait ce `defer` revient normalement. Sinon, le programme s'arrête.

Deux règles de la spécification rendent `recover` plus étroit qu'un `catch` :

- il ne fait effet **que s'il est appelé directement par la fonction différée** : appelé depuis une fonction que celle-ci appelle, il renvoie `nil` ;
- il n'agit que sur **la goroutine qui panique**.

::checkpoint{id="c4"}

En Go, une panique signale un **bug** : une map nil, un index hors limites, un invariant violé. Les échecs prévus (commande introuvable, base indisponible) sont des `error`, traités à la leçon précédente.

## Le filet de net/http, et pourquoi il ne suffit pas

Le serveur `net/http` rattrape déjà les paniques des handlers. Sa documentation le dit : il suppose que l'effet de la panique est limité à la requête active, il la rattrape, écrit une pile dans le journal du serveur, puis ferme la connexion. Le processus continue de servir les autres requêtes.

Ce filet a trois défauts :

- le client ne reçoit **aucune réponse**, juste une connexion fermée ; un 500 serait plus clair ;
- la pile part dans `Server.ErrorLog` (par défaut la sortie d'erreur), sans identifiant de requête, hors de vos journaux structurés ;
- les middlewares extérieurs n'ont jamais la main après `next.ServeHTTP` : pas de ligne de journal d'accès.

D'où un middleware **Recover**, placé près des handlers.

## Un Recover qui ne corrompt rien

Le Recover le plus répandu fait `http.Error(w, "internal error", 500)` dans son `defer`. Il fonctionne tant que le handler n'a rien écrit :

::checkpoint{id="c1"}

Une fois le premier octet du corps envoyé, le statut est figé. Recover doit donc **savoir** si la réponse a commencé, avec la même enveloppe que l'adaptateur d'erreurs de la leçon 3, et choisir :

- **rien n'est parti** : répondre 500 ;
- **la réponse a commencé** : couper la connexion. Un client HTTP voit alors une réponse incomplète (corps tronqué, `unexpected EOF`) et sait qu'il ne doit pas l'utiliser.

Pour couper sans bruit, `net/http` fournit une valeur de panique spéciale : « ErrAbortHandler is a sentinel panic value to abort a handler. » Le serveur ferme la connexion sans écrire de pile.

```go
func Recover(log *slog.Logger) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			rw := &recorder{ResponseWriter: w}
			defer func() {
				v := recover()
				if v == nil {
					return
				}
				if v == http.ErrAbortHandler {
					panic(v) // interruption voulue : on la laisse passer
				}
				log.ErrorContext(r.Context(), "panic",
					"panic", v, "path", r.URL.Path, "stack", string(debug.Stack()))
				if rw.status != 0 {
					panic(http.ErrAbortHandler) // trop tard pour un 500
				}
				http.Error(rw, "internal error", http.StatusInternalServerError)
			}()
			next.ServeHTTP(rw, r)
		})
	}
}
```

Quelques détails comptent :

- `debug.Stack()` appelé dans le `defer` donne la pile **de la panique** : les fonctions du handler sont encore sur la pile pendant l'exécution des `defer`.
- `ErrorContext(r.Context(), …)` ajoute le `request_id` grâce au handler slog de la leçon 2. C'est cet identifiant que le client citera.
- Les en-têtes que le handler a posés avant de paniquer (un `Set-Cookie`, un `Content-Type: application/json`) sont encore dans `w.Header()`. Ils partiraient avec le 500. Le TP les retire.
- `recover()` ne voit pas une panique de valeur `nil` depuis Go 1.21 : `panic(nil)` devient une `*runtime.PanicNilError`, donc `v == nil` veut bien dire « pas de panique ».

## Les goroutines que vous lancez

Recover protège la goroutine de la requête, et seulement elle.

::checkpoint{id="c2"}

Toute goroutine lancée depuis un handler doit donc se protéger elle-même :

```go
func Go(ctx context.Context, log *slog.Logger, f func()) {
	go func() {
		defer func() {
			if v := recover(); v != nil {
				log.ErrorContext(ctx, "panic in background task",
					"panic", v, "stack", string(debug.Stack()))
			}
		}()
		f()
	}()
}
```

Le `ctx` passé ici sert au journal ; pour le travail lui-même, souvenez-vous du module 12 de Learning Go : le contexte de la requête est annulé dès que la réponse est envoyée, il faut `context.WithoutCancel` pour un travail qui lui survit.

## Une ligne par requête

Le **journal d'accès** écrit une ligne par requête, après la réponse : méthode, route, statut, octets, durée. C'est la base des tableaux de bord (taux de 5xx, latence par route) et la première chose consultée lors d'un incident.

Deux choix le rendent utile :

- **La route, pas le chemin.** `r.Pattern` (depuis Go 1.23) contient le motif qui a choisi le handler, `GET /orders/{id}`, au lieu de `/orders/7`, `/orders/8`… Il permet de regrouper par route sans exploser le nombre de valeurs. Il est vide si aucun motif n'a été trouvé (un 404 du routeur).
- **Un `defer`.** La ligne est écrite même si `next` panique, avec un attribut `aborted`. La panique continue ensuite son chemin : ce n'est pas au journal de la rattraper.

Le niveau suit le statut : `INFO` en temps normal, `ERROR` pour un 5xx, pour qu'une alerte puisse s'y accrocher.

## L'ordre de la pile

Chaque middleware a besoin de quelque chose que pose un autre :

- le journal d'accès veut le **500** écrit par Recover : il est donc à l'extérieur de Recover ;
- il veut le **request_id** dans le contexte : il est donc à l'intérieur du middleware d'identifiant ;
- il veut **`r.Pattern`**, que le routeur écrit sur la requête qu'il reçoit.

Ce dernier point demande de regarder sous le capot :

::checkpoint{id="c3"}

L'ordre de Comptoir, de l'extérieur vers l'intérieur :

```go
handler := Chain(mux,
	RequestID,          // pose X-Request-Id et le contexte
	AccessLog(log),     // voit tout ce qui est en dessous
	Recover(log),       // transforme une panique en 500
)
```

Si un middleware placé entre le journal et le routeur appelle `r.WithContext`, la route n'est plus visible du journal. Placez-le au-dessus, ou faites-lui transmettre la route d'une autre façon (un pointeur rangé dans le contexte, par exemple).

> **Si tu viens de Java/Groovy :** le conteneur de servlets transforme une exception non rattrapée en page 500, et Tomcat écrit le journal d'accès avec son Access Log Valve ([documentation](https://tomcat.apache.org/tomcat-10.1-doc/config/valve.html)). La vraie différence est ailleurs : en Java, une exception non rattrapée dans un thread que tu lances **ne termine que ce thread**, et le `Thread.UncaughtExceptionHandler` est appelé « When a thread is about to terminate due to an uncaught exception » ([Javadoc](https://docs.oracle.com/en/java/javase/21/docs/api/java.base/java/lang/Thread.UncaughtExceptionHandler.html)). En Go, une panique non rattrapée dans une goroutine arrête **tout le processus**. Et `recover` n'est pas un `catch` : il ne sert qu'aux bugs, dans un `defer`, dans la même goroutine.

> **Dans Laravel Go :** le framework fournit ce filet : « If a handler or a middleware panics, Laravel recovers the panic, reports a *web.PanicError that holds the panic's value and its stack, and renders a 500 response ». Avec la même limite qu'ici : « Laravel doesn't recover a panic in a goroutine that you start yourself, so that panic ends the whole process. » Il propose `r.Background` pour lancer un travail qui rattrape ses paniques. Côté journal, chaque message porte le `request_id`, et « When the request finishes, Laravel also writes a line recording its status and duration. » Sources : [Error Handling](https://laravel.com/go/docs/errors#panics) et [Logging](https://laravel.com/go/docs/logging#errors-and-panics). Documentation 0.x consultée le 3 décembre 2026.

## Pièges fréquents

- **Écrire un 500 après le début de la réponse** : statut 200, corps corrompu.
- **Appeler `recover` dans une fonction utilitaire** appelée par la closure différée : il renvoie `nil`.
- **Lancer une goroutine sans `defer`/`recover`** : une panique arrête le serveur.
- **Rattraper `http.ErrAbortHandler`** et le journaliser comme un bug.
- **Écrire la ligne d'accès après `next` sans `defer`** : les requêtes qui paniquent disparaissent du journal.
- **Journaliser `r.URL.Path` comme route** : une valeur par identifiant.
- **Placer le journal d'accès à l'intérieur de Recover** : il ne voit jamais le 500.

## À retenir

- Recover : `defer`, `recover`, journal avec la pile et le contexte, 500 si rien n'est parti, sinon `panic(http.ErrAbortHandler)`.
- `recover` : appelé directement par la fonction différée, dans la goroutine qui panique.
- Chaque goroutine lancée se protège elle-même.
- Journal d'accès : `defer`, `r.Pattern`, statut, octets, durée, niveau selon le statut.
- Ordre : identifiant, journal d'accès, Recover, routeur.

## Pour aller plus loin

- [Defer, Panic, and Recover, sur le blog Go](https://go.dev/blog/defer-panic-and-recover)
- [La spécification de Go, Handling panics](https://go.dev/ref/spec#Handling_panics)
- [net/http, ErrAbortHandler](https://pkg.go.dev/net/http#ErrAbortHandler)
- [Le paquet log/slog](https://pkg.go.dev/log/slog)

> **Source :** documentation 0.x de Laravel Go, pages Error Handling et Logging ; documentation de Go 1.27, paquets `net/http`, `runtime/debug` et `log/slog`.
