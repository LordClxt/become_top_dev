---
id: go-ch08-l03
title: "Interroger l'arbre : errors.Is, errors.As et AsType"
source: { chapter: 9, pages: "238-242" }
duration_min: 50
concepts:
  - id: go-errors-is
    label: "errors.Is(err, target) cherche dans l'arbre une erreur égale à target (==, si son type est comparable) ou dont la méthode Is(target) renvoie true ; on l'utilise pour une valeur précise, comme une sentinelle"
  - id: go-custom-is
    label: "Une méthode Is(target error) bool permet de comparer un type non comparable ou de reconnaître une famille d'erreurs (même ressource, quel que soit le code)"
  - id: go-errors-as
    label: "errors.As(err, &target) cherche une erreur d'un type donné et la range dans target ; target est un pointeur vers une variable du type cherché (attention : *T et T sont deux types différents) ou vers une interface"
  - id: go-errors-astype
    label: "errors.AsType[E](err), depuis Go 1.26, fait la même recherche sans pointeur ni réflexion : le type est vérifié à la compilation et l'appel est plusieurs fois plus rapide"
  - id: go-defer-wrap
    label: "Avec des valeurs de retour nommées, un defer peut envelopper toutes les erreurs d'une fonction avec le même contexte, à condition de tester err != nil"
glossary:
  - term: "errors.Is"
    definition: "Cherche une valeur d'erreur précise dans l'arbre (« est-ce un timeout ? »)."
  - term: "errors.As / AsType"
    definition: "Cherche une erreur d'un type précis dans l'arbre et la renvoie, pour lire ses champs (« quelle ligne ? »)."
visuals: []
labs: [go-ch08-l03-lab-http-status]
xp: 50
checkpoints:
  - id: c1
    type: code-output
    prompt: "Le type ValidationError a une méthode Error à récepteur valeur, mais le code en renvoie un pointeur. Qu'affiche le programme ?"
    code: |
      package main

      import (
      	"errors"
      	"fmt"
      )

      type ValidationError struct{ Field string }

      func (v ValidationError) Error() string { return v.Field + ": invalid" }

      func validate() error { return &ValidationError{Field: "email"} }

      func main() {
      	err := fmt.Errorf("import: %w", validate())
      	var ve ValidationError
      	var vp *ValidationError
      	fmt.Println(errors.As(err, &ve), errors.As(err, &vp))
      }
    answer: "false true"
    explanation: "L'arbre contient un *ValidationError. errors.As cherche une erreur assignable au type de la variable : ValidationError et *ValidationError sont deux types différents. Seul &vp trouve l'erreur."
    concept: go-errors-as
  - id: c2
    type: code-output
    prompt: "Une méthode Is qui reconnaît une famille d'erreurs (exemple du livre). Qu'affiche le programme ?"
    code: |
      package main

      import (
      	"errors"
      	"fmt"
      )

      type ResourceErr struct {
      	Resource string
      	Code     int
      }

      func (re ResourceErr) Error() string { return fmt.Sprintf("%s: %d", re.Resource, re.Code) }

      func (re ResourceErr) Is(target error) bool {
      	other, ok := target.(ResourceErr)
      	if !ok {
      		return false
      	}
      	sameResource := other.Resource == "" || other.Resource == re.Resource
      	sameCode := other.Code == 0 || other.Code == re.Code
      	return sameResource && sameCode
      }

      func main() {
      	err := fmt.Errorf("load: %w", ResourceErr{"Database", 503})
      	fmt.Println(
      		errors.Is(err, ResourceErr{Resource: "Database"}),
      		errors.Is(err, ResourceErr{Code: 503}),
      		errors.Is(err, ResourceErr{"Cache", 503}),
      	)
      }
    answer: "true true false"
    explanation: "Un champ vide dans la cible veut dire « peu importe ». La méthode Is de l'erreur est appelée sur chaque nœud de l'arbre : la première cible correspond par ressource, la deuxième par code, la troisième a une ressource différente."
    concept: go-custom-is
  - id: c3
    type: code-output
    prompt: "Un defer qui enveloppe l'erreur, sans test. Qu'affiche le programme ?"
    code: |
      package main

      import "fmt"

      func Save() (_ string, err error) {
      	defer func() {
      		err = fmt.Errorf("in Save: %w", err)
      	}()
      	return "done", nil
      }

      func main() {
      	s, err := Save()
      	fmt.Println(s, err != nil)
      	fmt.Println(err)
      }
    answer: |
      done true
      in Save: %!w(<nil>)
    explanation: "Le defer s'exécute aussi en cas de succès : il remplace le nil par une nouvelle erreur, que l'appelant voit comme un échec. Il faut envelopper seulement si err != nil."
    concept: go-defer-wrap
  - id: c4
    type: single
    prompt: "Un serveur HTTP veut choisir le statut de la réponse à partir de n'importe quelle erreur qui a une méthode `StatusCode() int`, même enveloppée dans du contexte. Que faire ?"
    choices:
      - "Un type switch sur err"
      - "errors.Is(err, StatusCoder)"
      - "Déclarer `var sc interface{ StatusCode() int }` et appeler errors.As(err, &sc)"
      - "Lire le code dans le message avec strconv.Atoi"
    answer: 2
    explanation: "errors.As accepte un pointeur vers une interface : il trouve la première erreur de l'arbre qui a la méthode, quel que soit son type. Un type switch ne regarde que l'erreur du dessus, et errors.Is compare des valeurs."
    concept: go-errors-as
---

## Pourquoi c'est important

À la leçon précédente, Relay a appris à envelopper ses erreurs. Mais le code qui les traite date d'avant :

```go
if err == ErrTimeout { /* relancer */ }
if se, ok := err.(*SyntaxError); ok { /* surligner se.Line */ }
```

Depuis que chaque niveau ajoute son contexte, aucune de ces deux conditions n'est plus jamais vraie : l'erreur du dessus est un `*fmt.wrapError`, et le timeout ou l'erreur de syntaxe sont **dedans**. Les relances automatiques ont cessé, les lignes ne sont plus surlignées, et rien ne l'a signalé.

`==` et les assertions de type ne regardent que le haut de l'arbre. Pour chercher dedans, Go fournit `errors.Is`, `errors.As` et, depuis Go 1.26, `errors.AsType`.

## errors.Is : chercher une valeur

```go
if errors.Is(err, ErrTimeout) {
	// relancer
}
```

`errors.Is` parcourt l'arbre et renvoie `true` dès qu'un nœud est **égal** à la cible. C'est l'outil pour les sentinelles : `io.EOF`, `fs.ErrNotExist`, `context.DeadlineExceeded`, les tiennes.

### Une méthode Is pour comparer autrement

Par défaut, l'égalité est `==`. Deux cas demandent mieux :

- ton type d'erreur **n'est pas comparable** (il contient une slice) : `errors.Is` ne panique pas, mais ne le trouvera jamais par `==` ;
- tu veux reconnaître une **famille** d'erreurs : toutes les erreurs de la base, quel que soit leur code.

Dans les deux cas, ajoute une méthode `Is(target error) bool` à ton type : `errors.Is` l'appelle sur chaque nœud.

::checkpoint{id="c2"}

## errors.As : chercher un type

Pour lire les **champs** d'une erreur (la ligne d'un `*SyntaxError`, le statut d'une erreur HTTP), il faut la récupérer avec son type. On déclare une variable du type cherché, et on passe **son adresse** :

```go
var se *SyntaxError
if errors.As(err, &se) {
	highlight(se.Line)
}
```

Si une erreur de l'arbre est assignable au type de `se`, `errors.As` la range dans `se` et renvoie `true`.

Deux pièges :

- **le type exact compte** : si le code renvoie des `*SyntaxError`, une variable `SyntaxError` (sans étoile) ne trouvera rien. D'où la règle de la leçon 1 : un seul style, des pointeurs partout ;
- **la cible doit être un pointeur** vers un type d'erreur ou vers une interface, sinon `errors.As` panique (`errors: target must be a non-nil pointer`). `go vet`, lancé automatiquement par `go test`, le détecte avant.

::checkpoint{id="c1"}

### Chercher un comportement

La cible peut être un pointeur vers une **interface**. `errors.As` trouve alors la première erreur qui a les méthodes voulues, quel que soit son type :

```go
var sc interface{ StatusCode() int }
if errors.As(err, &sc) {
	status = sc.StatusCode()
}
```

::checkpoint{id="c4"}

## errors.AsType : la version générique

Depuis Go 1.26, `errors.AsType` fait la même recherche avec un paramètre de type (module 7) :

```go
if se, ok := errors.AsType[*SyntaxError](err); ok {
	highlight(se.Line)
}
```

Pas de variable à déclarer avant, pas de pointeur à passer, et le type est vérifié **à la compilation** : `errors.AsType[SyntaxError]` est refusé si `SyntaxError` (sans étoile) n'est pas une erreur. C'est la forme à préférer dans du code neuf ; `errors.As` reste utile pour chercher une interface déclarée sur place, comme ci-dessus.

La règle du livre reste valable pour les deux : **`errors.Is` pour une valeur précise, `errors.As` (ou `AsType`) pour un type.**

## Envelopper avec defer

Quand une fonction ajoute le même contexte à toutes ses erreurs, on peut le faire une seule fois avec `defer`, grâce aux valeurs de retour **nommées** (module 4) :

```go
func DoSomeThings(id int) (_ string, err error) {
	defer func() {
		if err != nil {
			err = fmt.Errorf("do things %d: %w", id, err)
		}
	}()
	// … chaque return err est enveloppé à la sortie
}
```

Le test `if err != nil` est indispensable : le `defer` s'exécute aussi en cas de succès.

::checkpoint{id="c3"}

> **Sous le capot :** dans le code de Go 1.27 (`errors/wrap.go`), `errors.As` vérifie la cible avec `reflectlite` (pointeur non nil vers une interface ou un type d'erreur, sinon panique), puis, à chaque nœud, teste `reflectlite.TypeOf(err).AssignableTo(targetType)` et copie l'erreur avec `targetVal.Elem().Set(…)`. `errors.AsType` remplace tout cela par une simple assertion de type, `err.(E)`. La différence se mesure : dans le bac à sable du cours, chercher un `*NotFound` trois niveaux plus bas prend 78 ns et 1 allocation avec `errors.As`, 12 ns et 0 allocation avec `errors.AsType`. Autre outil vérifié : `go vet` signale une cible qui n'est pas un pointeur, et, depuis Go 1.27, un `%w` qui reçoit un `*T` alors que c'est `T` qui a la méthode `Error` (« %w wants operand of error type VE, not pointer type *VE (defeats errors.Is) »).

> **Si tu viens de Java/Groovy :** `errors.As` et `AsType` jouent le rôle de `catch (SyntaxException e)`, sauf qu'ils regardent aussi toutes les causes, pas seulement l'exception du dessus. `errors.Is` n'a pas d'équivalent direct en Java, où l'on compare rarement des instances d'exception ; la sentinelle Go est plus proche d'une constante. Et la méthode `Is` personnalisée ressemble à un `equals()` que seule la recherche d'erreur utilise.

> **Dans Laravel Go :** la documentation utilise `errors.AsType[*billing.DeclinedError](err)` pour lire la raison d'un refus de paiement, et précise que `errors.Is` et `errors.As` « look through every error wrapped around the error they're looking for ». Pour le statut HTTP, elle applique exactement la recherche par comportement : une erreur avec une méthode `StatusCode()` choisit le statut de la réponse, même enveloppée dans du contexte. Une sentinelle qui a besoin d'un statut ne peut pas être créée avec `errors.New` (pas de méthode à ajouter) : la documentation en fait une valeur d'un type non exporté, `var ErrBelowMinimum = belowMinimum{}`. Et pour l'erreur d'une bibliothèque, à laquelle on ne peut pas ajouter de méthode, on l'enveloppe dans un `&web.Error{Status: http.StatusServiceUnavailable, Err: err}` ([Error Handling](https://laravel.com/go/docs/errors)). Documentation 0.x consultée le 3 décembre 2026.

## Pièges fréquents

- **`err == ErrX` ou `err.(*T)` sur une erreur enveloppée** : toujours faux. Utilise `errors.Is` et `errors.As`.
- **`T` au lieu de `*T` dans `errors.As`** : pas de correspondance, sans aucun message.
- **Passer la variable au lieu de son adresse** : panique (et alerte de `go vet`).
- **Un defer qui enveloppe sans tester `err != nil`** : chaque succès devient un échec.
- **Une méthode `Is` qui compare tout** : elle doit renvoyer `false` pour une cible d'un autre type.

## À retenir

- `errors.Is` cherche une valeur, `errors.As` et `errors.AsType` cherchent un type.
- `errors.As` prend l'adresse d'une variable du type exact, ou d'une interface.
- Préfère `errors.AsType[*T](err)` dans du code neuf.
- Une méthode `Is` compare un type non comparable ou une famille d'erreurs.
- Un defer peut envelopper toutes les erreurs d'une fonction, si `err != nil`.

## Pour aller plus loin

- [La documentation de errors.Is, As et AsType](https://pkg.go.dev/errors)
- [Le blog Go : Working with Errors in Go 1.13](https://go.dev/blog/go1.13-errors)
- [Les notes de version de Go 1.26](https://go.dev/doc/go1.26)

> **Source :** *Learning Go*, 2e éd., chapitre 9, pages 238 à 242.
