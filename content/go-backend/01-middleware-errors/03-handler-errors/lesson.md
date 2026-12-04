---
id: gob-ch01-l03
title: "Des handlers qui renvoient une erreur, une seule traduction en HTTP"
source: { book: laravel-go-docs, chapter: 14, pages: "#returning-errors", url: "https://laravel.com/go/docs/errors" }
duration_min: 45
concepts:
  - id: gob-ch01-error-handlers
    label: "Un handler de forme func(w, r) error, adapté en http.Handler, renvoie ses erreurs au lieu d'écrire une réponse d'erreur à chaque endroit : la traduction en HTTP se fait une seule fois, dans l'adaptateur"
  - id: gob-ch01-status-from-error
    label: "Le statut vient de l'erreur elle-même : une méthode StatusCode() trouvée dans la chaîne par errors.As (ou errors.AsType), ou une erreur sentinelle reconnue par errors.Is ; jamais par == ni par une assertion directe, qui ratent les erreurs enveloppées"
  - id: gob-ch01-problem-json
    label: "La RFC 9457 définit application/problem+json : type (about:blank par défaut), title, status (le même que la réponse), detail (pour aider le client à corriger), instance"
  - id: gob-ch01-no-leak
    label: "Pour une erreur 5xx, le client reçoit un message générique et le journal reçoit l'erreur complète ; le contexte ajouté par fmt.Errorf sert aux journaux, pas au client"
  - id: gob-ch01-error-after-write
    label: "Une erreur renvoyée après le début de la réponse ne peut plus changer le statut : l'adaptateur doit le savoir (enveloppe qui note la première écriture) et seulement journaliser"
glossary:
  - term: "problem details"
    definition: "Format JSON normalisé par la RFC 9457 pour décrire une erreur d'API HTTP, servi avec le type de contenu application/problem+json."
  - term: "erreur sentinelle"
    definition: "Valeur d'erreur déclarée une fois (var ErrNotFound = errors.New(...)) et comparée avec errors.Is."
  - term: "adaptateur"
    definition: "Code qui transforme une forme de fonction en une autre ; ici, un handler qui renvoie une error en http.Handler ordinaire."
visuals: []
labs: [gob-ch01-l03-lab-problem-json, gob-ch01-l03-lab-swallowed-status]
xp: 70
checkpoints:
  - id: c1
    type: code-output
    prompt: "Quel statut chaque erreur produit-elle ? Qu'affiche le programme ?"
    code: |
      package main

      import (
      	"errors"
      	"fmt"
      	"net/http"
      )

      var ErrNotFound = errors.New("order not found")

      type statusError interface {
      	error
      	StatusCode() int
      }

      type declined struct{}

      func (declined) Error() string   { return "card declined" }
      func (declined) StatusCode() int { return http.StatusPaymentRequired }

      func status(err error) int {
      	if se, ok := errors.AsType[statusError](err); ok {
      		return se.StatusCode()
      	}
      	if errors.Is(err, ErrNotFound) {
      		return http.StatusNotFound
      	}
      	return http.StatusInternalServerError
      }

      func main() {
      	e1 := fmt.Errorf("store: get %q: %w", "42", ErrNotFound)
      	fmt.Println(e1 == ErrNotFound, errors.Is(e1, ErrNotFound))

      	e2 := fmt.Errorf("checkout: %w", declined{})
      	e3 := fmt.Errorf("checkout: %v", declined{})
      	e4 := errors.Join(errors.New("audit log full"), e1)
      	for _, err := range []error{e1, e2, e3, e4} {
      		fmt.Println(status(err), err)
      	}
      }
    answer: "false true\n404 store: get \"42\": order not found\n402 checkout: card declined\n500 checkout: card declined\n404 audit log full\nstore: get \"42\": order not found"
    explanation: "e1 enveloppe ErrNotFound : == compare la valeur extérieure et échoue, errors.Is parcourt la chaîne. e2 enveloppe declined avec %w : AsType le trouve, 402. e3 utilise %v : le message est le même, mais la chaîne est coupée, plus rien ne porte StatusCode, donc 500. e4 réunit deux erreurs ; Is et AsType parcourent l'arbre et trouvent ErrNotFound dans la seconde. Le message d'un errors.Join met une erreur par ligne. Vérifié avec Go 1.27."
    concept: gob-ch01-status-from-error
  - id: c2
    type: single
    prompt: "Une requête SQL échoue avec `pq: password authentication failed for user \"comptoir\"`, enveloppée en `saving order 12: …`. Que doit contenir la réponse au client ?"
    choices:
      - "Le message complet, pour que le client puisse le signaler"
      - "Un problem+json 500 avec le titre « Internal Server Error », sans detail ; le message complet va dans le journal, avec l'identifiant de requête"
      - "Seulement « saving order 12 »"
      - "Un 400, puisque la requête n'a pas abouti"
    answer: 1
    explanation: "Le message d'une erreur interne révèle la base utilisée, des noms d'utilisateurs, des chemins de fichiers. La RFC 9457 dit que detail doit aider le client à corriger le problème, « rather than giving debugging information ». Le client garde de quoi signaler l'erreur : l'identifiant de requête de la leçon 2."
    concept: gob-ch01-no-leak
  - id: c3
    type: single
    prompt: "Un handler d'export écrit 200 lignes de CSV, puis la lecture de la base échoue, et il renvoie l'erreur. Que doit faire l'adaptateur ?"
    choices:
      - "Écrire un problem+json 500"
      - "Appeler w.WriteHeader(500)"
      - "Seulement journaliser l'erreur : le statut 200 et le début du corps sont partis, toute écriture abîmerait le fichier"
      - "Paniquer"
    answer: 2
    explanation: "Après le premier Write, le statut est figé : un WriteHeader serait ignoré (avec une ligne « superfluous »), et le JSON serait collé au CSV. Le client verra un fichier tronqué ; pour le prévenir, il faudrait annoncer la taille (Content-Length) ou couper la connexion avec panic(http.ErrAbortHandler)."
    concept: gob-ch01-error-after-write
  - id: c4
    type: multiple
    prompt: "Lesquels de ces champs d'un problem+json respectent la RFC 9457 pour une commande introuvable ?"
    choices:
      - "\"type\": \"about:blank\""
      - "\"title\": \"Not Found\""
      - "\"status\": 200, avec une réponse HTTP 404"
      - "\"detail\": \"order 42 not found\""
    answer: [0, 1, 3]
    explanation: "Avec le type about:blank, le titre devrait être le texte du statut HTTP. Le champ status n'est qu'indicatif, mais la RFC impose qu'il soit identique au statut de la réponse : « Generators MUST use the same status code in the actual HTTP response »."
    concept: gob-ch01-problem-json
---

## Quarante http.Error, quarante formats

Comptoir a grandi. Ses handlers contiennent quarante appels à `http.Error`, et chacun a ses habitudes : certains renvoient du texte, d'autres du JSON fait main ; certains répondent 404 pour une commande introuvable, d'autres 400 ; trois envoient `err.Error()` tel quel, et l'un d'eux a montré à un client le mot de passe de la base de données dans un message d'erreur PostgreSQL. Le front ne peut pas afficher les erreurs de façon cohérente, et chaque nouvelle route reproduit les mêmes défauts.

Le remède est un principe : **un handler renvoie son erreur ; un seul endroit la traduit en HTTP**. C'est ce que font tous les frameworks, de Spring (`@ExceptionHandler`) à Laravel Go (`web.Fail`). Cette leçon le construit sur `net/http`.

## Des handlers qui renvoient une error

`http.Handler` ne renvoie rien. On définit donc une forme de handler qui peut échouer, et un adaptateur :

```go
type HandlerFunc func(http.ResponseWriter, *http.Request) error

func Handle(log *slog.Logger, h HandlerFunc) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := h(w, r); err != nil {
			writeError(w, r, log, err) // le seul endroit qui décide
		}
	})
}
```

Le handler devient plus court et ne peut plus oublier un `return` après une réponse d'erreur :

```go
func (a *API) showOrder(w http.ResponseWriter, r *http.Request) error {
	o, err := a.store.Get(r.Context(), r.PathValue("id"))
	if err != nil {
		return fmt.Errorf("show order: %w", err)
	}
	return writeJSON(w, http.StatusOK, o)
}
```

## Le statut vient de l'erreur

L'adaptateur doit trouver le bon statut sans connaître toutes les erreurs de l'application. La solution : laisser l'erreur le dire. Une erreur qui a une méthode `StatusCode() int` choisit son statut :

```go
type Error struct {
	Status int
	Msg    string // message public
	Err    error  // cause, pour les journaux
}

func (e *Error) Error() string   { … }
func (e *Error) Unwrap() error   { return e.Err }
func (e *Error) StatusCode() int { return e.Status }
```

Mais l'erreur qui arrive dans l'adaptateur est rarement celle-là : elle a été **enveloppée** par `fmt.Errorf("…: %w", err)` à chaque couche. Il faut donc chercher dans la chaîne, avec les outils du paquet `errors` :

- `errors.Is(err, ErrNotFound)` pour une erreur sentinelle ;
- `errors.As(err, &target)`, ou depuis Go 1.26 `errors.AsType[T](err)`, pour une erreur d'un type ou d'une interface.

```go
type statusError interface {
	error
	StatusCode() int
}

if se, ok := errors.AsType[statusError](err); ok {
	status = se.StatusCode()
}
```

::checkpoint{id="c1"}

Deux pièges ressortent de cet exemple. `err == ErrNotFound` et `err.(*Error)` ne regardent que l'erreur extérieure : ils ratent toute erreur enveloppée. Et `%v` au lieu de `%w` dans `fmt.Errorf` **coupe la chaîne** : le message est identique, mais `Is` et `As` ne trouvent plus rien.

## Le format : RFC 9457

Pour les API, il existe un format d'erreur normalisé, les *problem details* de la RFC 9457 (qui remplace la RFC 7807). Le corps est un objet JSON servi avec `Content-Type: application/problem+json` :

```json
{
  "type": "about:blank",
  "title": "Not Found",
  "status": 404,
  "detail": "order 42 not found",
  "instance": "/orders/42"
}
```

| Champ | Rôle |
|---|---|
| `type` | URI qui identifie le type de problème ; `about:blank` (la valeur par défaut) veut dire « rien de plus que le statut HTTP » |
| `title` | résumé du type ; avec `about:blank`, le texte du statut (« Not Found ») |
| `status` | le statut, qui doit être celui de la réponse HTTP |
| `detail` | explication propre à cette occurrence, pour aider le client à corriger |
| `instance` | URI de cette occurrence ; ici, le chemin de la requête |

Une API peut ajouter ses propres champs, comme la liste des erreurs de validation par champ (module 06). En Go, `http.StatusText(status)` donne le titre.

::checkpoint{id="c4"}

## Ce que le client ne doit pas voir

Le contexte ajouté à chaque couche (`saving order 12 for user 7: …`) est précieux dans un journal et dangereux dans une réponse. La règle :

- **4xx** (erreur du client) : le `detail` est le message **public** de l'erreur qui a choisi le statut (ici, `Msg`), jamais le contexte qui l'enveloppe, jamais sa cause.
- **5xx** (erreur du serveur) : aucun `detail`. Le titre générique suffit au client ; l'erreur complète part dans le journal, en `ERROR`, avec la méthode, le chemin et l'identifiant de requête que le client pourra citer.

::checkpoint{id="c2"}

## Quand la réponse a déjà commencé

Un handler peut renvoyer une erreur **après** avoir écrit : un export qui échoue au milieu, un flux interrompu. À ce moment, le statut est parti. Écrire un problem+json ajouterait du JSON au milieu du CSV, et le `WriteHeader(500)` serait ignoré avec une ligne `superfluous response.WriteHeader call`.

L'adaptateur doit donc **savoir** si le handler a écrit. Il lui passe une enveloppe de `ResponseWriter` qui le note, avec `Unwrap` pour ne pas casser `Flush` :

```go
type trackingWriter struct {
	http.ResponseWriter
	started bool
}

func (t *trackingWriter) WriteHeader(code int)       { t.started = true; t.ResponseWriter.WriteHeader(code) }
func (t *trackingWriter) Write(b []byte) (int, error) { t.started = true; return t.ResponseWriter.Write(b) }
func (t *trackingWriter) Unwrap() http.ResponseWriter { return t.ResponseWriter }
```

Si `started` est vrai, l'adaptateur journalise seulement.

::checkpoint{id="c3"}

Le débogage de cette leçon montre ce qui arrive quand une enveloppe de `ResponseWriter` est mal écrite : un statut avalé, un flux qui ne coule plus, et des métriques fausses.

> **Si tu viens de Java/Groovy :** c'est le rôle de `@ControllerAdvice` et `@ExceptionHandler` dans Spring MVC, ou du `HandlerExceptionResolver`. Spring a aussi `@ResponseStatus` sur une exception, l'équivalent de la méthode `StatusCode()`, et renvoie la RFC 9457 avec `ProblemDetail` et `ErrorResponseException` (`spring.mvc.problemdetails.enabled=true` dans Spring Boot). La différence : en Java, l'exception remonte seule jusqu'au résolveur ; en Go, l'erreur est une valeur que chaque couche renvoie explicitement et enrichit avec `%w`. Et la comparaison `errors.Is` remplace le `catch (OrderNotFoundException e)`, en traversant les enveloppes comme `getCause()`.

> **Dans Laravel Go :** les handlers renvoient `web.Fail(err)`, et le framework fait la traduction : « Unless the error chooses a status code, Laravel responds with 500 Internal Server Error. » L'erreur choisit son statut exactement comme ici : « To associate an HTTP status code with an error, such as 402 Payment Required for a declined card, give the error a StatusCode method. » Le contexte ajouté avec `%w` garde le statut et reste privé : « a response shows only the message of the error that chose the status, so you can safely include IDs or tenant names. » Pour une erreur de bibliothèque, `web.Error{Status, Err}` joue le rôle de notre `*Error`. Seule différence de format : Laravel Go répond `{"message": "Not Found"}` en JSON, pas en problem+json. Source : [Error Handling](https://laravel.com/go/docs/errors). Documentation 0.x consultée le 3 décembre 2026.

## Pièges fréquents

- **`err == ErrNotFound`** ou **`err.(*MyError)`** sur une erreur enveloppée.
- **`%v` au lieu de `%w`** dans `fmt.Errorf` : la chaîne est coupée.
- **`http.Error(w, err.Error(), 500)`** : le message interne part chez le client.
- **Un champ `status` différent du statut de la réponse.**
- **Écrire une réponse d'erreur après le début de la réponse.**
- **Une enveloppe de suivi sans `Unwrap`.**

## À retenir

- `func(w, r) error` et un adaptateur : une seule traduction en HTTP.
- Le statut vient de l'erreur (`StatusCode()`, `errors.AsType`, `errors.Is`), même enveloppée.
- problem+json : `type`, `title`, `status`, `detail`, `instance`.
- 4xx : message public. 5xx : message générique, erreur complète dans le journal.
- Réponse commencée : journaliser seulement.

## Pour aller plus loin

- [RFC 9457, Problem Details for HTTP APIs](https://www.rfc-editor.org/rfc/rfc9457)
- [Le paquet errors](https://pkg.go.dev/errors)
- [Working with Errors in Go 1.13, sur le blog Go](https://go.dev/blog/go1.13-errors)

> **Source :** documentation 0.x de Laravel Go, page Error Handling ; RFC 9457 ; documentation de Go 1.27, paquet `errors`.
