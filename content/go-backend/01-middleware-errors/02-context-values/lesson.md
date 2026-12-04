---
id: gob-ch01-l02
title: "Les valeurs du contexte : l'identifiant de requête et ses limites"
source: { book: go-docs, chapter: 5, pages: "#WithValue", url: "https://pkg.go.dev/context#WithValue" }
duration_min: 35
concepts:
  - id: gob-ch01-context-keys
    label: "Une clé de contexte a un type non exporté (type ctxKey struct{}) ; le paquet qui la possède fournit WithX et FromContext, avec une assertion à deux valeurs. Une clé chaîne peut être lue ou écrasée par n'importe quel autre paquet"
  - id: gob-ch01-with-context
    label: "r.WithContext renvoie une copie de la requête : la valeur ajoutée n'est visible que par les couches plus profondes, jamais par les middlewares extérieurs ni par la requête d'origine"
  - id: gob-ch01-request-id
    label: "Un identifiant de requête est repris de X-Request-Id s'il est sûr, créé sinon, renvoyé au client et mis dans le contexte pour relier toutes les lignes de journal d'une requête"
  - id: gob-ch01-slog-context
    label: "Les handlers slog fournis par Go ignorent le contexte ; pour qu'InfoContext ajoute request_id, il faut envelopper le slog.Handler, en gardant l'enveloppe dans WithAttrs et WithGroup"
  - id: gob-ch01-context-misuse
    label: "Le contexte porte des données propres à la requête (identifiant, utilisateur authentifié, traces), pas des dépendances (base, configuration) ni des paramètres facultatifs : la signature d'une fonction ne montre pas ce qu'elle y lit"
glossary:
  - term: "valeur de contexte"
    definition: "Donnée attachée à un context.Context par context.WithValue, lisible par tout code qui reçoit ce contexte ou un contexte dérivé."
  - term: "identifiant de requête"
    definition: "Chaîne unique attribuée à une requête, renvoyée au client et écrite dans chaque ligne de journal, pour retrouver tout ce qui la concerne."
  - term: "slog.Handler"
    definition: "L'interface qui reçoit les enregistrements de log/slog et les écrit (texte, JSON…). On l'enveloppe pour ajouter des attributs ou filtrer."
visuals: []
labs: [gob-ch01-l02-lab-request-id]
xp: 50
checkpoints:
  - id: c1
    type: code-output
    prompt: "Deux paquets rangent chacun un utilisateur dans le contexte. Qu'affiche le programme ?"
    code: |
      package main

      import (
      	"context"
      	"fmt"
      )

      type ctxKey string
      type userKey struct{}

      func main() {
      	ctx := context.WithValue(context.Background(), "user", "ada")
      	ctx = context.WithValue(ctx, "user", "bob")
      	fmt.Println(ctx.Value("user"))

      	ctx = context.WithValue(ctx, ctxKey("user"), "eve")
      	fmt.Println(ctx.Value("user"), ctx.Value(ctxKey("user")))

      	ctx = context.WithValue(ctx, userKey{}, 42)
      	name, ok := ctx.Value(userKey{}).(string)
      	fmt.Printf("%q %v\n", name, ok)
      }
    answer: "bob\nbob eve\n\"\" false"
    explanation: "Deux paquets qui utilisent la même clé chaîne \"user\" s'écrasent : le plus récent gagne. Une clé d'un type déclaré (ctxKey, userKey) ne se confond avec aucune autre, même de même valeur : ctxKey(\"user\") et \"user\" sont deux clés. L'assertion à deux valeurs renvoie la valeur zéro et false au lieu de paniquer quand le type ne correspond pas. Vérifié avec Go 1.27 ; go vet ne signale pas la clé chaîne."
    concept: gob-ch01-context-keys
  - id: c2
    type: code-output
    prompt: "Le middleware user ajoute une valeur au contexte. Qui la voit ? Qu'affiche le programme ?"
    code: |
      package main

      import (
      	"context"
      	"fmt"
      	"net/http"
      	"net/http/httptest"
      )

      type userKey struct{}

      func user(next http.Handler) http.Handler {
      	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
      		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), userKey{}, "ada")))
      		fmt.Println("user, après next :", r.Context().Value(userKey{}))
      	})
      }

      func logger(next http.Handler) http.Handler {
      	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
      		next.ServeHTTP(w, r)
      		fmt.Println("logger, après next :", r.Context().Value(userKey{}))
      	})
      }

      func main() {
      	h := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
      		fmt.Println("handler :", r.Context().Value(userKey{}))
      	})
      	app := logger(user(h))
      	app.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", "/", nil))
      }
    answer: "handler : ada\nuser, après next : <nil>\nlogger, après next : <nil>"
    explanation: "r.WithContext ne modifie pas r : il renvoie une copie qui porte le nouveau contexte. Seuls ceux qui reçoivent cette copie (ici le handler) voient la valeur. Le middleware user lui-même, après next, tient toujours l'ancienne requête, et logger aussi. Pour qu'un middleware extérieur connaisse l'utilisateur, il faut un autre canal : par exemple un pointeur placé dans le contexte avant next, que la couche intérieure remplit. Vérifié avec Go 1.27."
    concept: gob-ch01-with-context
  - id: c3
    type: single
    prompt: "Avec `slog.New(slog.NewJSONHandler(os.Stdout, nil))`, un handler écrit `log.InfoContext(r.Context(), \"commande créée\")`. Le contexte porte un identifiant de requête. Apparaît-il dans la ligne ?"
    choices:
      - "Oui, InfoContext lit toutes les valeurs du contexte"
      - "Non : les handlers JSON et texte de slog ignorent le contexte ; il faut un slog.Handler qui l'y lit"
      - "Oui, si la clé de contexte s'appelle request_id"
      - "Non, InfoContext n'existe pas"
    answer: 1
    explanation: "InfoContext transmet le contexte au slog.Handler, mais les handlers fournis par Go n'en font rien : la documentation dit que le contexte n'est présent que pour donner accès à ses valeurs. Dans notre essai, la ligne ne contenait que le message et les attributs passés. C'est le rôle de l'enveloppe écrite dans le lab."
    concept: gob-ch01-slog-context
  - id: c4
    type: multiple
    prompt: "Lesquelles de ces données ont leur place dans le contexte d'une requête ?"
    choices:
      - "L'identifiant de la requête"
      - "L'utilisateur authentifié par un middleware"
      - "Le *sql.DB de l'application"
      - "Un paramètre facultatif « inclure les articles annulés » d'une fonction de recherche"
    answer: [0, 1]
    explanation: "La documentation de context.WithValue le dit : « Use context Values only for request-scoped data that transits processes and APIs, not for passing optional parameters to functions. » La base de données est une dépendance de l'application : elle se passe au constructeur du handler. Un paramètre facultatif se passe en argument, où la signature le montre."
    concept: gob-ch01-context-misuse
---

## Retrouver une requête dans dix mille lignes

Une cliente écrit au support : « Ma commande a échoué ce matin vers 10 h 12. » Entre 10 h 11 et 10 h 13, Comptoir a écrit dix mille lignes de journal, celles de quatre cents requêtes mêlées. Laquelle était la sienne ? Quelle requête SQL a échoué pour elle ?

La réponse courante : donner à chaque requête un **identifiant**, l'écrire dans chacune de ses lignes de journal, et le renvoyer au client dans un en-tête. La cliente (ou le front) le transmet au support, qui filtre le journal. Pour qu'une fonction profonde, comme le dépôt de commandes, connaisse cet identifiant sans qu'on l'ajoute à toutes les signatures, Go a un mécanisme : les **valeurs du contexte**. Cette leçon montre comment s'en servir sans les transformer en variables globales cachées.

## WithValue et Value

Le contexte que tu passes déjà pour l'annulation (`r.Context()`, module 00) peut aussi porter des valeurs :

```go
ctx = context.WithValue(ctx, key, value) // nouveau contexte, dérivé
v := ctx.Value(key)                       // any, nil si absent
```

`WithValue` ne modifie rien : il renvoie un nouveau contexte qui pointe vers son parent. `Value` remonte la chaîne des parents jusqu'à trouver la clé. Tout est en lecture seule, donc sûr entre goroutines.

## Une clé que personne d'autre ne peut toucher

La clé est le point délicat. La documentation de `WithValue` est formelle : « The provided key must be comparable and should not be of type string or any other built-in type to avoid collisions between packages using context. »

::checkpoint{id="c1"}

Le modèle à suivre, dans le paquet qui possède la valeur :

```go
package reqid

type ctxKey struct{} // non exporté : aucun autre paquet ne peut créer cette clé

func WithID(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, ctxKey{}, id)
}

func FromContext(ctx context.Context) (string, bool) {
	id, ok := ctx.Value(ctxKey{}).(string)
	return id, ok
}
```

Le type de clé non exporté garantit que seul `reqid` lit et écrit cette valeur. `struct{}` n'occupe aucune mémoire, et le placer dans un `any` n'alloue pas. L'assertion à deux valeurs, `.(string)` avec `ok`, ne panique pas quand la valeur est absente.

## Une copie, pas une modification

Un middleware transmet la valeur avec `r.WithContext(ctx)`, qui renvoie une **copie superficielle** de la requête portant le nouveau contexte :

```go
next.ServeHTTP(w, r.WithContext(reqid.WithID(r.Context(), id)))
```

Écrire `r.WithContext(ctx)` sans utiliser le résultat ne fait rien. Et la copie ne circule que vers l'intérieur de l'oignon :

::checkpoint{id="c2"}

C'est voulu : une requête ne change pas sous les pieds de ceux qui la tiennent. Mais un journal d'accès placé à l'extérieur ne voit pas l'utilisateur ajouté par un middleware d'authentification plus profond. Deux solutions : placer l'identifiant de requête **tout à l'extérieur**, avant le journal ; ou, pour une information produite à l'intérieur, mettre dans le contexte, avant `next`, un pointeur vers une petite structure que les couches intérieures remplissent.

## L'identifiant de requête

Le middleware complet :

```go
func Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := r.Header.Get("X-Request-Id")
		if !valid(id) {
			id = newID() // 16 octets de crypto/rand, en hexadécimal
		}
		w.Header().Set("X-Request-Id", id) // avant next : présent sur toutes les réponses
		next.ServeHTTP(w, r.WithContext(WithID(r.Context(), id)))
	})
}
```

Quand un répartiteur de charge a déjà donné un identifiant à la requête, on le reprend : les journaux du répartiteur et ceux de l'application se relient. Mais l'en-tête vient du client, qui peut y mettre n'importe quoi : un texte de 10 Mo, un saut de ligne pour falsifier le journal, du HTML qui s'exécutera dans un outil de consultation des journaux. Valide-le strictement (longueur bornée, caractères sûrs) et remplace-le sinon.

## Faire écrire l'identifiant par slog

Reste à mettre l'identifiant dans chaque ligne de journal. `log/slog` a des fonctions qui prennent un contexte, `InfoContext`, `ErrorContext`… Mais les handlers fournis par Go ne lisent pas ce contexte :

::checkpoint{id="c3"}

La documentation de `slog.Handler` le précise pour `Handle` : le contexte « is present solely to provide Handlers access to the context's values ». À toi d'écrire le handler qui les lit. Il enveloppe le handler de sortie :

```go
func (h *Handler) Handle(ctx context.Context, rec slog.Record) error {
	if id, ok := FromContext(ctx); ok {
		rec = rec.Clone()
		rec.AddAttrs(slog.String("request_id", id))
	}
	return h.inner.Handle(ctx, rec)
}

func (h *Handler) WithAttrs(as []slog.Attr) slog.Handler {
	return &Handler{inner: h.inner.WithAttrs(as)} // garder l'enveloppe
}
```

Le piège classique est dans `WithAttrs` et `WithGroup` : `log.With("service", "comptoir")` appelle `WithAttrs`, et renvoyer `h.inner.WithAttrs(as)` tout court retire ton enveloppe. Toutes les lignes écrites avec ce journal perdent l'identifiant, sans erreur.

Une fois ce handler installé, la règle d'équipe est simple : on journalise toujours avec `…Context(ctx, …)` et le contexte de la requête.

## Ce que le contexte ne doit pas porter

Le contexte est tentant : une fonction profonde y trouve tout ce dont elle a besoin, sans changer sa signature. C'est justement le problème. Une fonction `PlaceOrder(ctx, cart)` qui va chercher la base de données dans `ctx` cache une dépendance : impossible de le voir en la lisant, impossible de la tester sans reconstruire le bon contexte, et une valeur oubliée devient une panique à l'exécution au lieu d'une erreur de compilation.

::checkpoint{id="c4"}

La règle :

- **Dans le contexte :** ce qui décrit la requête en cours et traverse les couches et les services (identifiant, utilisateur authentifié, informations de trace, échéance).
- **Dans les champs d'une structure ou les arguments :** les dépendances (`*sql.DB`, client HTTP, configuration, journal) et les options.

> **Si tu viens de Java/Groovy :** le contexte remplace les `ThreadLocal` que Spring utilise pour la requête courante (`RequestContextHolder`, `SecurityContextHolder`) et le MDC de SLF4J/Logback, où `MDC.put("requestId", id)` ajoute l'identifiant à toutes les lignes. En Go, une requête peut passer par plusieurs goroutines : rien n'est attaché au fil d'exécution, le contexte se passe explicitement en premier argument. C'est plus verbeux, mais une goroutine lancée par le handler garde l'identifiant si tu lui passes `ctx`, là où un `ThreadLocal` se perd dans un pool de fils. Et le conteneur d'injection de Spring n'a pas d'équivalent dans le contexte : les dépendances restent dans les constructeurs.

> **Dans Laravel Go :** la documentation donne exactement le modèle de cette leçon pour une valeur à soi : « Keep the context key private to one package, and give that package a function that reads the value, so no other package can overwrite the value or read it as the wrong type », avec `type contextKey struct{}` et un `FromContext` qui fait l'assertion à deux valeurs. Elle pose la même limite : « When only one function needs a value, pass the value as an argument, since a function's signature can't show what the function reads from the context. » ([Context](https://laravel.com/go/docs/context)). L'identifiant de requête est fourni : « Every response includes its request ID in the X-Request-Id header », et un identifiant reçu d'un répartiteur est conservé ; il apparaît dans les lignes écrites avec `slog.InfoContext` ([Logging](https://laravel.com/go/docs/logging)). Une différence : Laravel Go place aussi l'application dans le contexte, pour que `config.From(ctx)` ou `services.From(ctx)` fonctionnent ; c'est un choix de framework, qui évite de passer l'application partout. Documentation 0.x consultée le 3 décembre 2026.

## Pièges fréquents

- **Une clé de type `string`** : collision possible avec n'importe quel paquet.
- **`ctx.Value(k).(string)` sans `ok`** : panique quand la valeur manque.
- **Jeter le résultat de `r.WithContext`.**
- **Attendre qu'un middleware extérieur voie une valeur ajoutée plus profond.**
- **Reprendre `X-Request-Id` sans le valider.**
- **Un `slog.Handler` dont `WithAttrs` renvoie le handler intérieur.**
- **Ranger la base de données ou la configuration dans le contexte.**

## À retenir

- Clé de type non exporté, `WithX` et `FromContext` dans le paquet propriétaire.
- `WithValue` et `WithContext` créent des copies, visibles vers l'intérieur seulement.
- L'identifiant de requête : repris s'il est sûr, renvoyé au client, écrit par un `slog.Handler` qui lit le contexte.
- Le contexte porte la requête, pas les dépendances.

## Pour aller plus loin

- [context.WithValue](https://pkg.go.dev/context#WithValue)
- [Le guide d'écriture d'un handler slog](https://github.com/golang/example/blob/master/slog-handler-guide/README.md)
- [log/slog](https://pkg.go.dev/log/slog)

> **Source :** documentation de Go 1.27, paquets `context` et `log/slog` ; documentation 0.x de Laravel Go, pages Context et Logging.
