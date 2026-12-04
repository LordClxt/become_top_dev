---
id: gob-ch01-l01
title: "Les middlewares : un oignon de handlers"
source: { book: laravel-go-docs, chapter: 30, pages: "#ordering", url: "https://laravel.com/go/docs/middleware" }
duration_min: 40
concepts:
  - id: gob-ch01-middleware
    label: "Un middleware net/http est une fonction func(http.Handler) http.Handler : elle reçoit le handler suivant et renvoie un handler qui fait son travail avant et après l'appel à next.ServeHTTP"
  - id: gob-ch01-chain-order
    label: "Dans une chaîne, le premier middleware listé est le plus à l'extérieur : il voit la requête en premier et la réponse en dernier ; une panique saute le code « après next » de chaque couche qui ne la rattrape pas"
  - id: gob-ch01-short-circuit
    label: "Un middleware qui répond sans appeler next court-circuite la suite : ni les middlewares plus profonds ni le handler ne s'exécutent ; il doit écrire return après sa réponse"
  - id: gob-ch01-after-headers
    label: "Un en-tête posé après next arrive trop tard si le handler a écrit ; pour agir au retour sur les en-têtes, il faut envelopper le ResponseWriter et intervenir juste avant WriteHeader"
  - id: gob-ch01-middleware-config
    label: "Une fabrique de middleware a trois niveaux : la configuration (appelée une fois), l'enveloppe (une fois par chaîne construite) et le handler intérieur (une fois par requête)"
glossary:
  - term: "middleware"
    definition: "Code placé autour des handlers, qui s'exécute pour chaque requête avant et après le handler : authentification, journal, en-têtes, récupération de panique."
  - term: "court-circuit"
    definition: "Un middleware qui répond lui-même, sans appeler le handler suivant : un 401, une redirection, une réponse en cache."
  - term: "oignon"
    definition: "Image courante pour une chaîne de middlewares : chaque couche enveloppe la suivante, la requête traverse les couches vers le centre, la réponse ressort dans l'ordre inverse."
visuals: [gob-ch01-onion]
labs: [gob-ch01-l01-lab-onion]
xp: 60
checkpoints:
  - id: c1
    type: code-output
    prompt: "Deux requêtes traversent la chaîne A, auth, B : la première avec un jeton, la seconde sans. Qu'affiche le programme ?"
    code: |
      package main

      import (
      	"fmt"
      	"net/http"
      	"net/http/httptest"
      )

      type Middleware func(http.Handler) http.Handler

      func Chain(h http.Handler, mws ...Middleware) http.Handler {
      	for i := len(mws) - 1; i >= 0; i-- {
      		h = mws[i](h)
      	}
      	return h
      }

      func trace(name string) Middleware {
      	return func(next http.Handler) http.Handler {
      		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
      			fmt.Println("→", name)
      			next.ServeHTTP(w, r)
      			fmt.Println("←", name)
      		})
      	}
      }

      func auth(next http.Handler) http.Handler {
      	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
      		if r.Header.Get("Authorization") == "" {
      			fmt.Println("auth : 401")
      			http.Error(w, "unauthorized", http.StatusUnauthorized)
      			return
      		}
      		next.ServeHTTP(w, r)
      	})
      }

      func main() {
      	h := Chain(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
      		fmt.Println("handler")
      	}), trace("A"), auth, trace("B"))

      	for _, token := range []string{"Bearer x", ""} {
      		req := httptest.NewRequest("GET", "/", nil)
      		if token != "" {
      			req.Header.Set("Authorization", token)
      		}
      		rec := httptest.NewRecorder()
      		h.ServeHTTP(rec, req)
      		fmt.Println("status", rec.Code)
      	}
      }
    answer: "→ A\n→ B\nhandler\n← B\n← A\nstatus 200\n→ A\nauth : 401\n← A\nstatus 401"
    explanation: "Chain enveloppe de la fin vers le début : A est le plus à l'extérieur. Avec un jeton, la requête descend A, auth, B, le handler, puis remonte B et A. Sans jeton, auth répond et ne rappelle pas next : B et le handler ne s'exécutent pas, mais A, plus à l'extérieur, voit encore le retour. Vérifié avec Go 1.27."
    concept: gob-ch01-chain-order
  - id: c2
    type: single
    prompt: "Ce middleware est censé ajouter `X-Frame-Options: DENY` à toutes les réponses. Les clients ne le reçoivent jamais quand le handler écrit un corps. Pourquoi ?\n\n```go\nfunc secure(next http.Handler) http.Handler {\n\treturn http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {\n\t\tnext.ServeHTTP(w, r)\n\t\tw.Header().Set(\"X-Frame-Options\", \"DENY\")\n\t})\n}\n```"
    choices:
      - "Il faut utiliser Header().Add au lieu de Set"
      - "Le handler a écrit : les en-têtes sont déjà figés quand next retourne, l'ajout est ignoré"
      - "X-Frame-Options est filtré par net/http"
      - "Il manque un appel à WriteHeader après Set"
    answer: 1
    explanation: "La règle de la leçon 1 du module 00 s'applique aussi aux middlewares : le premier Write du handler fige les en-têtes. Un en-tête qui ne dépend pas de la réponse se pose avant next. Un en-tête qui en dépend (une durée) demande d'envelopper le ResponseWriter."
    concept: gob-ch01-after-headers
  - id: c3
    type: single
    prompt: "La chaîne est `Chain(h, Recover, Logger)` et le handler panique. Le client reçoit bien un 500. Que contient le journal d'accès ?"
    choices:
      - "Une ligne avec status=500"
      - "Une ligne avec status=200"
      - "Aucune ligne : la panique traverse Logger, dont le code après next ne s'exécute pas"
      - "Deux lignes"
    answer: 2
    explanation: "Recover est à l'extérieur : la panique remonte d'abord à travers Logger, qui n'a pas de defer, et saute sa ligne de journal. Avec Chain(h, Logger, Recover), Recover répond 500 et rend la main normalement à Logger, qui journalise status=500. Essaie les deux ordres dans le visuel."
    concept: gob-ch01-chain-order
  - id: c4
    type: code-output
    prompt: "Combien de fois chaque niveau de la fabrique s'exécute-t-il ? Qu'affiche le programme ?"
    code: |
      package main

      import (
      	"fmt"
      	"net/http"
      	"net/http/httptest"
      )

      func requireRole(role string) func(http.Handler) http.Handler {
      	fmt.Println("config", role)
      	return func(next http.Handler) http.Handler {
      		fmt.Println("enveloppe", role)
      		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
      			fmt.Println("requête", role)
      			next.ServeHTTP(w, r)
      		})
      	}
      }

      func main() {
      	admin := requireRole("admin")
      	ok := http.HandlerFunc(func(http.ResponseWriter, *http.Request) {})
      	users := admin(ok)
      	orders := admin(ok)
      	for _, h := range []http.Handler{users, users, orders} {
      		h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", "/", nil))
      	}
      }
    answer: "config admin\nenveloppe admin\nenveloppe admin\nrequête admin\nrequête admin\nrequête admin"
    explanation: "requireRole(\"admin\") s'exécute une fois : c'est là qu'on prépare la configuration (compiler une expression, lire un secret). La fonction qu'il renvoie s'exécute une fois par handler enveloppé, ici deux. Le handler intérieur s'exécute à chaque requête : rien de coûteux ni de partagé sans verrou ne doit s'y trouver. Vérifié avec Go 1.27."
    concept: gob-ch01-middleware-config
---

## Le même code au début de chaque handler

Comptoir a maintenant douze handlers. Chacun commence par les mêmes lignes : vérifier le jeton d'accès, poser les en-têtes de sécurité, noter l'heure de début pour le journal. Un handler ajouté la semaine dernière a oublié la vérification du jeton : les commandes de tous les clients étaient lisibles sans authentification pendant trois jours.

Le code commun à toutes les requêtes ne doit pas être recopié dans chaque handler. Il doit **envelopper** les handlers, à un seul endroit. C'est le rôle d'un **middleware**. Ce module construit la pile de middlewares de Comptoir et d'Atelier : chaîne, valeurs de contexte, erreurs et récupération des paniques.

## Un handler qui enveloppe un handler

En `net/http`, un middleware n'a pas de type spécial. C'est une fonction qui reçoit le handler suivant et renvoie un nouveau handler :

```go
func secure(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff") // avant le handler
		next.ServeHTTP(w, r)                                // le reste de la chaîne
		// ici : après le handler
	})
}
```

Le type `func(http.Handler) http.Handler` est la convention de tout l'écosystème : les middlewares des bibliothèques tierces, ceux de `net/http` comme `http.StripPrefix` ou `http.TimeoutHandler`, et les tiens se combinent sans adaptateur.

Le middleware décide de trois choses : ce qu'il fait **avant** `next`, s'il appelle `next`, et ce qu'il fait **après**.

## L'ordre : un oignon

Empiler les appels à la main devient vite illisible : `logger(recoverer(auth(secure(h))))`. Une petite fonction `Chain` les range dans l'ordre de lecture :

```go
type Middleware func(http.Handler) http.Handler

func Chain(h http.Handler, mws ...Middleware) http.Handler {
	for i := len(mws) - 1; i >= 0; i-- {
		h = mws[i](h)
	}
	return h
}

handler := Chain(orders, logger, recoverer, auth)
```

La boucle part de la fin : le dernier middleware enveloppe le handler en premier, le premier enveloppe tout le reste. Le premier listé est donc le plus **à l'extérieur**. La requête traverse les couches de l'extérieur vers le centre, la réponse remonte dans l'ordre inverse, comme dans un oignon.

::checkpoint{id="c1"}

L'ordre change ce que chaque couche voit. Une panique remonte la pile d'appels et **saute** le code « après next » de chaque couche, sauf celle qui la rattrape avec `defer` et `recover`. Si le journal d'accès est à l'intérieur de la récupération, il ne verra jamais les requêtes qui paniquent.

::visual{id="gob-ch01-onion"}

::checkpoint{id="c3"}

L'ordre habituel, de l'extérieur vers l'intérieur : identifiant de requête, journal, récupération des paniques, en-têtes de sécurité, puis les contrôles propres à un groupe de routes (authentification, droits).

## Court-circuiter

Un middleware peut répondre lui-même et ne pas appeler `next`. C'est ce que fait un contrôle d'accès :

```go
func RequireToken(token string) Middleware {
	want := []byte("Bearer " + token)
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			got := []byte(r.Header.Get("Authorization"))
			if subtle.ConstantTimeCompare(got, want) != 1 {
				w.Header().Set("WWW-Authenticate", "Bearer")
				http.Error(w, "unauthorized", http.StatusUnauthorized)
				return // sans ce return, le handler s'exécute quand même
			}
			next.ServeHTTP(w, r)
		})
	}
}
```

Deux détails :

- **Le `return` après la réponse.** Sans lui, `next` s'exécute, le handler écrit sa réponse derrière le 401, et les données protégées partent quand même.
- **La comparaison en temps constant.** `got != want` s'arrête au premier octet différent : un attaquant qui mesure les temps de réponse peut deviner le jeton octet par octet. `crypto/subtle.ConstantTimeCompare` prend toujours le même temps pour des entrées de même longueur.

## Configurer un middleware

`RequireToken(token)` est une **fabrique** : elle reçoit la configuration et renvoie le middleware. Chacun des trois niveaux s'exécute à un moment différent :

```go
func requireRole(role string) Middleware {         // 1. une fois : préparer la configuration
	return func(next http.Handler) http.Handler {   // 2. une fois par handler enveloppé
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// 3. à chaque requête
		})
	}
}
```

Le travail coûteux (compiler une expression régulière, lire un secret, préparer une table) va au niveau 1. Au niveau 3, tout ce qui est partagé entre requêtes doit être protégé : ce code s'exécute en parallèle dans les goroutines des connexions.

::checkpoint{id="c4"}

## Agir sur la réponse, au retour

Le code après `next` voit une réponse **déjà envoyée** si le handler a écrit. Un en-tête posé à ce moment-là n'arrive jamais :

::checkpoint{id="c2"}

Deux cas se présentent :

- **L'en-tête ne dépend pas de la réponse** (sécurité, CORS, identifiant de requête) : pose-le **avant** `next`.
- **Il en dépend** (la durée de traitement dans `Server-Timing`, une signature du corps) : enveloppe le `ResponseWriter`, et pose l'en-tête dans ta méthode `WriteHeader`, juste avant de déléguer. Ton `Write` doit faire de même si le handler écrit sans `WriteHeader`. Si le handler n'écrit rien, pose-le après `next` : le serveur n'enverra les en-têtes qu'après ton retour. Et comme toute enveloppe, elle doit avoir `Unwrap`.

C'est une limite de conception de `net/http` : la réponse est un flux qui part au fil de l'eau, pas une valeur que le middleware peut modifier avant l'envoi. Les frameworks qui veulent des middlewares « au retour » plus simples renversent ce modèle, comme Laravel Go.

> **Si tu viens de Java/Groovy :** un middleware est un `Filter` de servlet : `chain.doFilter(request, response)` joue le rôle de `next.ServeHTTP`, et un filtre qui ne l'appelle pas court-circuite la chaîne. Le problème des en-têtes au retour existe aussi : la documentation de Spring MVC prévient que `postHandle` d'un `HandlerInterceptor` est peu utile avec `@ResponseBody`, parce que la réponse est déjà écrite et validée (« committed ») avant son appel, et conseille un `ResponseBodyAdvice`. L'ordre se règle avec `@Order` ou `FilterRegistrationBean.setOrder` ; en Go, c'est simplement l'ordre des arguments de `Chain`.

> **Dans Laravel Go :** un middleware est un type avec une méthode `Handle(r *web.Request, next web.Next) *web.Response`. Comme `next` **renvoie** la réponse au lieu de l'écrire, le problème des en-têtes au retour disparaît : « Code before next runs before your handler, and code after it runs once the response is ready. » L'exemple de la documentation pose justement un `Server-Timing` après `next`. L'ordre suit la même image d'oignon : « Within each step, middleware run in the order you added them. On the way out, they see the response in the reverse order. » Et les middlewares `net/http` de l'écosystème restent utilisables : « Much of Go's middleware is written for net/http, as a function that takes an http.Handler and returns another one. To use one of these functions as a Laravel middleware, wrap it with web.WrapMiddleware. » Source : [Middleware](https://laravel.com/go/docs/middleware). Documentation 0.x consultée le 3 décembre 2026.

## Pièges fréquents

- **`Chain` qui enveloppe dans le mauvais sens** : le dernier middleware listé devient le plus à l'extérieur.
- **Oublier `return`** après une réponse de refus.
- **Comparer un secret avec `!=`** au lieu de `subtle.ConstantTimeCompare`.
- **Poser un en-tête après `next`.**
- **Placer le journal à l'intérieur de la récupération** : les paniques ne sont jamais journalisées.
- **Faire un travail coûteux au niveau de la requête** au lieu de la configuration.

## À retenir

- Un middleware est un `func(http.Handler) http.Handler`.
- Le premier listé est le plus à l'extérieur ; une panique saute le code « après next ».
- Répondre sans appeler `next` court-circuite la chaîne : `return`.
- Les en-têtes au retour demandent une enveloppe de `ResponseWriter`.
- Configuration une fois, enveloppe une fois par handler, code intérieur à chaque requête.

## Pour aller plus loin

- [Le type http.Handler](https://pkg.go.dev/net/http#Handler)
- [crypto/subtle.ConstantTimeCompare](https://pkg.go.dev/crypto/subtle#ConstantTimeCompare)
- [La documentation Spring MVC sur les intercepteurs](https://docs.spring.io/spring-framework/reference/web/webmvc/mvc-servlet/handlermapping-interceptor.html)

> **Source :** documentation 0.x de Laravel Go, page Middleware ; documentation de Go 1.27, paquets `net/http` et `crypto/subtle`.
