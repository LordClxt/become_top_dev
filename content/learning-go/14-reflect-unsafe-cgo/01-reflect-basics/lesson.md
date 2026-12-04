---
id: go-ch14-l01
title: "reflect : lire les types et les valeurs pendant l'exécution"
source: { chapter: 16, pages: "433-441" }
duration_min: 55
concepts:
  - id: go-reflect-why
    label: "La réflexion sert au code qui reçoit des types qu'il ne connaît pas en compilant : encodeurs, liaison de base de données, configuration. Le reste du temps, un type ou une interface suffit"
  - id: go-reflect-type-kind
    label: "reflect.TypeOf donne le type : Name est son nom (vide pour une slice ou un pointeur), Kind sa nature (struct, ptr, slice, int…), Elem le type contenu ou pointé"
  - id: go-reflect-struct-tags
    label: "Une étiquette de champ est une chaîne clé:\"valeur\" lue par Field(i).Tag.Get ou Tag.Lookup ; go vet signale une étiquette mal formée"
  - id: go-reflect-set
    label: "reflect.ValueOf donne la valeur ; pour la modifier, passe un pointeur et appelle Elem() : CanSet est vrai seulement pour une valeur adressable atteinte sans champ non exporté"
  - id: go-reflect-make
    label: "reflect.New, MakeSlice, MakeMap et Append créent des valeurs d'un type connu seulement à l'exécution ; reflect.TypeFor[T]() donne un reflect.Type sans valeur"
  - id: go-reflect-nil
    label: "IsValid détecte l'interface nil ; IsNil ne s'appelle que sur les kinds qui peuvent être nil, sinon il panique"
glossary:
  - term: "réflexion"
    definition: "Capacité d'un programme à examiner les types et les valeurs qu'il manipule pendant son exécution, et à les modifier ou en créer, avec le paquet reflect."
  - term: "kind"
    definition: "Nature d'un type pour reflect : struct, pointer, slice, map, int, string… Deux types nommés différents, comme Celsius et float64, ont le même kind."
  - term: "étiquette de champ"
    definition: "Chaîne placée entre accents graves après un champ de structure, comme `json:\"name\"`. Le compilateur la garde sans l'interpréter ; un paquet la lit par réflexion."
  - term: "valeur adressable"
    definition: "Valeur qui désigne un emplacement en mémoire, comme une variable ou le champ d'une structure atteinte par un pointeur. Une copie ne l'est pas."
visuals: [go-ch14-settable]
labs: [go-ch14-l01-lab-env-binder, go-ch14-l01-lab-reflect-panics]
xp: 80
checkpoints:
  - id: c1
    type: code-output
    prompt: "Qu'affiche ce programme ?"
    code: |
      package main

      import (
      	"fmt"
      	"reflect"
      )

      type Celsius float64
      type Reading struct{ T Celsius }

      func main() {
      	var r Reading
      	t := reflect.TypeOf(&r)
      	fmt.Println(t.Name() == "", t.Kind())
      	fmt.Println(t.Elem().Name(), t.Elem().Kind())
      	f := t.Elem().Field(0)
      	fmt.Println(f.Type.Name(), f.Type.Kind())
      }
    answer: "true ptr\nReading struct\nCelsius float64"
    explanation: "Un type pointeur n'a pas de nom : Name renvoie une chaîne vide, et le kind est ptr. Elem donne le type pointé, Reading, de kind struct. Le champ T a pour nom Celsius et pour kind float64 : le nom vient de la déclaration, le kind du type sous-jacent. Vérifié avec Go 1.27."
    concept: go-reflect-type-kind
  - id: c2
    type: single
    prompt: "Pour ce champ, que renvoie `field.Tag.Get(\"json\")` ?\n\n```go\nEmail string `json: \"email\"`\n```"
    choices:
      - "\"email\""
      - "\" email\""
      - "\"\", et go vet signale l'étiquette"
      - "Le programme ne compile pas"
    answer: 2
    explanation: "La syntaxe est clé:\"valeur\" sans espace après les deux-points. Avec l'espace, Get ne trouve rien et renvoie une chaîne vide : encoding/json utilisera alors le nom Email. Le compilateur accepte n'importe quelle chaîne ; c'est go vet qui affiche « struct field tag `json: \"email\"` not compatible with reflect.StructTag.Get: bad syntax for struct tag value ». Vérifié avec Go 1.27."
    concept: go-reflect-struct-tags
  - id: c3
    type: code-output
    prompt: "Qu'affiche ce programme ?"
    code: |
      package main

      import (
      	"fmt"
      	"reflect"
      )

      func main() {
      	x := 10
      	v := reflect.ValueOf(x)
      	fmt.Println(v.CanSet())
      	p := reflect.ValueOf(&x).Elem()
      	fmt.Println(p.CanSet())
      	p.SetInt(20)
      	fmt.Println(x, v.Int())
      }
    answer: "false\ntrue\n20 10"
    explanation: "ValueOf(x) reçoit une copie de x : la modifier n'aurait aucun effet, donc CanSet est faux. ValueOf(&x).Elem() désigne la variable elle-même : SetInt la change. v garde la copie faite avant, 10. Vérifié avec Go 1.27."
    concept: go-reflect-set
  - id: c4
    type: multiple
    prompt: "Avec `type S struct { N int; n int }` et `var s S`, lesquels de ces appels paniquent ?"
    choices:
      - "reflect.ValueOf(s).Field(0).SetInt(1)"
      - "reflect.ValueOf(&s).Elem().Field(0).SetInt(1)"
      - "reflect.ValueOf(&s).Elem().Field(1).SetInt(1)"
      - "reflect.ValueOf(&s).Field(0)"
    answer: [0, 2, 3]
    explanation: "Le premier modifie le champ d'une copie : « using unaddressable value ». Le troisième vise un champ non exporté : « using value obtained using unexported field ». Le quatrième appelle Field sur un pointeur, qui n'a pas de champs : il manque Elem(). Seul le deuxième est valide. Vérifié avec Go 1.27."
    concept: go-reflect-set
  - id: c5
    type: single
    prompt: "Tu dois créer, par réflexion, une slice vide du type d'élément d'un champ `[]time.Duration` que tu ne connais qu'à l'exécution par sa variable `ft reflect.Type`. Quelle expression ?"
    choices:
      - "reflect.MakeSlice(ft, 0, 0)"
      - "reflect.MakeSlice(ft.Elem(), 0, 0)"
      - "reflect.New(ft).Elem().Len()"
      - "reflect.ValueOf([]any{})"
    answer: 0
    explanation: "MakeSlice reçoit le type de la slice elle-même, ici ft, de kind slice. Lui passer ft.Elem(), time.Duration, panique : ce n'est pas un type slice. reflect.New(ft).Elem() donnerait une slice nil, et []any n'a pas le bon type."
    concept: go-reflect-make
  - id: c6
    type: code-output
    prompt: "Qu'affiche ce programme ?"
    code: |
      package main

      import (
      	"fmt"
      	"reflect"
      )

      func main() {
      	var p *int
      	var a any = p
      	fmt.Println(a == nil, reflect.ValueOf(a).IsNil(), reflect.ValueOf(nil).IsValid())
      }
    answer: "false true false"
    explanation: "a contient un type (*int) et une valeur nil : l'interface n'est pas nil, d'où false. reflect.ValueOf(a) a le kind ptr, et IsNil dit vrai. reflect.ValueOf(nil) est la Value zéro : IsValid renvoie false. Vérifié avec Go 1.27."
    concept: go-reflect-nil
---

## Vingt fois le même bloc

Relay lit sa configuration dans l'environnement. Au début, il y avait trois réglages et trois blocs comme celui-ci :

```go
if v, ok := os.LookupEnv("RELAY_PORT"); ok {
	n, err := strconv.Atoi(v)
	if err != nil {
		return fmt.Errorf("RELAY_PORT=%q: %w", v, err)
	}
	cfg.Port = n
}
```

Aujourd'hui, il y en a vingt. Le dix-neuvième a oublié le `return`, et une faute de frappe dans `RELAY_TIMOUT` a fait tourner la production deux semaines avec le délai par défaut. Les vingt blocs font la même chose : seuls le nom de la variable, le champ et la conversion changent.

On voudrait écrire **une** fonction qui reçoit n'importe quelle structure, regarde ses champs, et les remplit. Mais une fonction Go ordinaire doit connaître ses types en compilant. Le paquet **`reflect`** lève cette limite : il permet de **regarder un type et une valeur pendant l'exécution**, et de les modifier.

C'est ce que font déjà `encoding/json`, `fmt`, `database/sql` ou `text/template` : ils travaillent sur **tes** types, qu'ils ne connaissaient pas quand ils ont été écrits. Le livre est clair : c'est un outil pour les frontières de ton programme, là où les données entrent et sortent. Le reste du temps, un type précis, une interface ou un générique fait mieux.

## Une interface contient un type et une valeur

L'intuition d'abord. Une variable de type `any` contient deux choses : **quel type** elle contient, et **la valeur**. `reflect` ouvre cette boîte :

- `reflect.TypeOf(v)` renvoie un **`reflect.Type`** : la description du type ;
- `reflect.ValueOf(v)` renvoie une **`reflect.Value`** : la valeur, accompagnée de son type.

Comme les deux fonctions reçoivent un `any`, ce qu'elles voient est **une copie** de ce que tu leur passes. Retiens-le : c'est la clé de la partie « modifier ».

## Le type : Name, Kind et Elem

Un `reflect.Type` répond à deux questions différentes :

| Méthode | Question | `Celsius` (`type Celsius float64`) | `[]int` | `*Reading` |
|---|---|---|---|---|
| `Name()` | Comment s'appelle ce type ? | `"Celsius"` | `""` | `""` |
| `Kind()` | De quelle nature est-il ? | `reflect.Float64` | `reflect.Slice` | `reflect.Pointer` |

Les types sans nom (slices, maps, pointeurs, structures anonymes) renvoient une chaîne vide. Le **kind** est ce que ton code teste presque toujours : deux types nommés différemment, `Celsius` et `float64`, se traitent de la même façon. Le livre prévient : appeler une méthode qui n'a pas de sens pour ce kind **panique**. `NumField` sur un pointeur, `Elem` sur un `int` : tu dois toujours tester le kind d'abord.

**`Elem()`** donne le type contenu : le type pointé par un pointeur, le type des éléments d'une slice, d'un tableau, d'un canal ou d'une map.

::checkpoint{id="c1"}

## Les champs et leurs étiquettes

Pour un type de kind `Struct`, `NumField()` donne le nombre de champs et `Field(i)` une **`reflect.StructField`** : son nom (`Name`), son type (`Type`), son **étiquette** (`Tag`), et `IsExported()`.

Une étiquette est une simple chaîne, rangée par le compilateur sans qu'il l'interprète :

```go
type User struct {
	Name  string `json:"name" db:"user_name"`
	Age   int    `json:"age,omitempty"`
}
```

La convention : des paires **`clé:"valeur"`**, séparées par des espaces. `Tag.Get("db")` renvoie `"user_name"`, et `""` si la clé n'existe pas ; `Tag.Lookup("db")` renvoie en plus un booléen, pour distinguer « absente » de « vide ». Ce qui vient après une virgule, comme `omitempty`, est une convention de chaque paquet : `Get` te renvoie `"age,omitempty"`, à toi de découper.

::checkpoint{id="c2"}

> **Sous le capot :** vérifié avec Go 1.27. Le compilateur accepte n'importe quelle chaîne comme étiquette. C'est l'analyseur `structtag` de `go vet` qui vérifie la syntaxe `clé:"valeur"`, et signale aussi deux champs qui demandent le même nom JSON (« struct field B repeats json tag "a" »). Attention : `go test` ne lance qu'un sous-ensemble de `go vet`, sans `structtag`. Lance `go vet ./...` toi-même, ou dans ta CI.

## La valeur : lire, puis modifier

`reflect.ValueOf(v)` donne une `Value`. Elle a les mêmes `Type()` et `Kind()`, et des méthodes pour **lire** : `Int()`, `String()`, `Bool()`, `Float()`, `Len()`, `Index(i)`, `Field(i)`, `MapIndex(k)`… Et `Interface()` rend la valeur sous forme de `any`, à convertir avec une assertion de type.

Pour **modifier**, il y a `SetInt`, `SetString`, `Set(autreValue)`, `SetZero()`… mais la règle que *The Laws of Reflection* résume ainsi s'applique : « To modify a reflection object, the value must be settable ». Une valeur est **modifiable** si :

1. elle est **adressable** : elle désigne un emplacement en mémoire, pas une copie. Concrètement : tu passes un **pointeur** à `ValueOf`, puis tu appelles **`Elem()`** ;
2. et tu ne l'as pas atteinte par un **champ non exporté**. `reflect` respecte la visibilité des paquets : il te laisse lire un champ non exporté, pas l'écrire, ni même le rendre par `Interface()`.

`CanSet()` répond avant que tu essaies. Choisis une expression ci-dessous et regarde ce que donne `SetInt(20)` :

::visual{id="go-ch14-settable"}

::checkpoint{id="c3"}

C'est la même règle que pour une fonction ordinaire : pour qu'une fonction modifie ta variable, tu lui passes un pointeur. `json.Unmarshal(data, &cfg)` exige `&cfg` pour cette raison.

::checkpoint{id="c4"}

Un type nommé se modifie selon son kind : `SetInt` fonctionne sur un `time.Duration`, de kind `int64`. Mais `Set` exige exactement le même type : `Set(reflect.ValueOf(int64(5)))` sur un `time.Duration` panique avec « value of type int64 is not assignable to type time.Duration ».

## Créer des valeurs

Quand ton code ne connaît un type qu'à l'exécution, il peut quand même en fabriquer des valeurs :

| Fonction | Crée | Équivalent ordinaire |
|---|---|---|
| `reflect.New(t)` | un pointeur vers une valeur zéro de type `t` | `new(T)` |
| `reflect.MakeSlice(t, len, cap)` | une slice, `t` étant le type de la slice | `make([]E, len, cap)` |
| `reflect.MakeMap(t)` | une map | `make(map[K]V)` |
| `reflect.Append(s, v)` | une slice allongée | `append(s, v)` |

Il faut parfois un `reflect.Type` sans avoir de valeur sous la main. Le livre montre l'astuce historique, `reflect.TypeOf((*string)(nil)).Elem()`, qui marche aussi pour un type interface. Depuis Go 1.22, **`reflect.TypeFor[string]()`** fait la même chose, en plus lisible.

```go
sv := reflect.MakeSlice(reflect.TypeFor[[]string](), 0, 10)
s := reflect.New(reflect.TypeFor[string]()).Elem() // une string modifiable
s.SetString("hello")
sv = reflect.Append(sv, s)
names := sv.Interface().([]string) // [hello], len 1, cap 10
```

::checkpoint{id="c5"}

## Nil, zéro, invalide

Le livre consacre un passage à une question piège : « cette valeur est-elle nil ? ». Une interface qui contient un pointeur nil **n'est pas** nil (tu l'as vu au module sur les interfaces). `reflect` permet de regarder dedans, avec deux méthodes :

- **`IsValid()`** est faux pour la `Value` zéro, celle que renvoie `reflect.ValueOf(nil)`. Presque toutes ses méthodes paniquent ;
- **`IsNil()`** ne s'appelle que sur les kinds qui peuvent être nil : pointeur, slice, map, fonction, canal, interface. Sur un `int` ou une structure, il panique.

D'où la fonction du livre :

```go
func hasNoValue(i any) bool {
	iv := reflect.ValueOf(i)
	if !iv.IsValid() {
		return true
	}
	switch iv.Kind() {
	case reflect.Pointer, reflect.Slice, reflect.Map, reflect.Func, reflect.Interface:
		return iv.IsNil()
	default:
		return false
	}
}
```

Le livre n'y met pas `reflect.Chan`, qui peut pourtant être nil : ajoute-le si ton code reçoit des canaux. Et `IsZero()` répond à une autre question, « est-ce la valeur zéro de son type ? » : vrai pour `0` et pour une slice nil, faux pour `[]int{}`.

::checkpoint{id="c6"}

> **Sous le capot :** vérifié avec Go 1.27. `unsafe.Sizeof` d'un `any` vaut 16 octets sur une machine 64 bits : deux mots, l'un qui désigne le type, l'autre la donnée. `reflect.TypeOf` lit le premier mot, `reflect.ValueOf` les deux. C'est pourquoi une interface qui contient un `*int` nil n'est pas nil : son mot de type est rempli.

## Le lab : lire l'environnement une fois pour toutes

Tu as tout ce qu'il faut pour remplacer les vingt blocs de Relay par une fonction `Bind(&cfg, os.LookupEnv)`. Elle vérifie que la destination est un pointeur vers une structure, parcourt les champs du **type** pour lire les étiquettes, et écrit dans la **valeur** obtenue par `Elem()`. Le cas de `time.Duration` te forcera à distinguer le type du kind.

Le lab de débogage, ensuite, reprend une à une les paniques de cette leçon.

> **Si tu viens de Java/Groovy :** `reflect.TypeOf(x)` est le `x.getClass()` de Java, et `Type.Field(i)` le `getDeclaredFields()`. Mais il n'existe pas de `setAccessible(true)` : un champ non exporté reste en lecture seule pour `reflect`. Les étiquettes ressemblent aux annotations (`@Column(name = "user_name")`, `@JsonProperty`), en beaucoup plus simple : une chaîne, sans type, sans politique de rétention, sans processeur au moment de la compilation. Et rien n'équivaut au `methodMissing` ou à l'`ExpandoMetaClass` de Groovy : la réflexion Go lit et modifie des valeurs, elle n'ajoute pas de méthodes à un type.

> **Dans Laravel Go :** la lecture d'une ligne de base dans tes structures suit exactement ces règles. « Laravel matches each field to the column with the field's name in snake case, so CreatedAt reads created_at and UserID reads user_id. A db tag names another column, and db:"-" skips the field. » La documentation prévient aussi du piège des noms : « Watch for names that Go capitalizes inside a word: GitHubLogin reads git_hub_login unless a tag says github_login. The db and json tags are separate, so a struct that you return as JSON needs both. » ([Database](https://laravel.com/go/docs/database)). Documentation 0.x consultée le 3 décembre 2026.

## Pièges fréquents

- **Appeler une méthode qui ne correspond pas au kind** : `NumField` sur un pointeur, `Elem` sur un `int`, `IsNil` sur une structure. Teste le kind d'abord.
- **Passer une valeur au lieu d'un pointeur** quand tu veux modifier : `using unaddressable value`.
- **Oublier `Elem()`** après `ValueOf(&x)`.
- **Écrire dans un champ non exporté** : `reflect` refuse.
- **Tester `Name()` au lieu de `Kind()`** : un `type Token string` a le nom `Token`, mais le kind `string`.
- **Une étiquette avec une espace** après les deux-points : ignorée sans erreur à l'exécution ; lis les avertissements de `go vet`.

## À retenir

- `TypeOf` donne le type (`Name`, `Kind`, `Elem`, `Field`), `ValueOf` la valeur.
- Le kind décide de ce que tu peux faire ; un mauvais appel panique.
- Les étiquettes `clé:"valeur"` se lisent avec `Tag.Get` ou `Tag.Lookup`.
- Pour modifier : un pointeur, `Elem()`, un champ exporté. `CanSet()` le confirme.
- `New`, `MakeSlice`, `MakeMap`, `Append` et `TypeFor` créent des valeurs de types connus à l'exécution.
- `IsValid` pour l'interface nil, `IsNil` seulement sur les kinds qui peuvent l'être.

## Pour aller plus loin

- [La documentation du paquet reflect](https://pkg.go.dev/reflect)
- [The Laws of Reflection, sur le blog Go](https://go.dev/blog/laws-of-reflection)
- [Les étiquettes dans la spécification du langage (Struct types)](https://go.dev/ref/spec#Struct_types)

> **Source :** *Learning Go*, 2e éd., chapitre 16, pages 433 à 441.
