---
id: go-ch08-l02
title: "Envelopper les erreurs : %w, Unwrap et errors.Join"
source: { chapter: 9, pages: "234-238" }
duration_min: 45
concepts:
  - id: go-error-wrapping
    label: "fmt.Errorf avec %w crée une erreur dont le message préfixe celui de l'erreur d'origine et qui la garde à l'intérieur ; %v copie seulement le texte"
  - id: go-unwrap-method
    label: "Un type d'erreur enveloppe une autre erreur en exposant une méthode Unwrap() error ; errors.Unwrap appelle cette méthode, et renvoie nil pour une erreur qui en enveloppe plusieurs"
  - id: go-errors-join
    label: "errors.Join regroupe plusieurs erreurs en une seule (messages séparés par des retours à la ligne), ignore les nil, et renvoie nil si toutes le sont ; plusieurs %w dans un même fmt.Errorf font de même"
  - id: go-error-tree
    label: "Les erreurs enveloppées forment un arbre (Unwrap() error : un enfant ; Unwrap() []error : plusieurs) que errors.Is et errors.As parcourent en profondeur, nœud puis enfants"
glossary:
  - term: "envelopper (wrap)"
    definition: "Créer une nouvelle erreur qui ajoute du contexte à une erreur existante tout en la gardant accessible."
  - term: "arbre d'erreurs"
    definition: "L'erreur renvoyée et toutes celles qu'elle enveloppe, directement ou non. Une erreur qui en enveloppe plusieurs crée des branches."
visuals: [go-ch08-error-tree]
labs: [go-ch08-l02-lab-import-report]
xp: 45
checkpoints:
  - id: c1
    type: code-output
    prompt: "Deux niveaux d'enveloppe. Qu'affiche ce code ?"
    code: |
      base := errors.New("connection refused")
      err := fmt.Errorf("load job %d: %w", 42, base)
      err = fmt.Errorf("dispatch: %w", err)
      fmt.Println(err)
      fmt.Println(errors.Unwrap(err) != nil, errors.Is(err, base))
    answer: |
      dispatch: load job 42: connection refused
      true true
    explanation: "Chaque %w ajoute un préfixe au message et garde l'erreur d'origine à l'intérieur. errors.Is la retrouve deux niveaux plus bas."
    concept: go-error-wrapping
  - id: c2
    type: code-output
    prompt: "Le même message, mais avec %v au deuxième niveau. Qu'affiche ce code ?"
    code: |
      base := errors.New("connection refused")
      err := fmt.Errorf("dispatch: %v", fmt.Errorf("load: %w", base))
      fmt.Println(err)
      fmt.Println(errors.Is(err, base), errors.Unwrap(err) == nil)
    answer: |
      dispatch: load: connection refused
      false true
    explanation: "Le message est identique, mais %v ne garde que le texte : la nouvelle erreur n'enveloppe rien. Tout ce qui était en dessous est perdu pour errors.Is."
    concept: go-error-wrapping
  - id: c3
    type: code-output
    prompt: "errors.Join et les nil. Qu'affiche ce code ?"
    code: |
      err := errors.Join(errors.New("name: required"), nil, errors.New("priority: out of range"))
      fmt.Println(err)
      fmt.Println(errors.Unwrap(err) == nil, errors.Join(nil, nil) == nil)
    answer: |
      name: required
      priority: out of range
      true true
    explanation: "Join ignore les nil et sépare les messages par un retour à la ligne. errors.Unwrap ne sait suivre qu'un seul enfant : il renvoie nil pour une erreur qui en enveloppe plusieurs. Et Join de rien que des nil renvoie nil."
    concept: go-errors-join
  - id: c4
    type: single
    prompt: "Ton type `*ImportError` regroupe les erreurs de chaque ligne d'un fichier. Que faut-il pour que `errors.Is(err, ErrTimeout)` trouve un timeout survenu à la ligne 2 ?"
    choices:
      - "Rien : errors.Is lit le message"
      - "Une méthode Unwrap() []error qui renvoie les erreurs des lignes"
      - "Une méthode Unwrap() error qui renvoie la première erreur"
      - "Deux méthodes, Unwrap() error et Unwrap() []error"
    answer: 1
    explanation: "Unwrap() []error expose toutes les branches. Unwrap() error n'en montrerait qu'une, et Go n'ayant pas de surcharge, un type ne peut pas avoir les deux."
    concept: go-unwrap-method
---

## Pourquoi c'est important

La nuit, Relay importe un fichier de jobs. Un matin, le log affiche : `connection refused`. Quelle connexion ? La base, la file, le service d'e-mails ? Lors de quel import, à quelle ligne ? L'erreur a remonté cinq fonctions, et aucune n'a dit ce qu'elle faisait.

L'équipe ajoute donc du contexte à chaque niveau, avec `fmt.Errorf("import %s: %v", file, err)`. Le log devient lisible, mais le code qui relançait l'import en cas de timeout (`err == ErrTimeout`) ne déclenche plus jamais : l'erreur d'origine a disparu, remplacée par un texte.

Il faut les deux : **ajouter du contexte** et **garder l'erreur d'origine**. C'est ce qu'on appelle envelopper une erreur.

## Envelopper avec %w

Le verbe `%w` de `fmt.Errorf` fait les deux à la fois :

```go
data, err := os.ReadFile(path)
if err != nil {
	return Config{}, fmt.Errorf("load config %s: %w", path, err)
}
```

- le **message** est `load config relay.conf: open relay.conf: no such file or directory` ;
- l'erreur d'origine reste **à l'intérieur** : `errors.Unwrap(err)` la renvoie, et `errors.Is` la retrouve.

Par convention, on écrit `: %w` à la fin du format, et on place l'erreur en dernier argument. Chaque niveau ajoute ainsi son préfixe, et le message final se lit comme un chemin : `dispatch: load job 42: connection refused`.

::checkpoint{id="c1"}

## Ne pas envelopper : %v

Envelopper n'est pas toujours souhaitable. Une fois enveloppée, l'erreur d'une bibliothèque devient une partie de **ton** API : l'appelant peut la tester, et tu ne pourras plus changer de bibliothèque sans le casser. Si le détail est interne, crée une nouvelle erreur qui reprend seulement le texte, avec `%v` :

```go
if err != nil {
	return fmt.Errorf("internal failure: %v", err) // le texte, sans l'erreur
}
```

Le message est le même ; ce qui change, c'est ce que l'appelant peut retrouver.

::checkpoint{id="c2"}

## Envelopper avec son propre type

Un type d'erreur peut lui aussi envelopper une erreur : il lui suffit d'une méthode `Unwrap` :

```go
type JobError struct {
	JobID string
	Err   error
}

func (e *JobError) Error() string { return "job " + e.JobID + ": " + e.Err.Error() }
func (e *JobError) Unwrap() error { return e.Err }
```

L'appelant peut alors lire `JobID` **et** retrouver l'erreur d'origine.

## Plusieurs erreurs à la fois : errors.Join

Valider un job, c'est vérifier plusieurs champs : mieux vaut signaler **toutes** les erreurs d'un coup que la première seulement. Comme le type de retour reste `error`, on les regroupe avec `errors.Join` :

```go
var errs []error
if j.Name == "" {
	errs = append(errs, errors.New("name: required"))
}
if j.Priority < 1 || j.Priority > 5 {
	errs = append(errs, errors.New("priority: out of range"))
}
return errors.Join(errs...) // nil si errs est vide
```

`errors.Join` ignore les `nil`, renvoie `nil` si toutes les erreurs le sont, et sépare les messages par des retours à la ligne. On peut aussi écrire plusieurs `%w` dans un même `fmt.Errorf`.

Une erreur qui en enveloppe plusieurs a une méthode `Unwrap() []error` (et non `Unwrap() error`). Go n'ayant pas de surcharge, un type a l'une **ou** l'autre. Attention : `errors.Unwrap` ne connaît que la première forme, et renvoie `nil` pour la seconde. C'est une raison de plus pour ne pas l'appeler directement, et d'utiliser `errors.Is` et `errors.As` (leçon 3).

::checkpoint{id="c3"}

::checkpoint{id="c4"}

## L'arbre d'erreurs

Avec `%w`, `Unwrap() error`, `errors.Join` et `Unwrap() []error`, les erreurs ne forment plus une chaîne, mais un **arbre**. `errors.Is` et `errors.As` le parcourent **en profondeur** : le nœud, puis ses enfants dans l'ordre, et s'arrêtent au premier qui correspond. Choisis une question dans le visuel, et suis le parcours nœud par nœud ; coche ensuite la case `%v` pour voir une branche disparaître.

::visual{id="go-ch08-error-tree"}

Pour parcourir l'arbre soi-même (afficher toutes les erreurs d'un import, par exemple), le livre propose un type switch sur deux **interfaces anonymes**, puisque la bibliothèque standard ne nomme pas ces interfaces :

```go
switch x := err.(type) {
case interface{ Unwrap() error }:
	// un seul enfant : x.Unwrap()
case interface{ Unwrap() []error }:
	// plusieurs enfants : for _, e := range x.Unwrap()
default:
	// une feuille
}
```

> **Sous le capot :** le code de `errors.Is` (fichier `errors/wrap.go`, Go 1.27) fait exactement ce switch. Une boucle descend le long des `Unwrap() error` ; sur un `Unwrap() []error`, la fonction s'appelle récursivement sur chaque enfant, dans l'ordre. Avant chaque descente, elle compare le nœud à la cible avec `==`, mais seulement si le type de la cible est comparable (`reflectlite.TypeOf(target).Comparable()`), pour ne jamais paniquer, puis essaie une éventuelle méthode `Is` du nœud (leçon 3). Côté `errors.Join`, le code compte d'abord les erreurs non nil et renvoie `nil` s'il n'y en a aucune : c'est ce qui permet d'écrire `return errors.Join(errs...)` sans test. Les types concrets, vérifiés avec `%T` : `*fmt.wrapError` pour un `%w`, `*fmt.wrapErrors` pour plusieurs, `*errors.joinError` pour `Join`, et `*errors.errorString` pour `%v` : une simple chaîne.

> **Si tu viens de Java/Groovy :** envelopper, c'est `new ServiceException("load job 42", cause)`, et `Unwrap` joue le rôle de `getCause()`. `errors.Is` remplace la boucle qu'on écrit parfois pour chercher une cause précise dans `getCause().getCause()…`. Java n'a pas d'équivalent direct de `errors.Join` : les exceptions « supprimées » (`addSuppressed`, utilisées par `try-with-resources`) sont ce qui s'en rapproche le plus. Différence importante : en Java, la cause est toujours gardée. En Go, c'est **toi** qui choisis, avec `%w` ou `%v`, ce que l'appelant pourra voir.

> **Dans Laravel Go :** la page sur les erreurs recommande d'ajouter du contexte avec `fmt.Errorf("loading post %s for editing: %w", …)` et précise que l'erreur enveloppée garde son statut HTTP : « a 404 with context is still a 404, and errors.Is and errors.As still find the original error ». Le contexte va dans les logs, et la réponse n'affiche que le message de l'erreur qui a choisi le statut ([Error Handling](https://laravel.com/go/docs/errors)). Dans la page sur la base de données, une fonction réserve le stock de chaque article dans des goroutines, range chaque résultat dans `errs[i]`, puis renvoie `errors.Join(errs...)` : `nil` si toutes ont réussi, sinon toutes les erreurs ([Database](https://laravel.com/go/docs/database)). Documentation 0.x consultée le 3 décembre 2026.

## Pièges fréquents

- **`%v` là où il fallait `%w`** : le message est identique, mais `errors.Is` ne trouve plus rien.
- **Envelopper un détail interne** : il devient une partie de ton API.
- **Appeler `errors.Unwrap` sur un `Join`** : `nil`, alors qu'il y a des erreurs dedans.
- **Un `Unwrap` qui renvoie `nil` par erreur** : la branche s'arrête là.
- **Des préfixes répétés** (`load: load: load:`) : chaque niveau dit ce que **lui** faisait, pas ce que faisait l'appelé.

## À retenir

- `%w` ajoute du contexte et garde l'erreur ; `%v` ne garde que le texte.
- Un type enveloppe avec `Unwrap() error`, ou `Unwrap() []error` pour plusieurs.
- `errors.Join` regroupe, ignore les `nil`, et renvoie `nil` s'il n'y a rien.
- Les erreurs forment un arbre, parcouru en profondeur par `errors.Is` et `errors.As`.

## Pour aller plus loin

- [Le blog Go : Working with Errors in Go 1.13](https://go.dev/blog/go1.13-errors)
- [La documentation du package errors](https://pkg.go.dev/errors)
- [Les notes de version de Go 1.20 : erreurs multiples](https://go.dev/doc/go1.20#errors)

> **Source :** *Learning Go*, 2e éd., chapitre 9, pages 234 à 238.
