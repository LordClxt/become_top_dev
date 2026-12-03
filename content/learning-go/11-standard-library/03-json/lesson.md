---
id: go-ch11-l03
title: "encoding/json : étiquettes, flux et formats sur mesure"
source: { chapter: 13, pages: "351-359" }
duration_min: 50
concepts:
  - id: go-json-struct-tags
    label: "Les étiquettes de struct (json:\"nom,omitempty\") disent comment nommer, omettre ou ignorer (-) un champ ; seuls les champs exportés sont traités ; go vet vérifie leur syntaxe, pas le compilateur"
  - id: go-json-marshal
    label: "json.Marshal produit des octets à partir d'une valeur, json.Unmarshal remplit une valeur passée par pointeur ; à la lecture, les noms sont comparés sans tenir compte de la casse et les champs inconnus sont ignorés"
  - id: go-json-streams
    label: "json.Decoder lit depuis un io.Reader et json.Encoder écrit vers un io.Writer, valeur par valeur : parfait pour un flux NDJSON ou un corps HTTP, sans tout charger en mémoire"
  - id: go-json-custom-marshal
    label: "Un type qui implémente json.Marshaler et json.Unmarshaler contrôle son format ; un type local (type dup Order) évite la récursion, et une struct qui l'intègre ne redéfinit que les champs à changer"
  - id: go-json-wire-types
    label: "Pour isoler la logique métier du format d'échange, on garde deux structs (une pour le JSON, une pour le domaine) et on copie de l'une à l'autre ; map[string]any se réserve à l'exploration"
glossary:
  - term: "étiquette de struct"
    definition: "Chaîne entre accents graves après un champ, lue à l'exécution par réflexion : `json:\"id\" db:\"order_id\"`."
  - term: "marshaling"
    definition: "Conversion d'une valeur Go vers un format d'échange (ici JSON). L'inverse est l'unmarshaling."
  - term: "NDJSON"
    definition: "Newline-delimited JSON : un objet JSON complet par ligne, pour transmettre une suite de valeurs en flux."
visuals: []
labs: [go-ch11-l03-lab-order-json]
xp: 50
checkpoints:
  - id: c1
    type: code-output
    prompt: "Qu'affiche ce programme ?"
    code: |
      package main

      import (
      	"encoding/json"
      	"fmt"
      	"time"
      )

      type Job struct {
      	ID       string    `json:"id"`
      	Tags     []string  `json:"tags"`
      	Note     string    `json:"note,omitempty"`
      	Started  time.Time `json:"started,omitempty"`
      	Priority int
      	secret   string
      }

      func main() {
      	b, _ := json.Marshal(Job{ID: "j1", secret: "s"})
      	fmt.Println(string(b))
      }
    answer: '{"id":"j1","tags":null,"started":"0001-01-01T00:00:00Z","Priority":0}'
    explanation: "Une tranche nil s'écrit null. omitempty omet la chaîne vide, mais pas une struct à zéro comme time.Time : il faut omitzero (Go 1.24). Sans étiquette, le nom du champ est repris tel quel. Le champ non exporté est invisible pour encoding/json."
    concept: go-json-struct-tags
  - id: c2
    type: code-output
    prompt: "Le JSON reçu ne suit pas exactement tes noms. Qu'affiche le programme ?"
    code: |
      package main

      import (
      	"encoding/json"
      	"fmt"
      )

      type Job struct {
      	ID       string `json:"id"`
      	Priority int
      }

      func main() {
      	var j Job
      	err := json.Unmarshal([]byte(`{"ID":"j7","PRIORITY":3,"owner":"bob"}`), &j)
      	fmt.Println(j.ID, j.Priority, err)
      }
    answer: "j7 3 <nil>"
    explanation: "encoding/json compare les noms sans tenir compte de la casse et ignore les champs inconnus. Pour refuser un champ inconnu, utilise un Decoder avec DisallowUnknownFields."
    concept: go-json-marshal
  - id: c3
    type: single
    prompt: "Dans `func (o Order) MarshalJSON() ([]byte, error)`, un collègue écrit `return json.Marshal(o)` pour « garder le comportement par défaut ». Que se passe-t-il ?"
    choices:
      - "Le JSON par défaut est produit"
      - "json.Marshal rappelle MarshalJSON, qui rappelle json.Marshal… jusqu'au débordement de pile : « goroutine stack exceeds 1000000000-byte limit »"
      - "Une erreur de compilation"
      - "json.Marshal détecte la boucle et renvoie une erreur"
    answer: 1
    explanation: "Vérifié avec Go 1.27 : le programme s'arrête avec « fatal error: stack overflow ». Convertis d'abord vers un type local, `type dup Order`, qui a les mêmes champs mais aucune méthode."
    concept: go-json-custom-marshal
  - id: c4
    type: single
    prompt: "Un client envoie 50 000 commandes en NDJSON dans le corps d'une requête. Que choisis-tu ?"
    choices:
      - "io.ReadAll(r.Body), puis json.Unmarshal dans un []Order"
      - "json.NewDecoder(r.Body), puis Decode dans une boucle jusqu'à io.EOF, une commande à la fois"
      - "strings.Split sur les retours à la ligne, puis json.Unmarshal sur chaque ligne"
      - "Un map[string]any pour ne pas dépendre du format"
    answer: 1
    explanation: "Le Decoder lit le flux au fur et à mesure : la mémoire reste constante. ReadAll charge tout, et Unmarshal dans un tableau ne lit même pas le NDJSON, qui n'est pas un tableau."
    concept: go-json-streams
  - id: c5
    type: single
    prompt: "Le format de date du partenaire change chaque année. Comment garder ton type Order indépendant du format ?"
    choices:
      - "Mettre une méthode MarshalJSON sur Order"
      - "Changer le type du champ en RFC822ZTime"
      - "Déclarer une struct orderJSON pour l'échange, avec ses étiquettes et ses chaînes, et convertir vers Order dans une fonction"
      - "Utiliser map[string]any partout"
    answer: 2
    explanation: "C'est la conclusion du livre : deux structs, une pour le format d'échange et une pour le métier. La duplication est le prix d'une logique métier qui ne dépend pas du protocole."
    concept: go-json-wire-types
---

## Pourquoi c'est important

Relay reçoit les commandes d'un partenaire en JSON. Au premier essai, toutes les commandes arrivent avec un identifiant vide : les champs Go s'appellent `CustomerID` et le JSON dit `customer_id`. Au deuxième, les dates sont refusées : le partenaire écrit `03 Dec 26 14:05 +0100`. Au troisième, un fichier de 2 Go fait exploser la mémoire.

`encoding/json` règle les trois problèmes, à condition de connaître ses règles : les étiquettes pour les noms, les méthodes `MarshalJSON` et `UnmarshalJSON` pour les formats particuliers, et `json.Decoder` pour les flux.

## Les étiquettes de struct

On décrit la correspondance entre JSON et Go avec des **étiquettes**, des chaînes écrites après chaque champ :

```go
type Order struct {
	ID          string    `json:"id"`
	DateOrdered time.Time `json:"date_ordered"`
	CustomerID  string    `json:"customer_id"`
	Items       []Item    `json:"items"`
}
```

Les règles :

- seuls les champs **exportés** sont lus et écrits. `encoding/json` est un autre paquet : il ne voit pas les champs en minuscule ;
- sans étiquette, le nom du champ Go est utilisé tel quel. Le livre conseille d'écrire l'étiquette même quand les noms coïncident ;
- `json:"-"` ignore le champ ;
- `json:"note,omitempty"` omet le champ quand il est « vide » ;
- `json:"cancelled_at,omitzero"` (Go 1.24, après le livre) omet le champ quand il vaut la valeur zéro de son type, ou quand sa méthode `IsZero()` renvoie `true`.

Attention au mot « vide » : pour `omitempty`, une chaîne vide, `0`, `false`, une tranche ou une map de longueur nulle sont vides, mais **pas une struct à zéro**.

::checkpoint{id="c1"}

Une étiquette n'est qu'une chaîne : le compilateur ne la vérifie pas. `go vet` le fait. Vérifié avec Go 1.27 : `` `json:id` `` (sans guillemets) donne `struct field tag `json:id` not compatible with reflect.StructTag.Get: bad syntax for struct tag value`, et `encoding/json` ignore alors l'étiquette.

Le livre compare les étiquettes aux annotations Java : elles décrivent, mais **ne font rien d'elles-mêmes**. Elles ne sont lues que lorsque tu passes la valeur à une fonction comme `json.Marshal`.

## Marshal et Unmarshal

```go
out, err := json.Marshal(o)          // Go vers JSON
err = json.Unmarshal([]byte(data), &o) // JSON vers Go : un pointeur
```

`Unmarshal` remplit une valeur que tu fournis, comme `Read` remplit ta tranche : tu peux réutiliser la même struct. Il ne touche que les champs présents dans le JSON. Et il est tolérant :

::checkpoint{id="c2"}

Comment `Marshal` lit-il les champs et les étiquettes d'un type qu'il ne connaît pas à la compilation ? Par **réflexion**, que tu étudieras au module 14.

## Flux : Decoder et Encoder

`Marshal` et `Unmarshal` travaillent sur des `[]byte`. Mais les données arrivent d'un fichier, d'une connexion ou d'un corps de requête, donc d'un `io.Reader`. `json.NewDecoder(r)` lit directement depuis le lecteur, et `json.NewEncoder(w)` écrit dans un `io.Writer`.

Ils servent surtout pour les **flux** : plusieurs valeurs JSON à la suite, par exemple une par ligne.

```go
dec := json.NewDecoder(r)
for {
	var o Order
	err := dec.Decode(&o)
	if errors.Is(err, io.EOF) {
		break
	}
	if err != nil {
		return err
	}
	process(o)
}
```

`enc.Encode(v)` écrit une valeur suivie d'un retour à la ligne : une boucle d'`Encode` produit du NDJSON.

::checkpoint{id="c4"}

## Un format sur mesure

`time.Time` s'écrit en RFC 3339 (`2026-12-03T14:05:00+01:00`). Pour un autre format, un type implémente deux interfaces :

```go
type Marshaler interface {
	MarshalJSON() ([]byte, error)
}

type Unmarshaler interface {
	UnmarshalJSON([]byte) error
}
```

Le livre montre deux façons de faire.

**Un type pour le champ.** `type RFC822ZTime struct{ time.Time }` avec les deux méthodes. Simple, mais c'est alors le format JSON qui décide du type de ton champ.

**Des méthodes sur `Order`, sans tout réécrire.** C'est la technique du lab :

```go
func (o Order) MarshalJSON() ([]byte, error) {
	type dup Order
	tmp := struct {
		DateOrdered string `json:"date_ordered"`
		dup
	}{dup: dup(o)}
	tmp.DateOrdered = o.DateOrdered.Format(time.RFC822Z)
	return json.Marshal(tmp)
}
```

Deux idées s'y combinent :

- `type dup Order` crée un type qui a **les mêmes champs, mais pas les méthodes**. Sans lui, `json.Marshal` rappellerait `MarshalJSON` à l'infini ;
- dans la struct anonyme, `DateOrdered` est **moins profond** que le champ du même nom dans `dup` intégré : il le masque. Tous les autres champs viennent de `dup`, avec leurs étiquettes.

::checkpoint{id="c3"}

## Séparer le format du métier

Le livre termine sur un conseil de conception : même avec ces techniques, `Order` reste lié au format du partenaire. Si un deuxième partenaire envoie les dates autrement, il faut un autre type.

La solution la plus robuste : **deux structs**. `orderJSON` reflète le format d'échange, avec ses étiquettes et des chaînes pour les dates. `Order` reflète le métier. Une fonction convertit de l'une à l'autre. C'est un peu de duplication, mais la logique métier ne dépend plus du protocole.

::checkpoint{id="c5"}

`map[string]any` permet de lire n'importe quel JSON, mais tu perds les types : un nombre devient un `float64`, et chaque accès demande une assertion de type. Garde-le pour explorer un format inconnu, puis écris une struct.

> **Sous le capot :** quelques comportements vérifiés avec Go 1.27. Un nombre décimal dans un champ `int` donne `json: cannot unmarshal number 1.5 into Go struct field .N of type int`. Dans une `map[string]any`, `12` devient un `float64`. Pour refuser les champs inconnus, `dec.DisallowUnknownFields()` sur un `Decoder`. Plus récent : le bac à sable compile aussi `encoding/json/v2`, la nouvelle version du paquet, sans aucune option. Ses choix par défaut diffèrent sur des points que ce cours vient de signaler : une tranche nil s'écrit `[]` au lieu de `null`, et les noms sont comparés **en tenant compte** de la casse (`{"ID":"x"}` ne remplit pas un champ étiqueté `id`). Le livre déconseille enfin `encoding/gob` et `net/rpc`, propres à Go : pour appeler un service, préfère un protocole que d'autres langages comprennent, comme gRPC.

> **Si tu viens de Java/Groovy :** `json.Marshal` et `json.Unmarshal` jouent le rôle d'un `ObjectMapper` de Jackson, et l'étiquette `` `json:"customer_id"` `` celui de `@JsonProperty("customer_id")`. Mais il n'y a ni configuration globale, ni module à enregistrer : les règles sont dans le type. Jackson refuse les champs inconnus par défaut (`FAIL_ON_UNKNOWN_PROPERTIES`) ; Go les ignore. `MarshalJSON` correspond à un `JsonSerializer` personnalisé, sans annotation : il suffit que la méthode existe.

> **Dans Laravel Go :** les étiquettes `json` servent dans les deux sens. En sortie : « pass any value to web.JSON. Laravel encodes the value as JSON and sets the Content-Type header to application/json. Structs are encoded by their json tags » ([Responses](https://laravel.com/go/docs/responses)). En entrée, le corps d'une requête se lit « by defining a struct with json tags for the fields you expect, so your handler only sees what it asks for », avec `r.Bind` ou `r.Validate` ; pour un corps JSON dont le niveau supérieur est un tableau, `r.JSON[T]()` décode vers n'importe quel type ([Requests](https://laravel.com/go/docs/requests)). C'est l'idée des deux structs : une struct d'entrée par requête, distincte du modèle. Documentation 0.x consultée le 3 décembre 2026.

## Pièges fréquents

- **Un champ en minuscule** : invisible pour `encoding/json`, sans erreur.
- **`omitempty` sur une struct** comme `time.Time` : sans effet, utilise `omitzero`.
- **Une étiquette mal écrite** : seul `go vet` la signale.
- **`json.Marshal(o)` dans `MarshalJSON`** : récursion infinie ; passe par un type local.
- **`io.ReadAll` puis `Unmarshal` sur un gros flux** : utilise un `Decoder`.

## À retenir

- Les étiquettes nomment (`json:"id"`), omettent (`omitempty`, `omitzero`) ou ignorent (`-`) les champs exportés.
- `Unmarshal` ignore la casse et les champs inconnus.
- `Decoder` et `Encoder` travaillent sur des flux, valeur par valeur.
- `type dup T` plus une struct qui l'intègre : un format sur mesure sans tout réécrire.
- Deux structs, échange et métier, quand le format peut changer.

## Pour aller plus loin

- [La documentation d'encoding/json](https://pkg.go.dev/encoding/json)
- [Le blog Go : JSON and Go](https://go.dev/blog/json)
- [Le blog Go : A new experimental Go API for JSON](https://go.dev/blog/jsonv2-exp)

> **Source :** *Learning Go*, 2e éd., chapitre 13, pages 351 à 359.
