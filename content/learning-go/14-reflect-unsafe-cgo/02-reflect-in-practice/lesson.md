---
id: go-ch14-l02
title: "La réflexion en pratique : un encodeur, des fonctions fabriquées, et son prix"
source: { chapter: 16, pages: "441-449" }
duration_min: 50
concepts:
  - id: go-reflect-marshal
    label: "Un encodeur par réflexion lit les noms de colonnes sur le type (une fois), les valeurs sur chaque élément, et choisit la conversion selon le kind ; il ne doit jamais paniquer sur une entrée mal formée"
  - id: go-reflect-makefunc
    label: "reflect.MakeFunc fabrique une fonction d'une signature donnée, et Value.Call en appelle une ; les erreurs de type n'apparaissent qu'à l'exécution, sous forme de paniques"
  - id: go-reflect-limits
    label: "La réflexion peut créer des fonctions et des types structure, mais pas de méthodes : elle ne peut pas fabriquer un type qui implémente une interface"
  - id: go-reflect-cost
    label: "La réflexion coûte des dizaines de fois plus cher qu'un générique et alloue à chaque valeur ; surtout, le compilateur ne vérifie plus les types. On la réserve à ce que les génériques ne savent pas faire"
glossary:
  - term: "marshal / unmarshal"
    definition: "Convertir des valeurs Go vers un format d'échange (JSON, CSV, binaire), et l'inverse. Les noms viennent de encoding/json."
  - term: "décorateur"
    definition: "Fonction qui en enveloppe une autre pour ajouter un comportement commun (mesure du temps, journal, nouvel essai) sans changer son code."
visuals: []
labs: [go-ch14-l02-lab-csv-codec]
xp: 70
checkpoints:
  - id: c1
    type: single
    prompt: "Dans le livre, `Marshal(v any)` reçoit une slice de structures, mais `Unmarshal(data [][]string, v any)` exige un **pointeur** vers une slice. Pourquoi ?"
    choices:
      - "Par convention seulement"
      - "Unmarshal doit remplacer la slice de l'appelant (nouvelle longueur, nouveau tableau) : il lui faut une valeur adressable, donc un pointeur et Elem()"
      - "Parce qu'une slice ne peut pas être passée dans un any"
      - "Pour éviter de copier les données"
    answer: 1
    explanation: "Marshal ne fait que lire. Unmarshal fait sliceVal.Set(reflect.Append(...)) : sans pointeur, la slice reçue serait une copie non modifiable, et la panique « using unaddressable value » arriverait au premier Set."
    concept: go-reflect-marshal
  - id: c2
    type: multiple
    prompt: "Le code du livre suppose des données bien formées. Avec lesquelles de ces entrées son `Unmarshal` **panique**-t-il, au lieu de renvoyer une erreur ?"
    choices:
      - "Aucune ligne du tout : data vaut nil"
      - "Une ligne de données plus courte que l'en-tête"
      - "Une cellule « abc » dans une colonne de type int"
      - "Une colonne de l'en-tête que la structure ne connaît pas"
    answer: [0, 1]
    explanation: "data[0] panique sur une slice vide, et row[pos] sur une ligne trop courte. « abc » donne une erreur de strconv, renvoyée ; une colonne inconnue n'est simplement jamais lue. C'est le travail du lab : aucune entrée ne doit faire paniquer un décodeur."
    concept: go-reflect-marshal
  - id: c3
    type: code-output
    prompt: "Qu'affiche ce programme ?"
    code: |
      package main

      import (
      	"fmt"
      	"reflect"
      )

      func Counted(f any, n *int) any {
      	fv := reflect.ValueOf(f)
      	return reflect.MakeFunc(fv.Type(), func(in []reflect.Value) []reflect.Value {
      		*n++
      		return fv.Call(in)
      	}).Interface()
      }

      func main() {
      	calls := 0
      	double := Counted(func(x int) int { return x * 2 }, &calls).(func(int) int)
      	fmt.Println(double(3), double(double(1)))
      	fmt.Println(calls)
      }
    answer: "6 4\n3"
    explanation: "MakeFunc fabrique une vraie func(int) int qui compte puis appelle l'originale. double(3) vaut 6 ; double(double(1)) appelle deux fois : 2 puis 4. Trois appels en tout. Vérifié avec Go 1.27."
    concept: go-reflect-makefunc
  - id: c4
    type: multiple
    prompt: "Que peut-on fabriquer avec reflect pendant l'exécution ?"
    choices:
      - "Une nouvelle fonction d'une signature donnée"
      - "Un nouveau type structure"
      - "Une méthode ajoutée à un type existant"
      - "Un type qui implémente une interface qu'il n'implémentait pas"
    answer: [0, 1]
    explanation: "MakeFunc crée des fonctions et StructOf des types structure (« You Can Build Structs with Reflection, but Don't », titre le livre). Aucune fonction de reflect ne crée de méthode, donc aucun type nouveau ne peut satisfaire une interface."
    concept: go-reflect-limits
  - id: c5
    type: single
    prompt: "Selon le livre, quel est l'inconvénient le **plus grave** d'un `Filter(slice any, filter any) any` écrit par réflexion, par rapport à la version générique ?"
    choices:
      - "Il est environ 50 fois plus lent"
      - "Il alloue des milliers de fois par appel"
      - "Le compilateur ne vérifie plus les types : une slice et une fonction incompatibles compilent, et le programme panique en production"
      - "Il est plus long à écrire"
    answer: 2
    explanation: "Les trois premiers sont vrais, mais le livre insiste sur le troisième : quelques microsecondes de CPU se paient, une panique en production coûte bien plus. Avec les génériques, Filter([]int{}, func(s string) bool) ne compile pas."
    concept: go-reflect-cost
---

## Le rapport du lundi

Chaque lundi, l'équipe d'exploitation demande un CSV des jobs de Relay de la semaine : identifiant, file, tentatives, durée, worker. Puis un CSV des workers. Puis des files. Chaque fois, quelqu'un écrit la même boucle : un en-tête, puis pour chaque élément, `strconv.Itoa` sur ce champ, `strconv.FormatBool` sur celui-là. Et chaque fois qu'un champ est ajouté à la structure, l'export l'oublie.

C'est le cas d'usage que le livre choisit pour la réflexion : convertir des données **à la frontière** du programme, vers un format que la bibliothèque standard ne connaît pas. `encoding/csv` sait lire et écrire des lignes de chaînes, `[][]string`. Il manque la traduction entre ces lignes et **tes** structures, quelles qu'elles soient.

## Un encodeur CSV par réflexion

Les noms de colonnes se déclarent sur la structure, comme pour JSON :

```go
type MyData struct {
	Name   string `csv:"name"`
	Age    int    `csv:"age"`
	HasPet bool   `csv:"has_pet"`
}
```

L'API du livre tient en deux fonctions :

```go
func Marshal(v any) ([][]string, error)       // v : une slice de structures
func Unmarshal(data [][]string, v any) error  // v : un pointeur vers une slice de structures
```

**Marshal** suit trois étapes, qui reviennent dans tous les encodeurs :

1. **Vérifier la forme.** `reflect.ValueOf(v)` doit être de kind `Slice`, et `Type().Elem()`, le type des éléments, de kind `Struct`. Sinon, une erreur.
2. **Lire les noms sur le type, une seule fois.** Pour chaque champ, `Tag.Lookup("csv")` donne le nom de colonne : c'est l'en-tête.
3. **Lire les valeurs sur chaque élément.** `sliceVal.Index(i)` donne la structure, `Field(j)` le champ, et un `switch` sur le kind choisit la conversion : `strconv.FormatInt(fieldVal.Int(), 10)` pour un `int`, `fieldVal.String()` pour une `string`…

**Unmarshal** fait le chemin inverse. L'en-tête devient une table `nom → position` ; pour chaque ligne, `reflect.New(structType).Elem()` crée une structure modifiable, chaque champ est converti depuis sa cellule (`strconv.ParseInt`, puis `SetInt`), et `reflect.Append` ajoute la structure à la slice.

::checkpoint{id="c1"}

Le code du livre est volontairement court pour montrer le mécanisme. Il fait confiance à son entrée :

```go
header := data[0]  // et si data est vide ?
// …
val := row[pos]    // et si la ligne est plus courte que l'en-tête ?
```

::checkpoint{id="c2"}

Un décodeur reçoit des données de l'extérieur : un fichier coupé, une ligne en trop, une colonne renommée. Il doit renvoyer une erreur qui dit **où** est le problème, jamais paniquer. C'est la règle que tu as appliquée au fuzzing du module précédent, et c'est le travail du lab de cette leçon.

> **Sous le capot :** vérifié avec Go 1.27. `encoding/json` fait le même travail que ce Marshal, avec une optimisation importante : il calcule la liste des champs, leurs noms et leurs fonctions de conversion **une fois par type**, et la garde dans un cache (un `sync.Map` indexé par `reflect.Type`, dans `encoding/json/encode.go`). Seul le parcours des valeurs se refait à chaque appel. Si ton encodeur est appelé souvent, fais de même.

## Fabriquer des fonctions

La réflexion sait aussi **appeler** une fonction qu'elle ne connaît pas (`Value.Call`) et en **fabriquer** une (`reflect.MakeFunc`). Le livre montre un décorateur qui mesure la durée de n'importe quelle fonction :

```go
func MakeTimedFunction(f any) any {
	ft := reflect.TypeOf(f)
	fv := reflect.ValueOf(f)
	wrapperF := reflect.MakeFunc(ft, func(in []reflect.Value) []reflect.Value {
		start := time.Now()
		out := fv.Call(in)
		end := time.Now()
		fmt.Println(end.Sub(start))
		return out
	})
	return wrapperF.Interface()
}

timed := MakeTimedFunction(timeMe).(func(int) int)
```

`MakeFunc` reçoit le type de la fonction à fabriquer et une fonction qui travaille sur des `[]reflect.Value`. Le résultat est une vraie fonction Go, qu'on récupère avec `Interface()` et une assertion de type.

::checkpoint{id="c3"}

Le prix : toutes les vérifications de type passent à l'exécution. Une assertion vers `func(string) int` compile, et panique (« interface {} is func(int) int, not func(string) int »). `Call` avec un argument du mauvais type panique (« reflect: Call using string as type int »), comme une fonction fabriquée qui renvoie le mauvais nombre de valeurs. Le livre conseille de réserver ces fonctions fabriquées aux cas où l'opération enveloppée est déjà lente, comme un appel réseau, et de rendre leur usage **visible** : un lecteur doit savoir qu'il y a une enveloppe.

Depuis les génériques, le décorateur de mesure s'écrit pour une forme donnée sans réflexion, et le compilateur vérifie tout :

```go
func Timed[In, Out any](f func(In) Out) func(In) Out {
	return func(in In) Out {
		start := time.Now()
		defer func() { fmt.Println(time.Since(start)) }()
		return f(in)
	}
}
```

`MakeFunc` reste utile quand **le nombre** de paramètres est inconnu : un générique ne sait pas décrire « une fonction avec n'importe quel nombre d'arguments ».

## Ce que la réflexion ne fait pas

`reflect.StructOf` crée un **type structure** pendant l'exécution, à partir d'une liste de `StructField`. Le livre titre la section « You Can Build Structs with Reflection, but Don't » : les valeurs de ces types ne se manipulent que par `any` et par réflexion.

Et il y a une limite nette : **la réflexion ne crée pas de méthodes**. Aucun type fabriqué ne peut donc satisfaire une interface. Pas de proxy dynamique, pas de classe générée pendant l'exécution.

::checkpoint{id="c4"}

## Le prix de la réflexion

Le livre écrit `Filter` deux fois, avec des génériques et avec la réflexion, et mesure. La version réflexion :

```go
func Filter(slice any, filter any) any {
	sv := reflect.ValueOf(slice)
	fv := reflect.ValueOf(filter)
	out := reflect.MakeSlice(sv.Type(), 0, sv.Len())
	for i := 0; i < sv.Len(); i++ {
		curVal := sv.Index(i)
		values := fv.Call([]reflect.Value{curVal})
		if values[0].Bool() {
			out = reflect.Append(out, curVal)
		}
	}
	return out.Interface()
}
```

Sur 1 000 chaînes, le livre mesure (Go 1.20, Apple M1) une version réflexion **plus de 50 fois plus lente**, avec **2 219 allocations** par appel, contre une seule pour la version générique, aussi rapide qu'une fonction écrite à la main.

> **Sous le capot :** vérifié avec Go 1.27 dans le conteneur des exercices, avec `b.Loop` et le même filtre sur 1 000 chaînes : 311 635 ns et 2 471 allocations par appel en réflexion, 4 791 ns et 1 allocation en générique, soit environ 65 fois plus lent. Chaque `Call` alloue la slice d'arguments et celle des résultats, et chaque `Index` passé à `Append` peut copier la valeur. Les chiffres exacts changent avec la machine ; l'ordre de grandeur reste.

Mais le livre insiste sur un autre coût, plus grave : le compilateur ne te protège plus. `Filter([]int{1, 2}, func(s string) bool { … })` compile, et panique en production. La version générique refuse de compiler.

::checkpoint{id="c5"}

La règle qui en découle :

| Besoin | Outil |
|---|---|
| Même algorithme pour plusieurs types d'éléments | génériques |
| Comportement qui varie selon le type | interface |
| Parcourir les champs d'une structure inconnue, lire ses étiquettes | réflexion |
| Nombre d'arguments ou de champs inconnu à la compilation | réflexion |

> **Si tu viens de Java/Groovy :** `Value.Call` est le `Method.invoke` de Java, et `MakeFunc` rappelle `java.lang.reflect.Proxy`, avec une grosse différence : `Proxy` fabrique un objet qui **implémente une interface**, ce que Go ne peut pas faire, faute de pouvoir créer des méthodes. Spring et Hibernate reposent sur ces proxys et sur la génération de bytecode. En Go, on obtient le même résultat avec du code généré **avant** la compilation (`go generate`), ou avec un décorateur écrit à la main. Et le `@CompileStatic` de Groovy rappelle le choix de Go : préférer ce que le compilateur peut vérifier.

> **Dans Laravel Go :** le framework fait le même choix pour les dépendances partagées : pas de conteneur qui devine les types par réflexion, mais une structure ordinaire. « It defines a Services struct that holds your application's shared dependencies, a New function that constructs them from your environment once at startup, and a From function that reads them back from any request or context » ([Services](https://laravel.com/go/docs/services)). Et la validation désigne les champs par des pointeurs plutôt que par des chaînes, pour que le compilateur vérifie les noms : « Because each field is referenced by its struct pointer (&f.Title), misspelled field names fail to compile » ([Validation](https://laravel.com/go/docs/validation)). Documentation 0.x consultée le 3 décembre 2026.

## Pièges fréquents

- **Un décodeur qui panique** sur une entrée vide ou une ligne courte : vérifie les longueurs avant d'indexer.
- **Relire les étiquettes à chaque élément** : lis-les une fois par type.
- **Ajouter à la slice de l'appelant au lieu de la remplacer**, ou la laisser à moitié remplie en cas d'erreur.
- **Une assertion sur le résultat de `MakeFunc`** avec la mauvaise signature : elle compile, et panique.
- **Utiliser la réflexion là où un générique suffit** : plus lent, et sans vérification des types.

## À retenir

- Un encodeur : vérifier la forme, lire les noms sur le type, convertir chaque valeur selon son kind.
- Un décodeur renvoie des erreurs situées, jamais de panique.
- `MakeFunc` et `Call` fabriquent et appellent des fonctions, au prix de vérifications à l'exécution.
- Pas de méthodes créées par réflexion, donc pas d'interface implémentée dynamiquement.
- Génériques d'abord ; réflexion pour les structures et les signatures inconnues.

## Pour aller plus loin

- [reflect.MakeFunc et son exemple de fonction swap](https://pkg.go.dev/reflect#MakeFunc)
- [Le paquet encoding/csv](https://pkg.go.dev/encoding/csv)
- [Le code de encoding/json, pour voir un encodeur par réflexion de production](https://cs.opensource.google/go/go/+/master:src/encoding/json/encode.go)

> **Source :** *Learning Go*, 2e éd., chapitre 16, pages 441 à 449.
