---
id: go-ch06-l03
title: "L'embedding : composer sans hériter"
source: { chapter: 7, pages: "178-181" }
duration_min: 40
concepts:
  - id: go-embedding-promotion
    label: "Un champ embarqué (un type sans nom de champ) rend ses champs et ses méthodes accessibles directement sur la struct qui le contient : on dit qu'ils sont promus"
  - id: go-embedding-shadowing
    label: "Un champ ou une méthode de même nom dans la struct externe masque celui du champ embarqué ; on y accède par le chemin complet (j.Audit.Version) ; deux champs embarqués au même niveau avec le même nom rendent le sélecteur ambigu"
  - id: go-embedding-not-inheritance
    label: "L'embedding n'est pas de l'héritage : une struct externe n'est pas du type embarqué, et une méthode du type embarqué appelle toujours les méthodes du type embarqué (pas de dispatch dynamique)"
  - id: go-embedding-method-set
    label: "Les méthodes promues comptent pour les interfaces : la struct externe satisfait une interface grâce aux méthodes de son champ embarqué ; embarquer T apporte les méthodes valeur de T à la valeur externe, et celles de *T au pointeur externe"
glossary:
  - term: "champ embarqué (embedded field)"
    definition: "Champ déclaré avec un type et sans nom ; le nom du champ est celui du type (Audit pour un champ Audit)."
  - term: "promotion"
    definition: "Le fait que les champs et méthodes d'un champ embarqué soient accessibles directement sur la struct qui le contient."
  - term: "dispatch dynamique"
    definition: "Choix, à l'exécution, de la méthode à appeler selon le type réel de l'objet : ce que fait Java pour toute méthode redéfinie, et ce que Go ne fait qu'à travers une interface."
visuals: [go-ch06-embedding-dispatch]
labs: [go-ch06-l03-lab-audit-trail]
xp: 40
checkpoints:
  - id: c1
    type: code-output
    prompt: "Un job qui embarque des métadonnées d'audit, et un champ Version des deux côtés. Qu'affiche le programme ?"
    code: |
      package main

      import "fmt"

      type Audit struct {
      	CreatedBy string
      	Version   int
      }

      func (a *Audit) Bump() { a.Version++ }

      type Job struct {
      	Audit
      	ID      string
      	Version string
      }

      func main() {
      	j := Job{Audit: Audit{CreatedBy: "ana"}, ID: "j1", Version: "v2"}
      	j.Bump()
      	j.Bump()
      	fmt.Println(j.CreatedBy, j.Version, j.Audit.Version)
      }
    answer: "ana v2 2"
    explanation: "CreatedBy et Bump sont promus depuis Audit. Bump incrémente Audit.Version : j.Bump() est réécrit (&j.Audit).Bump(). Mais j.Version désigne le champ Version de Job, qui masque celui d'Audit : on lit l'autre avec j.Audit.Version."
    concept: go-embedding-shadowing
  - id: c2
    type: code-output
    prompt: "Un notificateur de base, et un notificateur Slack qui l'embarque et redéfinit Format. Qu'affiche le programme ?"
    code: |
      package main

      import "fmt"

      type Base struct{}

      func (Base) Format(m string) string   { return "[base] " + m }
      func (b Base) Notify(m string) string { return b.Format(m) }

      type Slack struct{ Base }

      func (Slack) Format(m string) string { return ":rocket: " + m }

      func main() {
      	s := Slack{}
      	fmt.Println(s.Notify("deploy done"))
      	fmt.Println(s.Format("deploy done"))
      }
    answer: "[base] deploy done\n:rocket: deploy done"
    explanation: "s.Notify est la méthode de Base, appelée sur s.Base. Dans Notify, b est un Base : b.Format désigne Base.Format, décidé à la compilation. Le Format de Slack n'est utilisé que si on l'appelle sur un Slack."
    concept: go-embedding-not-inheritance
  - id: c3
    type: single
    prompt: "Avec `type Slack struct{ Base }` et `s := Slack{}`, comment passer s à une fonction `func send(b Base)` ?"
    choices:
      - "send(s), car Slack est une sorte de Base"
      - "send(s.Base), en passant explicitement le champ embarqué"
      - "send(Base(s)), par conversion"
      - "Impossible"
    answer: 1
    explanation: "Slack n'est pas un Base : send(s) ne compile pas (« cannot use s (variable of struct type Slack) as Base value »), et la conversion échoue aussi, les deux types n'ayant pas le même type sous-jacent. Le champ embarqué s'appelle Base : on le passe avec s.Base."
    concept: go-embedding-not-inheritance
---

## Pourquoi c'est important

Relay envoie un message à la fin de chaque déploiement. Un développeur venu de Java écrit un notificateur de base, avec une méthode `Notify` qui met le message en forme en appelant `Format`, puis un notificateur Slack qui « hérite » de la base en l'embarquant et **redéfinit** `Format` pour ajouter un émoji. Le code compile, les tests de `Format` passent, et pourtant les messages qui arrivent dans Slack ont toujours le format de la base.

En Java, c'est le comportement normal d'une méthode redéfinie : l'appel `this.format(…)` dans la classe mère va chercher la version de la classe fille. En Go, **non**. Cette leçon explique ce que fait vraiment l'embedding, pourquoi c'est volontaire, et comment obtenir le comportement voulu.

## Embarquer un type

Une struct peut contenir un champ qui n'a qu'un type, sans nom : c'est un **champ embarqué**.

```go
type Audit struct {
	CreatedBy string
	Version   int
}

func (a *Audit) Bump() { a.Version++ }

type Job struct {
	Audit        // champ embarqué : son nom est Audit
	ID    string
}
```

Les champs et méthodes d'`Audit` sont **promus** : on écrit `j.CreatedBy` et `j.Bump()` comme s'ils étaient déclarés dans `Job`. Ce n'est qu'un raccourci : `j.CreatedBy` veut dire `j.Audit.CreatedBy`, et `j.Bump()` veut dire `(&j.Audit).Bump()`. Le champ embarqué reste un champ comme un autre, qu'on peut lire, remplacer ou passer à une fonction sous son nom, `j.Audit`.

Pour l'initialiser dans un littéral, on utilise ce nom : `Job{Audit: Audit{CreatedBy: "ana"}, ID: "j1"}`. Depuis **Go 1.27**, la promotion vaut aussi dans les littéraux : `Job{CreatedBy: "ana", ID: "j1"}` compile, à condition que le `go.mod` déclare `go 1.27` ou plus. Avec une version plus ancienne (les TP de ce cours déclarent `go 1.23`), le compilateur refuse : « use of promoted field Audit.CreatedBy in struct literal of type Job requires go1.27 or later ». Ce n'est pas possible à travers un champ embarqué de type pointeur (« invalid implicit pointer indirection to reach CreatedBy »). Le livre, écrit avant Go 1.27, ne connaît que la première forme.

## Quand deux noms se croisent

Si `Job` déclare lui-même un champ ou une méthode qui porte le même nom qu'un élément promu, celui de `Job` **masque** l'autre. L'élément masqué reste accessible par le chemin complet.

::checkpoint{id="c1"}

Si deux champs embarqués **au même niveau** apportent le même nom (par exemple deux types qui ont chacun un champ `Name`), Go ne choisit pas : utiliser `c.Name` est une erreur de compilation, `ambiguous selector c.Name`. Il faut écrire `c.A.Name` ou `c.B.Name`. La déclaration du type, elle, reste valide tant que personne n'utilise le nom ambigu.

## Ce n'est pas de l'héritage

Deux conséquences surprennent quand on vient d'un langage à classes.

**Une struct externe n'est pas du type embarqué.** Une variable `Base` ne peut pas recevoir un `Slack`, même si `Slack` embarque `Base`. Il faut passer le champ : `s.Base`.

**Il n'y a pas de dispatch dynamique.** Le **dispatch dynamique**, c'est le choix de la méthode à l'exécution selon le type réel de l'objet ; Java le fait pour toute méthode redéfinie. En Go, une méthode du type embarqué reçoit **le champ embarqué**, pas la struct externe : à l'intérieur, `b` est un `Base`, et `b.Format` désigne `Base.Format`, choisi une fois pour toutes à la compilation. La méthode de même nom déclarée sur `Slack` n'est jamais consultée.

::checkpoint{id="c2"}

::visual{id="go-ch06-embedding-dispatch"}

::checkpoint{id="c3"}

**Comment obtenir le comportement voulu ?** Si la base doit appeler un comportement qui change, elle doit le **recevoir** au lieu de le supposer : un champ de type fonction (`Format func(string) string`) ou de type interface (leçon 4). La base appelle alors ce qu'on lui a fourni, et c'est l'appelant qui décide. Le choix à l'exécution se fait **toujours à travers une interface** en Go, jamais à travers l'embedding.

## Les méthodes promues comptent pour les interfaces

Les méthodes promues font partie de l'**ensemble de méthodes** de la struct externe (leçon 1) : si `Audit` a une méthode `Describe() string`, un `Job` peut être rangé dans une variable de type `interface{ Describe() string }` sans rien écrire de plus. La règle des récepteurs se transmet :

| Champ embarqué | Méthodes promues sur `Job` | Méthodes promues sur `*Job` |
|---|---|---|
| `Audit` | méthodes à récepteur `Audit` | méthodes à récepteur `Audit` et `*Audit` |
| `*Audit` | méthodes à récepteur `Audit` et `*Audit` | méthodes à récepteur `Audit` et `*Audit` |

C'est ce qui rend l'embedding utile en pratique : on **réutilise** un comportement (un compteur, un verrou, des horodatages, une implémentation par défaut) en le composant, et le type composé satisfait les mêmes interfaces.

**Usage en production.** Embarquer est pratique dans un type **interne** à ton package. Dans un type **exporté**, réfléchis avant : toutes les méthodes du champ embarqué deviennent une partie de ton API publique, y compris celles qui seront ajoutées plus tard au type embarqué. Embarquer un `sync.Mutex` dans un type exporté expose `Lock` et `Unlock` à tous tes utilisateurs ; un champ nommé `mu sync.Mutex` les garde privés. Le guide de style d'Uber en fait une règle : [éviter d'embarquer des types dans les structs publiques](https://github.com/uber-go/guide/blob/master/style.md#avoid-embedding-types-in-public-structs).

> **Sous le capot :** en mémoire, un champ embarqué est un champ ordinaire, placé à son rang dans la struct : dans `struct{ ID string; Audit }`, `unsafe.Offsetof(j.Audit)` vaut 16, juste après les 16 octets de la string. Pour une méthode promue, le compilateur génère des **méthodes enveloppes** (*wrappers*) qui ajoutent le décalage du champ puis appellent la vraie méthode : quand un `Job` est rangé dans une interface, `go tool nm` montre `main.Job.Describe` et `main.(*Job).Describe` à côté de `main.Audit.Describe`. Ces enveloppes sont aussi ce qui explique l'absence de dispatch dynamique : la méthode appelée reçoit un `Audit`, elle ne sait même pas qu'elle se trouve dans un `Job`. Vérifié avec Go 1.27.

> **Si tu viens de Java/Groovy :** `class Slack extends Base` donne trois choses à la fois : la réutilisation du code, le sous-typage (un `Slack` est un `Base`) et la redéfinition avec dispatch dynamique. Go les sépare. L'embedding donne **seulement la réutilisation** (comme une délégation que le compilateur écrirait pour toi, ou l'annotation `@Delegate` de Groovy). Le sous-typage et le dispatch dynamique passent par les **interfaces**. Il n'y a ni `super`, ni `protected`, ni classe abstraite : une « méthode abstraite » se remplace par un champ fonction ou un champ interface que la base appelle.

> **Dans Laravel Go :** la requête d'un handler « embarque le `*http.Request` de Go », donc `r.Header`, `r.URL` et `r.PathValue` sont ceux de la bibliothèque standard ([Handlers](https://laravel.com/go/docs/handlers)). Des tables qui partagent des colonnes mettent ces champs dans une struct à part, embarquée dans chaque modèle, et « ses champs correspondent aux colonnes comme si la struct externe les déclarait » ([Database](https://laravel.com/go/docs/database)). Et pour changer la façon dont l'authentification trouve un utilisateur, on écrit un type qui embarque `auth.ModelUsers` et « remplace les méthodes nécessaires », comme `Find` ([Authentication](https://laravel.com/go/docs/authentication)). Ce remplacement marche parce que c'est **ta** valeur que tu donnes au framework (`laravel.Users[models.User](models.Users{})` dans `bootstrap/app.go`) : quand il appelle `Find` sur elle, il trouve ta méthode, qui masque celle d'`auth.ModelUsers`. En revanche, une méthode d'`auth.ModelUsers` qui appellerait `Find` de son côté appellerait la sienne, exactement comme `Notify` dans le scénario de cette leçon. Documentation 0.x consultée le 3 décembre 2026.

## Pièges fréquents

- **Attendre une redéfinition à la Java** : une méthode du type embarqué n'appelle jamais la méthode de même nom de la struct externe.
- **Passer la struct externe là où le type embarqué est attendu** : il faut passer le champ (`s.Base`).
- **Oublier qu'un champ de même nom masque le champ promu** : on lit l'un en croyant lire l'autre.
- **Embarquer dans un type exporté** sans le vouloir : les méthodes du champ deviennent publiques.
- **Embarquer un pointeur nil** (`struct{ *Audit }` avec `Audit` jamais initialisé) : `j.CreatedBy` panique.

## À retenir

- Un champ embarqué n'a qu'un type ; ses champs et méthodes sont promus sur la struct externe.
- La promotion est un raccourci : `j.Bump()` veut dire `(&j.Audit).Bump()`.
- Un nom de la struct externe masque le nom promu ; deux noms promus au même niveau sont ambigus.
- Pas de sous-typage, pas de dispatch dynamique : pour un comportement variable, passe une fonction ou une interface.
- Les méthodes promues comptent pour satisfaire une interface.

## Pour aller plus loin

- [Effective Go : l'embedding](https://go.dev/doc/effective_go#embedding)
- [La spécification : types struct et champs embarqués](https://go.dev/ref/spec#Struct_types)
- [Go by Example : embedding de structs](https://gobyexample.com/struct-embedding)
- [Ardan Labs : méthodes, interfaces et types embarqués](https://www.ardanlabs.com/blog/2014/05/methods-interfaces-and-embedded-types.html)
- [Uber Go Style Guide : éviter l'embedding dans les structs publiques](https://github.com/uber-go/guide/blob/master/style.md#avoid-embedding-types-in-public-structs)

> **Source :** *Learning Go*, 2e éd., chapitre 7, pages 178 à 181.
