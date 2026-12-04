---
id: go-ch13-l05
title: "Doublures, serveurs de test, tests d'intégration et courses"
source: { chapter: 15, pages: "421-432" }
duration_min: 55
concepts:
  - id: go-test-stub
    label: "Un stub remplace une dépendance définie par une interface et renvoie des réponses prévues ; un mock vérifie en plus les appels reçus. Embarquer l'interface dans le stub évite d'écrire les méthodes inutiles, mais leur appel panique"
  - id: go-test-stub-funcfields
    label: "Un stub dont chaque méthode appelle un champ de type fonction laisse chaque cas d'un test de table choisir son comportement, et enregistrer ce qu'il reçoit"
  - id: go-test-httptest
    label: "httptest.NewServer démarre un vrai serveur HTTP local pour tester un client ; httptest.NewRecorder capture la réponse d'un handler appelé directement"
  - id: go-test-integration
    label: "Les tests d'intégration parlent à de vrais services ; on les isole par une étiquette de compilation (//go:build integration et -tags) ou par une variable d'environnement et t.Skip"
  - id: go-test-race
    label: "go test -race instrumente les accès mémoire et fait échouer le test qui révèle une course ; il ne trouve que les courses qui se produisent pendant l'exécution, et ralentit le programme"
glossary:
  - term: "doublure"
    definition: "Objet qui remplace une vraie dépendance pendant un test (base de données, service distant, horloge). Stubs, mocks et fakes sont des doublures. En anglais : test double."
  - term: "stub"
    definition: "Doublure qui renvoie des valeurs prévues à l'avance pour des entrées données."
  - term: "mock"
    definition: "Doublure qui vérifie que les appels attendus ont lieu, avec les bons arguments et dans le bon ordre."
  - term: "course aux données"
    definition: "Deux goroutines accèdent à la même variable en même temps, l'une au moins en écriture, sans synchronisation. Le résultat dépend du hasard. En anglais : data race."
visuals: []
labs: [go-ch13-l05-lab-test-doubles, go-ch13-l05-lab-racy-stats]
xp: 80
checkpoints:
  - id: c1
    type: code-output
    prompt: "Le livre signale un bug dans GetPetNames. Voici sa boucle, isolée. Qu'affiche ce programme ?"
    code: |
      package main

      import "fmt"

      func main() {
      	pets := []string{"Stampy", "Snowball II"}
      	out := make([]string, len(pets))
      	for _, p := range pets {
      		out = append(out, p)
      	}
      	fmt.Printf("%q %d\n", out, len(out))
      }
    answer: |
      ["" "" "Stampy" "Snowball II"] 4
    explanation: "make([]string, 2) crée deux chaînes vides, et append ajoute après elles. Il fallait make([]string, 0, len(pets)). Le test du livre utilise go-cmp, qui montre ces chaînes vides en trop."
    concept: go-test-stub
  - id: c2
    type: single
    prompt: "`type stub struct{ Entities }` n'implémente que GetPets. Le code testé appelle aussi SaveUser. Que se passe-t-il ?"
    choices:
      - "SaveUser renvoie des valeurs zéro"
      - "Le test ne compile pas"
      - "Une panique : le champ Entities embarqué vaut nil, et l'appel de SaveUser passe par lui"
      - "SaveUser est ignoré"
    answer: 2
    explanation: "Vérifié avec Go 1.27 : « invalid memory address or nil pointer dereference ». Le livre le dit : implémente toutes les méthodes appelées pendant le test."
    concept: go-test-stub
  - id: c3
    type: single
    prompt: "Quelle différence entre un stub et un mock, selon la définition que le livre reprend de Martin Fowler ?"
    choices:
      - "Aucune, ce sont deux noms pour la même chose"
      - "Un stub renvoie une valeur prévue pour une entrée ; un mock vérifie que les appels attendus ont lieu, dans l'ordre, avec les bons arguments"
      - "Un mock est généré, un stub est écrit à la main"
      - "Un stub sert aux tests d'intégration"
    answer: 1
    explanation: "Les deux peuvent s'écrire à la main ou être générés, par exemple avec gomock ou testify."
    concept: go-test-stub
  - id: c4
    type: single
    prompt: "Tu testes un client qui appelle une API de paiement. Que fournit httptest.NewServer ?"
    choices:
      - "Une fausse implémentation de http.Client"
      - "Un vrai serveur HTTP qui écoute sur un port local libre, son URL dans srv.URL et un client configuré dans srv.Client() ; le client testé envoie de vraies requêtes"
      - "Un enregistreur de réponses"
      - "Une connexion à l'API réelle en mode test"
    answer: 1
    explanation: "Le client est testé de bout en bout : encodage, en-têtes, statuts. Pour tester un handler sans réseau, httptest.NewRecorder suffit."
    concept: go-test-httptest
  - id: c5
    type: single
    prompt: "Un fichier de test commence par `//go:build integration`. Que fait `go test ./...` sans option ?"
    choices:
      - "Il lance ses tests, mais en dernier"
      - "Il ne compile pas ce fichier : ses tests ne tournent qu'avec go test -tags integration"
      - "Il échoue"
      - "Il lance ses tests en mode -short"
    answer: 1
    explanation: "Une étiquette de compilation exclut le fichier tant qu'elle n'est pas fournie. L'autre école vérifie une variable d'environnement et appelle t.Skip avec un message qui explique comment lancer le test."
    concept: go-test-integration
  - id: c6
    type: single
    prompt: "Avec -race, un test dont toutes les assertions passent provoque une course entre deux goroutines. Résultat ?"
    choices:
      - "Le test passe, avec un avertissement"
      - "Le test échoue : le détecteur affiche WARNING: DATA RACE et marque le test « race detected during execution of test »"
      - "Le programme s'arrête sans rien dire"
      - "go vet refuse le code"
    answer: 1
    explanation: "Vérifié avec Go 1.27. Sans -race, le compteur du livre donnait 3975 ou 4405 au lieu de 5000 ; et parfois 5000, ce qui laisse passer le bug."
    concept: go-test-race
---

## Le code qui dépend du reste du monde

Les fonctions des leçons précédentes ne dépendaient de rien. Le vrai code de Relay, si : `NotifyDone` lit les abonnés d'un job dans une base, envoie un webhook à chacun, puis écrit dans la base que le job est notifié. Le tester « pour de vrai » demanderait une base, un serveur qui reçoit les webhooks, et des données dans un état connu. Les tests seraient lents, fragiles, et ne sauraient pas provoquer une panne.

La solution repose sur ce que tu as vu au module 6 : si le code dépend d'une **interface** (ou d'un type fonction), le test peut fournir sa propre implémentation. Le livre le résume : quand ton code dépend d'abstractions, il est plus facile à tester.

## Le stub le plus simple

```go
type MathSolver interface {
	Resolve(ctx context.Context, expression string) (float64, error)
}

type MathSolverStub struct{}

func (ms MathSolverStub) Resolve(ctx context.Context, expr string) (float64, error) {
	switch expr {
	case "2 + 2 * 10":
		return 22, nil
	case "( 2 + 2 * 10":
		return 0, errors.New("invalid expression: ( 2 + 2 * 10")
	}
	return 0, nil
}
```

Le test construit `Processor{MathSolverStub{}}` et vérifie ce que fait `Processor` des réponses prévues. Le vrai `MathSolver` est testé à part.

**Une grosse interface ?** Le livre montre une astuce : embarquer l'interface dans la structure du stub. La structure « a » alors toutes les méthodes, et tu n'écris que celles dont le test a besoin.

```go
type GetPetNamesStub struct {
	Entities // l'interface embarquée, qui vaut nil
}

func (ps GetPetNamesStub) GetPets(userID string) ([]Pet, error) { … }
```

::checkpoint{id="c2"}

Et le livre glisse un bug dans le code qu'il teste ainsi :

::checkpoint{id="c1"}

## Le stub à champs de fonctions

Le stub à réponses fixes atteint vite ses limites : deux tests qui veulent des réponses différentes pour la même méthode doivent tout mélanger dans un seul `switch`. La solution du livre : chaque méthode appelle un **champ de type fonction**, que chaque test remplit.

```go
type EntitiesStub struct {
	getUser func(id string) (User, error)
	getPets func(userID string) ([]Pet, error)
}

func (es EntitiesStub) GetPets(userID string) ([]Pet, error) {
	return es.getPets(userID)
}
```

Dans un test de table, la fonction devient une colonne de la table. Et comme c'est une fermeture, elle peut **enregistrer** ce qu'elle reçoit :

```go
var events []Event
sender := SenderStub{send: func(_ context.Context, e Event) error {
	events = append(events, e)
	return nil
}}
```

À la fin, le test compare `events` à la liste attendue. C'est presque un mock, écrit en quelques lignes.

**Stub ou mock ?**

::checkpoint{id="c3"}

Les bibliothèques gomock et testify génèrent ou fournissent des mocks. Pour des interfaces de une à trois méthodes, comme en Go idiomatique, une structure écrite à la main reste souvent la plus lisible.

## httptest : un vrai serveur, en local

Pour tester le client HTTP lui-même, un stub ne suffit plus : c'est l'encodage, les en-têtes et la gestion des statuts qu'il faut vérifier. Le paquet `net/http/httptest` démarre un serveur sur un port libre de la machine :

```go
srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
	if r.URL.Query().Get("expression") != want {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	w.Write([]byte("22"))
}))
defer srv.Close()

rs := RemoteSolver{MathServerURL: srv.URL, Client: srv.Client()}
```

::checkpoint{id="c4"}

Le handler du serveur de test peut vérifier la requête reçue et répondre ce que le cas demande : un 200, un 503, un corps illisible. Un cas qu'aucun service réel ne te laisserait provoquer à la demande.

> **Sous le capot :** vérifié avec Go 1.27, dans le lab de cette leçon. Si le serveur de test décode le corps JSON dans le **même type** `Event` que le client, un mutant qui renomme la balise `json:"job_id"` survit : le client et le test changent ensemble. Décoder le JSON brut dans une `map[string]string` élimine ce mutant. Teste ce que **reçoit** l'autre côté, pas ta propre structure.

Pour tester un **handler** sans réseau, `httptest.NewRecorder()` suffit : tu appelles `handler.ServeHTTP(rec, httptest.NewRequest("GET", "/jobs/7", nil))`, puis tu lis `rec.Code` et `rec.Body`. Tu l'as utilisé au module 11.

## Les tests d'intégration

httptest ne dispense pas de vérifier que tu as bien compris l'API **réelle**. Les tests d'intégration le font, mais ils ont besoin d'un environnement et sont lents. Il faut donc pouvoir les lancer à part. Le livre propose trois solutions.

**1. Une étiquette de compilation**, en première ligne du fichier, séparée de `package` par une ligne vide :

```go
//go:build integration

package solver
```

::checkpoint{id="c5"}

On les lance avec `go test -tags integration ./...`.

**2. Une variable d'environnement**, vérifiée au début de chaque test. Le livre cite Peter Bourgon, qui préfère cette solution parce qu'elle est plus facile à découvrir :

```go
if os.Getenv("RELAY_DB_URL") == "" {
	t.Skip("set RELAY_DB_URL to run the database integration tests")
}
```

**3. `-short`**, avec `if testing.Short() { t.Skip(…) }` dans les tests lents. Le livre le déconseille pour l'intégration : il ne donne que deux niveaux, « lent » n'est pas « dépend d'un service », et il faudrait plutôt une option pour **inclure** les tests longs que pour les exclure.

## Le détecteur de courses

Le livre lance cinq goroutines qui incrémentent chacune 1000 fois le même compteur :

```go
go func() {
	for i := 0; i < 1000; i++ {
		counter++
	}
	wg.Done()
}()
```

Le test attend 5000. Il échoue souvent, avec des valeurs comme 3673, mais **pas toujours**. Un test qui passe parfois sur un code faux est le pire des cas. `go test -race` instrumente chaque accès mémoire et signale la course, avec la pile des deux accès :

```
WARNING: DATA RACE
Read at 0x00c0000961d8 by goroutine 10:
  l5.getCounter.func1()
      /tmp/l5/l5.go:35 +0x3c
Previous write at 0x00c0000961d8 by goroutine 12:
  l5.getCounter.func1()
      /tmp/l5/l5.go:35 +0x4c
```

::checkpoint{id="c6"}

Trois limites, d'après le livre :

- il ne trouve que les courses qui **se produisent** pendant l'exécution : un test qui ne fait pas tourner deux goroutines en même temps ne révèle rien ;
- le programme tourne environ **10 fois plus lentement** : on ne l'active pas toujours, mais toujours en intégration continue ;
- `go build -race` produit un binaire instrumenté, utile pour un test de charge sur un code sans tests.

N'essaie pas de corriger une course avec un `time.Sleep` : la course est toujours là, elle se montre juste moins souvent.

> **Sous le capot :** d'après le README de `runtime/race` dans les sources de Go 1.27, le détecteur repose sur ThreadSanitizer, du projet LLVM. Chaque lecture et écriture passe par une fonction qui garde, pour chaque mot de mémoire, les derniers accès et l'« horloge » de la goroutine qui les a faits. Deux accès dont aucun n'« arrive avant » l'autre (par un verrou, un canal ou un `WaitGroup`) forment une course. Vérifié avec Go 1.27 : le test échoue avec « race detected during execution of test », même si toutes ses assertions passent.

## Le temps qui passe : testing/synctest

Hors du livre, Go 1.25 a stabilisé un outil qui complète les doublures : `testing/synctest`. Dans `synctest.Test(t, func(t *testing.T) { … })`, les goroutines tournent dans une « bulle » dont l'horloge est fictive. Quand toutes les goroutines de la bulle sont bloquées, l'horloge avance directement jusqu'au prochain minuteur.

> **Sous le capot :** vérifié avec Go 1.27. Un `time.Sleep(24 * time.Hour)` dans une bulle se termine instantanément, et `time.Since(start)` y vaut exactement `24h0m0s`. Un test de délai d'expiration n'a plus besoin d'attendre ni de remplacer `time.Now` par une fonction.

> **Si tu viens de Java/Groovy :** pas de Mockito ni de `Mock()` de Spock par défaut. Une interface de deux méthodes et une structure à champs de fonctions remplacent `when(...).thenReturn(...)`, et la fermeture qui enregistre les appels remplace `verify(...)`. `httptest.NewServer` joue le rôle de WireMock ou de MockWebServer d'OkHttp, sans dépendance. Les étiquettes `integration` ressemblent aux `@Tag("integration")` de JUnit 5 ou aux profils Maven Failsafe. Et la JVM n'a pas d'équivalent intégré à `-race` : c'est l'un des vrais avantages de Go.

> **Dans Laravel Go :** la documentation recommande ces trois doublures. Pour un service défini par une interface : « When a service is an interface (like a Geocoder that finds the coordinates of an address), your fake can be a small type of its own that implements the interface. » Pour un SDK qui fait ses propres requêtes : « This test starts a fake provider with the standard library's httptest package ». Le détecteur de courses : « On your CI server, add -race to run your tests with Go's race detector, which finds handlers that share data without a lock. » Et pour le temps, la même idée que synctest, par le contexte : « In your own code, read the time with date.Now(ctx) rather than time.Now(), so tests can move it » ([Testing](https://laravel.com/go/docs/testing)). Documentation 0.x consultée le 3 décembre 2026.

## Pièges fréquents

- **Une interface embarquée dans un stub** dont une méthode non écrite est appelée : panique.
- **Un stub à réponses fixes** partagé par tous les tests, qui grossit à chaque cas.
- **Décoder la requête reçue avec le type du client** : un champ renommé passe inaperçu.
- **`t.Fatal` dans le handler** d'un serveur de test : il tourne dans une autre goroutine ; utilise `t.Errorf`.
- **Oublier `srv.Close()`** : un serveur et ses goroutines restent ouverts.
- **Un test de concurrence sans `-race`** : il peut passer par chance.
- **Corriger une course avec `time.Sleep`.**

## À retenir

- Dépendre d'interfaces rend le code testable ; un stub renvoie, un mock vérifie.
- Le stub à champs de fonctions s'adapte à chaque cas et enregistre les appels.
- `httptest.NewServer` pour un client HTTP, `httptest.NewRecorder` pour un handler.
- Intégration : `//go:build integration` et `-tags`, ou une variable d'environnement et `t.Skip`.
- `go test -race` en intégration continue ; un rapport de course se corrige par une synchronisation, jamais par une attente.

## Pour aller plus loin

- [Mocks Aren't Stubs, de Martin Fowler](https://martinfowler.com/articles/mocksArentStubs.html)
- [La documentation de net/http/httptest](https://pkg.go.dev/net/http/httptest)
- [Le détecteur de courses](https://go.dev/doc/articles/race_detector)
- [Testing concurrent code with testing/synctest, sur le blog Go](https://go.dev/blog/synctest)
- [Don't use build tags for integration tests, de Peter Bourgon](https://peter.bourgon.org/blog/2021/04/02/dont-use-build-tags-for-integration-tests.html)

> **Source :** *Learning Go*, 2e éd., chapitre 15, pages 421 à 432. `testing/synctest` est un complément.
