---
id: go-ch06-l05
title: "Interfaces et nil, assertions de type, type switch"
source: { chapter: 7, pages: "188-197" }
duration_min: 50
concepts:
  - id: go-interface-nil
    label: "Une interface est nil seulement si son type ET sa valeur sont nil ; une interface qui contient un pointeur nil typé n'est pas nil (le piège de l'erreur fantôme)"
  - id: go-interface-comparable
    label: "Deux interfaces sont égales si elles contiennent le même type concret et des valeurs égales ; comparer (ou utiliser comme clé de map) une interface qui contient une slice, une map ou une fonction panique"
  - id: go-empty-interface
    label: "any (interface{}) accepte n'importe quelle valeur, mais on ne peut rien en faire sans revenir au type concret ; à réserver aux données de forme inconnue"
  - id: go-type-assertion
    label: "v.(T) renvoie la valeur concrète si v contient un T et panique sinon ; la forme v, ok := i.(T) ne panique jamais"
  - id: go-type-switch
    label: "switch x := v.(type) choisit le premier case dont le type correspond ; x a le type du case ; un case interface attrape tous les types qui la satisfont, donc l'ordre des case compte"
  - id: go-optional-interface
    label: "Une fonction peut tester si une valeur satisfait aussi une interface plus riche (io.WriterTo, http.Flusher) pour aller plus vite ; un décorateur qui enveloppe la valeur masque ces interfaces optionnelles"
glossary:
  - term: "type dynamique"
    definition: "Le type concret de la valeur rangée dans une interface à un instant donné ; le type de la variable, lui, est le type de l'interface."
  - term: "assertion de type"
    definition: "Expression v.(T) qui récupère la valeur concrète de type T rangée dans l'interface v."
  - term: "type switch"
    definition: "switch v.(type) { case T1: … case T2: … } : un switch dont les case sont des types, testés dans l'ordre contre le type dynamique de v."
  - term: "interface optionnelle"
    definition: "Interface plus riche qu'une fonction teste par assertion de type, pour utiliser un chemin plus efficace quand la valeur la satisfait."
visuals: [go-ch06-interface-nil]
labs: [go-ch06-l05-lab-phantom-errors]
xp: 50
checkpoints:
  - id: c1
    type: code-output
    prompt: "Une fonction de validation qui renvoie un pointeur d'erreur, rangé dans un error. Qu'affiche le programme ?"
    code: |
      package main

      import "fmt"

      type ValidationError struct{ Field string }

      func (e *ValidationError) Error() string { return e.Field + " invalide" }

      func validate(name string) error {
      	var verr *ValidationError
      	if name == "" {
      		verr = &ValidationError{Field: "name"}
      	}
      	return verr
      }

      func main() {
      	err := validate("relay")
      	fmt.Println(err == nil, err != nil)
      	fmt.Printf("%T\n", err)
      }
    answer: "false true\n*main.ValidationError"
    explanation: "validate renvoie verr, un *ValidationError nil, converti en error au retour. L'interface contient alors un type (*ValidationError) et une valeur nil : elle n'est pas nil. Il fallait écrire return nil explicitement quand il n'y a pas d'erreur."
    concept: go-interface-nil
  - id: c2
    type: code-output
    prompt: "Un type switch sur des valeurs de types variés. Qu'affiche ce code ?"
    code: |
      describe := func(v any) string {
      	switch x := v.(type) {
      	case nil:
      		return "nil"
      	case int, int64:
      		return fmt.Sprintf("entier %v", x)
      	case string:
      		return "texte " + x
      	case fmt.Stringer:
      		return "stringer " + x.String()
      	default:
      		return fmt.Sprintf("autre %T", x)
      	}
      }
      for _, v := range []any{nil, 3, "go", time.Second, 2.5} {
      	fmt.Println(describe(v))
      }
    answer: "nil\nentier 3\ntexte go\nstringer 1s\nautre float64"
    explanation: "Dans case string, x est un string ; dans case int, int64 (plusieurs types), x garde le type any. time.Duration a une méthode String : il tombe dans case fmt.Stringer. 2.5 est un float64, attrapé par default."
    concept: go-type-switch
  - id: c3
    type: code-output
    prompt: "Un classement d'erreurs par type switch. Qu'affiche le programme ?"
    code: |
      package main

      import (
      	"errors"
      	"fmt"
      )

      type ValidationError struct{}

      func (ValidationError) Error() string { return "invalid" }

      func kind(err error) string {
      	switch err.(type) {
      	case nil:
      		return "ok"
      	case error:
      		return "interne"
      	case ValidationError:
      		return "validation"
      	}
      	return "?"
      }

      func main() {
      	fmt.Println(kind(nil), kind(ValidationError{}), kind(errors.New("db down")))
      }
    answer: "ok interne interne"
    explanation: "Les case sont testés dans l'ordre. Toute erreur non nil satisfait error : case error attrape aussi les ValidationError, et case ValidationError n'est jamais atteint. Le compilateur ne le signale pas. Les case les plus précis vont en premier."
    concept: go-type-switch
  - id: c4
    type: single
    prompt: "io.Copy(dst, src) appelle src.WriteTo(dst) quand src a cette méthode, ce qui évite une copie par tampon. Tu enveloppes src dans un CountingReader qui n'a que Read. Que se passe-t-il ?"
    choices:
      - "io.Copy utilise toujours WriteTo, à travers le décorateur"
      - "io.Copy ne trouve plus WriteTo : il retombe sur des appels à Read, c'est correct mais peut être plus lent"
      - "io.Copy panique"
      - "Le code ne compile plus"
    answer: 1
    explanation: "io.Copy fait une assertion src.(io.WriterTo) sur la valeur qu'il reçoit : le décorateur. Celui-ci n'a pas WriteTo, donc l'interface optionnelle est masquée. Le résultat reste juste, seul le chemin rapide est perdu."
    concept: go-optional-interface
---

## Pourquoi c'est important

Dans Relay, la route qui reçoit un job appelle `validate(job)` puis répond `422` si l'erreur n'est pas nil. Après un refactoring où `validate` est passé à un type d'erreur personnalisé, **tous** les jobs sont refusés, valides compris. Le log affiche `erreur de validation : <nil>`. Le développeur ajoute un `fmt.Println(err == nil)` : `false`. Il imprime `err` : `<nil>`.

Une valeur qui s'affiche `<nil>` et qui n'est pas égale à `nil` : c'est le piège le plus célèbre de Go, au point d'avoir [sa propre entrée dans la FAQ officielle](https://go.dev/doc/faq#nil_error). Pour le comprendre, il faut savoir ce que contient une interface.

## Une interface contient un type et une valeur

En leçon 4, tu as vu qu'une variable d'interface occupe deux mots. Concrètement, elle retient deux informations :

- le **type dynamique** : le type concret de la valeur rangée (`*ValidationError`, `*os.File`…) ;
- la **valeur** elle-même (ou un pointeur vers elle).

Une interface est `nil` **seulement si les deux sont vides**. Une variable `var err error` jamais affectée est nil. Mais si on y range un pointeur nil d'un type concret, le type est renseigné : l'interface n'est plus nil, même si la valeur à l'intérieur l'est.

::visual{id="go-ch06-interface-nil"}

::checkpoint{id="c1"}

La règle pratique : **une fonction qui renvoie `error` renvoie `nil` littéralement** quand tout va bien, jamais une variable d'un type d'erreur concret qui « vaut nil ». Et une fonction qui renvoie une erreur personnalisée déclare `error` comme type de retour, pas `*ValidationError`.

## Comparer des interfaces

Deux interfaces sont égales si elles contiennent **le même type dynamique et des valeurs égales**. Deux erreurs créées par deux appels à `errors.New("queue full")` ne sont donc pas égales : ce sont deux pointeurs différents, même si le texte est identique. C'est pour cela qu'on déclare une erreur de référence une seule fois, dans une variable de package (`var ErrQueueFull = errors.New("queue full")`), et qu'on compare toujours avec elle (module 8).

Attention à l'inverse : si le type dynamique n'est **pas comparable** (une slice, une map, une fonction), `==` compile, puisque les interfaces sont comparables, mais **panique** à l'exécution : `runtime error: comparing uncomparable type []int`. Même chose si une telle interface sert de clé de map : `hash of unhashable type []int`.

## any : accepter n'importe quoi

L'interface vide, `interface{}`, que Go appelle aussi `any`, ne demande aucune méthode : toute valeur la satisfait. On la voit là où la forme des données est inconnue à la compilation, comme dans `json.Unmarshal(data, &v)` avec `var v map[string]any`, ou dans les arguments de `fmt.Println(a ...any)`.

Le prix : à partir d'un `any`, on ne peut **rien faire** de la valeur sans revenir à son type concret. Évite `any` dans tes propres API : tu perds la vérification du compilateur. Quand plusieurs types partagent un comportement, une interface avec des méthodes vaut mieux ; quand le code est le même pour plusieurs types, ce sont les generics (module 7).

## Assertion de type : revenir au type concret

```go
var v any = 42
n := v.(int)        // 42
s, ok := v.(string) // "", false
t := v.(string)     // panique : interface conversion: interface {} is int, not string
```

`v.(T)` vérifie **à l'exécution** que le type dynamique de `v` est `T`. La forme à un résultat **panique** si ce n'est pas le cas ; la forme `x, ok := v.(T)` ne panique jamais et met `ok` à false. Utilise toujours la forme à deux résultats, sauf si une erreur de type est vraiment un bug impossible.

`T` peut aussi être une **interface** : `w, ok := v.(io.Writer)` demande « la valeur rangée a-t-elle aussi une méthode Write ? ».

## Le type switch : plusieurs types à tester

Quand il y a plusieurs types possibles, un **type switch** les teste dans l'ordre :

::checkpoint{id="c2"}

Trois règles :

1. Dans un `case` qui nomme **un seul** type, `x` a ce type. Dans un `case` qui en nomme plusieurs, ou dans `default`, `x` garde le type de l'interface.
2. `case nil` attrape une interface nil.
3. Le **premier** case qui correspond gagne. Un case **interface** (`error`, `fmt.Stringer`) attrape tous les types qui la satisfont : place les types les plus précis **avant**.

::checkpoint{id="c3"}

**Avec modération.** Un type switch sur des types que tu ne contrôles pas devient faux dès qu'un nouveau type apparaît. Si chaque type a un comportement propre, une **méthode** dans une interface est souvent mieux : chaque type l'implémente, et rien n'est oublié. Le type switch est à sa place quand l'ensemble des types est **fermé** (les nœuds d'un arbre d'expression, les messages d'un protocole) ou pour des cas particuliers d'optimisation.

## Les interfaces optionnelles

La bibliothèque standard utilise l'assertion de type pour **aller plus vite quand c'est possible**. `io.Copy(dst, src)` commence par :

```go
if wt, ok := src.(WriterTo); ok {
	return wt.WriteTo(dst)
}
if rf, ok := dst.(ReaderFrom); ok {
	return rf.ReadFrom(src)
}
// sinon : boucle Read / Write avec un tampon
```

Un fichier, une connexion ou un `bytes.Buffer` peuvent ainsi copier sans tampon intermédiaire. Le revers : **un décorateur masque ces interfaces**. Ton `CountingReader` de la leçon 4 n'a que `Read` ; s'il enveloppe une source qui avait `WriteTo`, `io.Copy` ne la voit plus.

::checkpoint{id="c4"}

En HTTP, le problème est plus visible : un middleware qui enveloppe la `http.ResponseWriter` pour mesurer le code de réponse masque `http.Flusher`, et le streaming (Server-Sent Events) cesse de fonctionner. La parade officielle depuis Go 1.20 : donner au décorateur une méthode `Unwrap() http.ResponseWriter`, que `http.ResponseController` utilise pour retrouver la valeur d'origine.

> **Sous le capot :** une assertion vers un type **concret** est une simple comparaison du pointeur de type rangé dans l'interface avec celui du type demandé. Une assertion vers une **interface** doit vérifier que le type dynamique a toutes les méthodes : le runtime cherche ou construit l'itab (leçon 4), et les type switch qui ont des case interface gardent un petit cache (`abi.InterfaceSwitchCache`, dans `internal/abi/switch.go`) pour ne pas refaire cette recherche. L'itab contient d'ailleurs une copie du hash du type, commentée « Used for type switches ». Le message de panique d'une assertion ratée vient de `runtime.TypeAssertionError` : `interface conversion: interface {} is int, not string`. Enfin, pourquoi le log du scénario affichait-il `<nil>` ? Appeler `Error()` sur le pointeur nil aurait dû paniquer (`e.Field` déréférence nil), mais `fmt` rattrape la panique, voit que la valeur est un pointeur nil, et affiche `<nil>` (fonction `catchPanic` de `fmt/print.go`). L'affichage cache donc le problème au lieu de le montrer. Vérifié avec Go 1.27.

> **Si tu viens de Java/Groovy :** l'assertion de type est le cast `(String) obj`, et la forme `s, ok := v.(string)` est le `if (obj instanceof String s)` de Java 16. Le type switch ressemble au `switch` à motifs de Java 21 (`case String s ->`), sans vérification d'exhaustivité : Go n'a pas d'interface `sealed` contrôlée par le compilateur (l'astuce de la méthode non exportée, décrite juste en dessous, s'en approche). La grande différence est le nil : en Java, une référence `null` est `null` quel que soit son type déclaré. En Go, une interface qui contient un pointeur nil typé n'est pas nil. Et Groovy, qui considère `null` comme faux dans un `if`, n'a pas d'équivalent : en Go, seul `err != nil` compte.

> **Dans Laravel Go :** un listener d'événements dont le type d'événement est une **interface** « reçoit chaque événement qui implémente l'interface », par exemple tous les événements qui ont une méthode `AuditEntry` ([Events](https://laravel.com/go/docs/events)) : le framework fait l'équivalent d'une assertion de type pour chaque événement. Une notification qui envoie un SMS à un utilisateur sans méthode `SMSNumber` « panique en nommant l'interface à implémenter, ici `sms.Notifiable` » ([Notifications](https://laravel.com/go/docs/notifications)) : une assertion à un seul résultat. Et pour limiter les types acceptés dans une relation polymorphe, la doc déclare une interface avec une méthode non exportée, `type Commentable interface{ commentable() }` : seuls les types du package qui ajoutent cette méthode la satisfont, et « Go ne sait pas lister les types qui implémentent une interface », d'où la liste explicite `Morphs` ([Model relationships](https://laravel.com/go/docs/model-relationships)). Documentation 0.x consultée le 3 décembre 2026.

## Pièges fréquents

- **Renvoyer un pointeur d'erreur typé nil dans un `error`** : l'erreur n'est jamais nil. Renvoie `nil` littéralement.
- **Comparer à une erreur recréée à chaque appel** : deux `errors.New` ne sont jamais égales.
- **Comparer des interfaces qui contiennent des slices ou des maps** : panique à l'exécution.
- **`v.(T)` sans `ok`** sur une donnée externe : panique au premier type inattendu.
- **Un case interface avant un case concret** dans un type switch : le second n'est jamais atteint.
- **Un décorateur qui masque une interface optionnelle** : `http.Flusher`, `io.WriterTo`… prévois `Unwrap` ou implémente-les.

## À retenir

- Une interface est nil seulement si son type et sa valeur le sont.
- Deux interfaces sont égales si type dynamique et valeur le sont ; un type non comparable fait paniquer `==`.
- `any` accepte tout et ne permet rien sans assertion : à réserver aux données de forme inconnue.
- `x, ok := v.(T)` ne panique pas ; `v.(T)` panique si le type ne correspond pas.
- Un type switch prend le premier case qui correspond : les types précis d'abord.
- Les interfaces optionnelles accélèrent la bibliothèque standard, et les décorateurs les masquent.

## Pour aller plus loin

- [FAQ Go : pourquoi mon erreur nil n'est-elle pas égale à nil ?](https://go.dev/doc/faq#nil_error)
- [Tour of Go : valeur nil sous-jacente](https://go.dev/tour/methods/12), [assertions de type](https://go.dev/tour/methods/15) et [type switch](https://go.dev/tour/methods/16)
- [Effective Go : conversions d'interface et assertions](https://go.dev/doc/effective_go#interface_conversions), [type switch](https://go.dev/doc/effective_go#type_switch)
- [La spécification : assertions de type](https://go.dev/ref/spec#Type_assertions), [type switch](https://go.dev/ref/spec#Type_switches) et [comparaisons](https://go.dev/ref/spec#Comparison_operators)
- [Le blog Go : The Laws of Reflection](https://go.dev/blog/laws-of-reflection), dont la première partie décrit précisément le couple (valeur, type) d'une interface.
- Sources de Go 1.27 : [`runtime/iface.go`](https://github.com/golang/go/blob/go1.27.2/src/runtime/iface.go) et [`internal/abi/iface.go`](https://github.com/golang/go/blob/go1.27.2/src/internal/abi/iface.go)

> **Source :** *Learning Go*, 2e éd., chapitre 7, pages 188 à 197.
