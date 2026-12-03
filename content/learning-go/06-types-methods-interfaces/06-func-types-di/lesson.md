---
id: go-ch06-l06
title: "Types fonction et injection de dépendances"
source: { chapter: 7, pages: "197-203" }
duration_min: 45
concepts:
  - id: go-func-type-method
    label: "Un type fonction peut avoir des méthodes : type HandlerFunc func(…) avec ServeHTTP qui appelle f ; c'est l'adaptateur qui transforme une simple fonction en valeur qui satisfait une interface"
  - id: go-func-or-interface
    label: "Un paramètre fonction suffit pour un seul comportement sans état ; une interface convient quand il y a plusieurs méthodes, un état, ou plusieurs implémentations à nommer"
  - id: go-dependency-injection
    label: "Injecter une dépendance : la recevoir en paramètre du constructeur, sous forme d'interface déclarée par le code qui l'utilise, au lieu de la créer ou de la lire dans une variable globale"
  - id: go-manual-wiring
    label: "En Go, on câble les dépendances à la main dans main (ou un constructeur racine) : pas de conteneur ; des outils comme Wire génèrent ce code de câblage"
glossary:
  - term: "injection de dépendances"
    definition: "Fournir à un composant ce dont il dépend (stockage, logger, horloge) de l'extérieur, au lieu qu'il le crée lui-même : on peut alors lui passer un faux en test."
  - term: "adaptateur"
    definition: "Type qui fait passer une valeur pour une autre interface ; en Go, souvent un type fonction avec une méthode qui l'appelle."
  - term: "faux (fake)"
    definition: "Implémentation simplifiée d'une dépendance, écrite pour les tests : une map à la place d'une base, une horloge figée à la place de time.Now."
visuals: []
labs: [go-ch06-l06-lab-retry-service]
xp: 45
checkpoints:
  - id: c1
    type: code-output
    prompt: "Un type fonction qui satisfait une interface, et une chaîne de transformations. Qu'affiche le programme ?"
    code: |
      package main

      import (
      	"fmt"
      	"strings"
      )

      type Transformer interface{ Transform(s string) string }

      type TransformerFunc func(string) string

      func (f TransformerFunc) Transform(s string) string { return f(s) }

      type chain []Transformer

      func (c chain) Transform(s string) string {
      	for _, t := range c {
      		s = t.Transform(s)
      	}
      	return s
      }

      func main() {
      	var t Transformer = chain{
      		TransformerFunc(strings.TrimSpace),
      		TransformerFunc(strings.ToUpper),
      		TransformerFunc(func(s string) string { return s + "!" }),
      	}
      	fmt.Println(t.Transform("  relay "))
      }
    answer: "RELAY!"
    explanation: "TransformerFunc(strings.ToUpper) est une conversion : la fonction devient une valeur de type TransformerFunc, qui a la méthode Transform. chain satisfait aussi Transformer : une chaîne de transformations est elle-même une transformation."
    concept: go-func-type-method
  - id: c2
    type: single
    prompt: "La fonction de tri des jobs de Relay doit recevoir la règle de comparaison. Paramètre fonction ou interface ?"
    choices:
      - "Une interface Comparator avec une méthode Less, déclarée dans un package à part"
      - "Un paramètre fonction : less func(a, b Job) bool, un seul comportement, sans état"
      - "Une variable globale que l'appelant modifie avant l'appel"
      - "Un any que la fonction teste avec un type switch"
    answer: 1
    explanation: "Un seul comportement, sans état ni configuration : une fonction suffit, et l'appelant peut passer une fonction anonyme. C'est le choix de la bibliothèque standard : sort.Slice prend une fonction less, slices.SortFunc une fonction de comparaison. Une interface devient utile quand il y a plusieurs méthodes ou un état à porter."
    concept: go-func-or-interface
  - id: c3
    type: code-output
    prompt: "Un service qui reçoit son horloge au lieu d'appeler time.Now. Qu'affiche le programme ?"
    code: |
      package main

      import "fmt"

      type Clock interface{ Hour() int }

      type fixed int

      func (f fixed) Hour() int { return int(f) }

      type Greeter struct{ clock Clock }

      func NewGreeter(c Clock) Greeter { return Greeter{clock: c} }

      func (g Greeter) Greet() string {
      	if g.clock.Hour() < 18 {
      		return "bonjour"
      	}
      	return "bonsoir"
      }

      func main() {
      	fmt.Println(NewGreeter(fixed(9)).Greet(), NewGreeter(fixed(20)).Greet())
      }
    answer: "bonjour bonsoir"
    explanation: "Greeter ne sait pas d'où vient l'heure : il la demande à la Clock qu'on lui a donnée. En test, une horloge figée rend le résultat certain, sans attendre 18 heures."
    concept: go-dependency-injection
---

## Pourquoi c'est important

Le service de Relay qui relance les jobs en échec ressemble à ceci : il lit les jobs dans une variable globale connectée à la base au démarrage, écrit ses messages avec `log.Printf`, et horodate avec `time.Now()`. Pour le tester, il faut une vraie base, on ne peut pas vérifier ce qui est logué, et le test qui contrôle la date de relance échoue une fois sur mille, quand la seconde change entre deux lignes.

Le code n'est pas faux, il est **impossible à isoler**. La solution tient en une phrase : le service **reçoit** ce dont il dépend, au lieu d'aller le chercher. C'est l'injection de dépendances. En Spring, un conteneur le fait pour toi ; en Go, les interfaces implicites (leçon 4) la rendent si simple qu'on la fait à la main.

## Des méthodes sur un type fonction

Une méthode peut se déclarer sur n'importe quel type déclaré dans ton package, y compris un **type fonction**. La bibliothèque standard s'en sert pour son serveur HTTP :

```go
type Handler interface {
	ServeHTTP(ResponseWriter, *Request)
}

type HandlerFunc func(ResponseWriter, *Request)

func (f HandlerFunc) ServeHTTP(w ResponseWriter, r *Request) {
	f(w, r)
}
```

`HandlerFunc` est un **adaptateur** : une simple fonction, convertie avec `http.HandlerFunc(maFonction)`, devient une valeur qui a la méthode `ServeHTTP`, donc un `http.Handler`. Le serveur ne manipule que des `Handler` ; toi, tu écris des fonctions, ou des structs quand il te faut un état. Les deux passent par la même interface.

::checkpoint{id="c1"}

## Fonction ou interface ?

Pour passer un comportement à une fonction, deux choix :

- un **paramètre fonction** (`less func(a, b Job) bool`) quand il n'y a qu'**un** comportement, sans état : l'appelant écrit une fonction anonyme sur place ;
- une **interface** quand il y a **plusieurs méthodes**, un **état** à garder entre les appels (une connexion, un cache, un compteur), ou des implémentations qu'on veut **nommer** et documenter.

Avec l'adaptateur `XxxFunc`, on peut offrir les deux : l'interface pour les cas riches, la conversion d'une fonction pour les cas simples.

::checkpoint{id="c2"}

## Injecter les dépendances

Reprenons le service de relance. Chaque dépendance devient une **interface déclarée par le service**, avec les seules méthodes qu'il utilise (leçon 4), et arrive par le **constructeur** :

```go
type JobStore interface {
	Get(id string) (Job, bool)
	Save(j Job) error
}

type Logger interface {
	Log(msg string)
}

type Service struct {
	store JobStore
	log   Logger
	now   func() time.Time
}

func NewService(store JobStore, log Logger, now func() time.Time) *Service {
	return &Service{store: store, log: log, now: now}
}
```

Le service ne crée plus rien et ne lit plus aucune variable globale. En production, `main` lui passe le vrai stockage, un logger qui écrit sur la sortie standard et `time.Now`. En test, on lui passe une map, un logger qui garde les messages dans une slice et une horloge figée. Aucun de ces types n'a besoin de connaître l'interface du service : ils la satisfont implicitement.

::checkpoint{id="c3"}

Pour le logger, l'adaptateur évite d'écrire un type complet quand une fonction suffit :

```go
type LoggerFunc func(msg string)

func (f LoggerFunc) Log(msg string) { f(msg) }

svc := NewService(store, LoggerFunc(func(m string) { log.Println(m) }), time.Now)
```

## Câbler dans main

Toutes ces dépendances se construisent **une fois**, au démarrage, et se branchent les unes dans les autres dans `main` (ou dans une fonction `run` appelée par `main`) :

```go
func main() {
	store := sqlstore.Open(os.Getenv("DATABASE_URL"))
	logger := LoggerFunc(func(m string) { log.Println(m) })
	svc := NewService(store, logger, time.Now)
	api := NewAPI(svc, logger)
	log.Fatal(http.ListenAndServe(":8080", api))
}
```

C'est du code banal, et c'est voulu : on lit en un coup d'œil qui dépend de quoi. Pas de conteneur, pas d'annotation, pas de réflexion. Sur une très grosse application, ce câblage devient long ; l'outil **Wire** de Google le **génère** à partir des constructeurs, à la compilation, sans conteneur à l'exécution.

**Compromis de production.** Ne crée pas d'interface pour chaque dépendance par principe : un type concret (`*billing.Client`) est plus simple à lire et à suivre dans un éditeur. Introduis l'interface quand tu as besoin d'un faux en test ou d'une deuxième implémentation. Et évite les variables globales pour les dépendances : deux tests qui tournent en parallèle se marcheraient dessus.

> **Sous le capot :** la méthode `ServeHTTP` de `HandlerFunc` fait exactement une ligne dans `net/http/server.go` : `f(w, r)`. Une valeur de fonction occupe un seul mot (`unsafe.Sizeof` donne 8) : un pointeur vers une petite structure qui contient l'adresse du code et, pour une fermeture, les variables capturées. Ranger `http.HandlerFunc(hello)` dans une interface ne coûte donc aucune allocation quand `hello` est une fonction déclarée au niveau du package (0 allocation mesurée), mais une fermeture qui capture une variable doit être créée sur le tas (1 allocation). Autre conséquence : les fonctions ne sont pas comparables. `g == f` ne compile pas (« func can only be compared to nil »), et comparer deux interfaces qui contiennent des `HandlerFunc` panique : « comparing uncomparable type http.HandlerFunc ». Vérifié avec Go 1.27.

> **Si tu viens de Java/Groovy :** `HandlerFunc` joue le rôle d'une interface fonctionnelle Java (`Function<T, R>`, `Runnable`) : une lambda Java devient un objet qui implémente une interface à une méthode. En Go, c'est explicite (on convertit avec `HandlerFunc(f)`) et l'interface peut avoir un nom métier. Pour l'injection, Spring construit le graphe d'objets à l'exécution à partir de `@Autowired`, `@Component` et de la réflexion, et Grails injecte les services par nom de propriété. Go n'a ni l'un ni l'autre : l'injection par constructeur, que Spring recommande aussi, est la seule forme, et c'est `main` qui joue le rôle du conteneur.

> **Dans Laravel Go :** un middleware est un type qui a une méthode `Handle(r *web.Request, next web.Next) *web.Response`, et pour un middleware court, on écrit une fonction qu'on « convertit avec `web.MiddlewareFunc` », par exemple `web.MiddlewareFunc(noIndex)` ([Middleware](https://laravel.com/go/docs/middleware)) : c'est exactement le motif `HandlerFunc`. La même page montre une conséquence de la non-comparabilité des fonctions : pour exclure d'une route un middleware écrit comme une fonction, on reconvertit la même fonction, car `Without` « compare les middlewares par type ». Côté dépendances, une application range ses clients partagés dans une struct `Services`, construite une fois au démarrage par `services.New`, et non dans des variables globales, pour que « chaque test construise ses propres Services isolés » ; la doc conseille de commencer par des types concrets (`*billing.Client`) et de passer à une interface quand il y a plusieurs implémentations ou qu'on veut un faux en mémoire dans les tests ([Services](https://laravel.com/go/docs/services)). Documentation 0.x consultée le 3 décembre 2026.

## Pièges fréquents

- **Créer les dépendances dans le constructeur** (`sql.Open` dans `NewService`) : impossible à remplacer en test.
- **Des variables globales pour les dépendances** : tests non isolés, ordre d'initialisation fragile.
- **Une interface par type, « au cas où »** : une indirection sans bénéfice ; attends d'en avoir besoin.
- **Appeler `time.Now()` directement dans la logique** : les tests deviennent dépendants de l'heure.
- **Comparer des fonctions** pour retrouver un handler ou un middleware : ne compile pas, ou panique à travers une interface.

## À retenir

- Un type fonction avec une méthode (`HandlerFunc`) adapte une fonction à une interface.
- Paramètre fonction pour un comportement simple ; interface pour plusieurs méthodes ou un état.
- Injecter, c'est recevoir ses dépendances par le constructeur, sous forme d'interfaces déclarées par celui qui les utilise.
- On câble tout à la main dans `main` ; Wire peut générer ce code.
- Types concrets d'abord, interface quand il faut un faux ou une deuxième implémentation.

## Pour aller plus loin

- [La documentation de `http.HandlerFunc`](https://pkg.go.dev/net/http#HandlerFunc)
- [Effective Go : interfaces et méthodes sur tout type](https://go.dev/doc/effective_go#interface_methods)
- [Le blog Go : Wire, l'injection de dépendances à la compilation](https://go.dev/blog/wire)
- [Dave Cheney : SOLID Go Design](https://dave.cheney.net/2016/08/20/solid-go-design)
- [Guide de style Google : interfaces](https://google.github.io/styleguide/go/best-practices#interfaces)

> **Source :** *Learning Go*, 2e éd., chapitre 7, pages 197 à 203.
