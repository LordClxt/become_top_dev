---
id: go-ch13-l01
title: "Les bases : un test, c'est du Go ordinaire"
source: { chapter: 15, pages: "395-404" }
duration_min: 45
concepts:
  - id: go-test-basics
    label: "Un test est une fonction TestXxx(t *testing.T) placée dans un fichier _test.go du même répertoire ; go test compile un binaire de test et l'exécute"
  - id: go-test-error-fatal
    label: "Error et Errorf marquent l'échec et laissent la fonction continuer ; Fatal et Fatalf l'arrêtent, elle seule, et doivent être appelés depuis la goroutine du test"
  - id: go-test-helpers-cleanup
    label: "TestMain prépare une fois pour tout le paquet ; t.Helper, t.Cleanup et t.TempDir donnent des fonctions d'aide propres, dont les nettoyages tournent en ordre inverse après la fin du test"
  - id: go-test-setenv-testdata
    label: "t.Setenv fixe une variable d'environnement le temps d'un test et interdit t.Parallel ; le répertoire testdata contient les fichiers d'exemple, lus par un chemin relatif"
  - id: go-test-blackbox
    label: "Un fichier de test du paquet foo_test ne voit que l'API exportée de foo : c'est un test en boîte noire"
  - id: go-test-compare
    label: "== compare les structures simples ; reflect.DeepEqual ou go-cmp comparent slices et maps, et DeepEqual distingue une slice nil d'une slice vide"
glossary:
  - term: "binaire de test"
    definition: "Programme que go test construit à partir du paquet et de ses fichiers _test.go, puis exécute. go test -c le garde sur le disque."
  - term: "test en boîte noire"
    definition: "Test qui n'utilise que ce que le paquet exporte, comme le ferait un autre paquet. Son contraire, le test en boîte blanche, voit aussi les éléments non exportés."
  - term: "fonction d'aide"
    definition: "Fonction appelée par plusieurs tests pour préparer des données ou vérifier un résultat. Avec t.Helper(), les échecs qu'elle signale pointent vers la ligne du test qui l'appelle."
visuals: []
labs: [go-ch13-l01-lab-config-tests]
xp: 60
checkpoints:
  - id: c1
    type: single
    prompt: "`addNumbers(x, y int) int` renvoie `x + x`. Le test vérifie `addNumbers(2, 3) == 5` avec `t.Error(\"incorrect result: expected 5, got\", result)`. Quel message affiche go test ?"
    choices:
      - "incorrect result: expected 5, got 5"
      - "incorrect result: expected 5, got 4"
      - "incorrect result: expected 5, got 6"
      - "Aucun : le test passe"
    answer: 1
    explanation: "2 + 2 = 4. C'est le premier exemple du livre : le test trouve un bug de copier-coller que la relecture avait laissé passer."
    concept: go-test-basics
  - id: c2
    type: multiple
    prompt: "Avec quels mots le sous-test et son parent affichent-ils quelque chose ?\n\n```go\nfunc TestX(t *testing.T) {\n\tt.Run(\"sub\", func(t *testing.T) {\n\t\tt.Error(\"e1\")\n\t\tfmt.Println(\"after Error\")\n\t\tt.Fatal(\"f1\")\n\t\tfmt.Println(\"after Fatal\")\n\t})\n\tfmt.Println(\"parent continues\")\n}\n```\n\nCoche les lignes affichées par fmt.Println."
    choices:
      - "after Error"
      - "after Fatal"
      - "parent continues"
    answer: [0, 2]
    explanation: "Error note l'échec et continue. Fatal arrête la fonction du sous-test, et elle seule : le parent reprend. Vérifié avec Go 1.27."
    concept: go-test-error-fatal
  - id: c3
    type: single
    prompt: "Dans quel ordre ces lignes s'affichent-elles ?\n\n```go\nfunc TestOrder(t *testing.T) {\n\tt.Cleanup(func() { fmt.Println(\"cleanup 1\") })\n\tdefer fmt.Println(\"defer\")\n\tt.Cleanup(func() { fmt.Println(\"cleanup 2\") })\n\tfmt.Println(\"body\")\n}\n```"
    choices:
      - "body, defer, cleanup 2, cleanup 1"
      - "body, cleanup 1, cleanup 2, defer"
      - "body, cleanup 2, cleanup 1, defer"
      - "cleanup 1, defer, cleanup 2, body"
    answer: 0
    explanation: "Les defer tournent quand la fonction de test revient ; les nettoyages ensuite, quand le test est terminé, du dernier enregistré au premier. Vérifié avec Go 1.27."
    concept: go-test-helpers-cleanup
  - id: c4
    type: code-output
    prompt: "Un test compare le résultat d'une fonction à `[]int{}` avec reflect.DeepEqual. Qu'affiche ce programme ?"
    code: |
      package main

      import (
      	"fmt"
      	"reflect"
      )

      func main() {
      	var got []int    // ce que renvoie la fonction testée
      	want := []int{} // ce qu'attend le test
      	fmt.Println(reflect.DeepEqual(got, want), len(got) == len(want))
      }
    answer: |
      false true
    explanation: "DeepEqual distingue une slice nil d'une slice vide, même si les deux ont une longueur nulle. Le test échoue alors que l'appelant ne verrait aucune différence : compare les longueurs, ou utilise slices.Equal, qui les considère égales."
    concept: go-test-compare
  - id: c5
    type: single
    prompt: "Un test appelle `t.Parallel()` puis `t.Setenv(\"X\", \"1\")`. Que se passe-t-il ?"
    choices:
      - "La variable est fixée pour ce test seulement"
      - "La variable est fixée pour tous les tests parallèles"
      - "Le test panique : une variable d'environnement appartient à tout le processus, elle ne peut pas changer pendant que d'autres tests tournent"
      - "go vet refuse de compiler le test"
    answer: 2
    explanation: "Le livre le signale ; avec Go 1.27, le message est « test using t.Setenv, t.Chdir, or cryptotest.SetGlobalRandom can not use t.Parallel »."
    concept: go-test-setenv-testdata
  - id: c6
    type: single
    prompt: "Le paquet `config` exporte `Load` et `ErrBadPort`, et garde une fonction `set` non exportée. Que peut appeler un fichier de test qui commence par `package config_test` ?"
    choices:
      - "Tout, puisqu'il est dans le même répertoire"
      - "config.Load et config.ErrBadPort, après avoir importé le paquet, mais pas set"
      - "set seulement"
      - "Rien : un paquet _test ne peut rien importer de son répertoire"
    answer: 1
    explanation: "Le suffixe _test fait un autre paquet, placé dans le même répertoire : il importe le paquet testé comme n'importe quel client, et ne voit que son API exportée."
    concept: go-test-blackbox
  - id: c7
    type: single
    prompt: "Tu lances deux fois `go test ./...` sans rien modifier. Que montre la seconde exécution pour un paquet dont les tests passent ?"
    choices:
      - "Les tests sont relancés, avec la même durée"
      - "`ok … (cached)` : go test réutilise le résultat, puisque ni le code ni testdata n'ont changé"
      - "Une erreur : les tests ont déjà tourné"
      - "Rien"
    answer: 1
    explanation: "Le résultat est mis en cache. -count=1 force une nouvelle exécution. Vérifié avec Go 1.27 : `go test` sans argument ne met jamais en cache, `go test .` si."
    concept: go-test-basics
---

## Le bug du vendredi soir

Vendredi, 17 h 50. Un collègue change la valeur par défaut des workers de Relay, de 4 à 8, « pour aller plus vite ». Il relance le service sur sa machine : ça marche. Lundi, la base de production refuse les connexions, trop nombreuses.

Personne n'a fait d'erreur grave : il manquait juste un test qui dise « par défaut, c'est 4 ». Un test, c'est une phrase sur le comportement attendu, écrite pour qu'une machine la vérifie à chaque modification.

Go rend cela simple : pas de bibliothèque à ajouter, pas d'annotations, pas de langage d'assertions. **Un test est une fonction Go ordinaire**, qui appelle ton code et compare le résultat.

## Le premier test

Le livre part de cette fonction, dans `adder.go` :

```go
func addNumbers(x, y int) int {
	return x + x
}
```

Et de son test, dans `adder_test.go` :

```go
func Test_addNumbers(t *testing.T) {
	result := addNumbers(2, 3)
	if result != 5 {
		t.Error("incorrect result: expected 5, got", result)
	}
}
```

Trois règles suffisent :

- le fichier se termine par **`_test.go`**, dans le **même répertoire** que le code testé (pour `foo.go`, écris `foo_test.go`) ;
- la fonction commence par **`Test`**, reçoit un `*testing.T` et ne renvoie rien. Le reste du nom dit ce que tu testes ; pour une fonction non exportée, on met souvent un `_` après `Test` ;
- pour signaler un échec, appelle une méthode de `t`.

`go test` lance les tests du répertoire courant, `go test ./...` ceux de tous les sous-répertoires, et `-v` affiche chaque test.

::checkpoint{id="c1"}

Comme le fichier est dans le même paquet, le test voit aussi ce qui n'est pas exporté, ici `addNumbers`. Les fichiers `_test.go` ne sont compilés que par `go test` : ils n'alourdissent pas ton binaire.

## Error ou Fatal ?

| Méthode | Marque l'échec | La fonction de test continue |
|---|---|---|
| `t.Error(args...)`, `t.Errorf(format, args...)` | oui | oui |
| `t.Fatal(args...)`, `t.Fatalf(format, args...)` | oui | **non** |

`Fatal` arrête la fonction de test en cours, **et seulement elle** : les autres tests tournent quand même. La règle du livre :

- si la suite du test n'a plus de sens après cet échec (le fichier n'a pas pu s'ouvrir, la valeur est `nil`), utilise **`Fatal`** ;
- si tu vérifies des points indépendants (les champs d'une structure), utilise **`Error`** : tu verras tous les problèmes en une seule exécution.

::checkpoint{id="c2"}

> **Sous le capot :** vérifié avec Go 1.27. `Fatal` appelle `runtime.Goexit`, qui ne termine que **la goroutine courante**. Appelé depuis une goroutine lancée par le test, il ne pourrait pas arrêter le test ; `go vet` le signale : « call to (*testing.T).Fatal from a non-test goroutine ». Dans une goroutine, utilise `t.Error` et reviens.

## Préparer et nettoyer

**Pour tout le paquet : `TestMain`.** Si une fonction `TestMain(m *testing.M)` existe, `go test` l'appelle à la place des tests. Elle prépare, lance les tests avec `m.Run()`, puis nettoie :

```go
func TestMain(m *testing.M) {
	// préparer : démarrer une base de test, remplir des données…
	code := m.Run()
	// nettoyer
	os.Exit(code)
}
```

Elle n'est appelée qu'**une fois**, et il n'y en a qu'une par paquet. Le livre la réserve à deux cas : préparer des données dans un système externe, comme une base, et initialiser des variables de paquet. Pour le second, il conseille plutôt de supprimer ces variables.

**Pour un test : `t.Cleanup`.** Une fonction d'aide qui crée une ressource enregistre elle-même son nettoyage, et le test n'a plus à y penser :

```go
func createFile(t *testing.T) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "data.txt")
	if err := os.WriteFile(path, []byte("…"), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}
```

Trois méthodes travaillent ensemble ici :

- **`t.TempDir()`** crée un répertoire neuf à chaque appel, et enregistre sa suppression ;
- **`t.Cleanup(f)`** enregistre `f` pour la fin du test. Les nettoyages tournent du dernier enregistré au premier, comme les `defer` ;
- **`t.Helper()`** marque la fonction comme une aide : si elle échoue, le message montre la ligne **du test** qui l'a appelée, pas la sienne.

::checkpoint{id="c3"}

> **Sous le capot :** vérifié avec Go 1.27. Depuis Go 1.15, `TestMain` peut se terminer sans `os.Exit` : `go test` reprend alors le code renvoyé par `m.Run`, et le paquet échoue bien si un test échoue. Et `t.Context()`, ajouté en Go 1.24, renvoie un contexte annulé juste **avant** les nettoyages : un nettoyage qui le lit voit `context canceled`.

## Variables d'environnement et fichiers d'exemple

**`t.Setenv(clé, valeur)`** fixe une variable d'environnement et la remet comme avant à la fin du test. Le livre ajoute un conseil d'architecture : lis l'environnement **une fois**, au démarrage, dans une structure de configuration ; le reste du code ne connaît que la structure, et se teste sans `Setenv`.

L'environnement appartient à tout le processus. Un test qui le modifie ne peut donc pas tourner en même temps que d'autres :

::checkpoint{id="c5"}

**Le répertoire `testdata`.** `go test` lance les tests depuis le répertoire du paquet. Range tes fichiers d'exemple dans un sous-répertoire nommé `testdata`, que Go réserve à cet usage, et lis-les par un chemin relatif : `os.ReadFile("testdata/full.conf")`.

## Le cache des résultats

Comme pour la compilation, Go garde le résultat des tests qui passent. S'il n'y a de changement ni dans le paquet ni dans `testdata`, il réaffiche le résultat au lieu de relancer :

::checkpoint{id="c7"}

`-count=1` force l'exécution. Tu en auras besoin pour un test qui dépend de l'extérieur (le réseau, l'heure), dont le résultat peut changer sans que le code change.

> **Sous le capot :** vérifié avec Go 1.27. Le cache ne joue qu'en « mode liste de paquets » : `go test .` ou `go test ./...`. Un `go test` sans argument relance toujours les tests.

## Tester l'API publique : le paquet `_test`

Un fichier de test peut déclarer **`package config_test`** au lieu de `package config`. C'est un autre paquet, rangé dans le même répertoire : il doit **importer** `config`, et ne voit que ce qui est exporté.

```go
package config_test

import (
	"testing"

	"relay/config"
)

func TestDefault(t *testing.T) {
	if got := config.Default().Port; got != 8080 {
		t.Errorf("Default().Port = %d, want 8080", got)
	}
}
```

::checkpoint{id="c6"}

Le livre appelle cela tester en **boîte noire** : tu utilises le paquet comme ses clients, et tes tests ne cassent pas quand tu renommes une fonction interne. Les deux sortes de fichiers peuvent cohabiter dans le même répertoire.

## Comparer des résultats

Pour une structure dont tous les champs sont comparables, `==` suffit, et `%+v` affiche les deux valeurs avec le nom des champs. Pour des slices et des maps, il existe `reflect.DeepEqual`, avec un piège :

::checkpoint{id="c4"}

Le livre recommande le module tiers **go-cmp** de Google : `cmp.Diff(want, got)` renvoie une chaîne vide si les valeurs sont égales, et sinon un diff lisible, champ par champ, avec des `-` et des `+`. Pour ignorer un champ qui change à chaque exécution (une date de création), tu lui passes un comparateur :

```go
comparer := cmp.Comparer(func(x, y Person) bool {
	return x.Name == y.Name && x.Age == y.Age
})
if diff := cmp.Diff(expected, result, comparer); diff != "" {
	t.Error(diff)
}
```

La bibliothèque standard couvre déjà beaucoup de cas : `slices.Equal`, `maps.Equal`, et `errors.Is` pour les erreurs. Le module `go-cmp` n'est pas installé dans les exercices, qui n'ont pas de réseau : ils s'en passent.

> **Si tu viens de Java/Groovy :** pas de `@Test`, pas de `assertEquals`, pas de `@BeforeEach`. `TestMain` joue le rôle de `@BeforeAll`/`@AfterAll`, `t.Cleanup` celui de `@AfterEach` (mais déclaré par l'aide qui crée la ressource), et `t.TempDir()` celui du `@TempDir` de JUnit 5. Les tests ne vivent pas dans un arbre `src/test` séparé : ils sont **à côté** du code, et un fichier `package foo` voit autant que la visibilité « package » de Java. Le `then:` de Spock devient un simple `if` suivi de `t.Errorf` : le message, c'est toi qui l'écris, et il doit dire ce qui était attendu et ce qui est arrivé.

> **Dans Laravel Go :** pas de nouveau langage de test non plus. « Laravel tests are ordinary Go tests, so you run them with the tools you already use. » Les tests de l'application sont des tests en boîte noire : « Your application's tests live in the tests/feature directory, in the feature_test package. » Et pour le code de calcul pur, la documentation reprend exactement la démarche de ce module : « Code that only computes a value, such as a function that prices an order, doesn't need the application. Test it with a plain Go test beside the code, in the same package » ([Testing](https://laravel.com/go/docs/testing)). Documentation 0.x consultée le 3 décembre 2026.

## Pièges fréquents

- **Un message d'échec muet** : `t.Error("bad")`. Écris toujours ce que tu attendais et ce que tu as obtenu.
- **`Fatal` dans une goroutine** lancée par le test : `go vet` le signale.
- **Comparer une slice nil et une slice vide** avec `reflect.DeepEqual`.
- **Oublier `t.Helper()`** dans une fonction d'aide : l'échec pointe vers la mauvaise ligne.
- **Nettoyer à la main** ce que `t.TempDir` ou `t.Setenv` nettoient déjà.
- **Croire un résultat `(cached)`** pour un test qui dépend de l'extérieur : `-count=1`.

## À retenir

- Un test : `func TestXxx(t *testing.T)` dans un fichier `_test.go`, à côté du code.
- `Error` pour continuer, `Fatal` pour arrêter ce test seulement.
- `t.Helper`, `t.Cleanup`, `t.TempDir`, `t.Setenv` : des aides qui se nettoient seules.
- `testdata/` pour les fichiers d'exemple ; `-count=1` pour ignorer le cache.
- `package foo_test` pour tester l'API publique en boîte noire.

## Pour aller plus loin

- [La documentation du paquet testing](https://pkg.go.dev/testing)
- [L'aide de go test : `go help test` et `go help testflag`](https://pkg.go.dev/cmd/go#hdr-Test_packages)
- [Le module go-cmp](https://pkg.go.dev/github.com/google/go-cmp/cmp)

> **Source :** *Learning Go*, 2e éd., chapitre 15, pages 395 à 404.
