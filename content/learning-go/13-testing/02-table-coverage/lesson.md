---
id: go-ch13-l02
title: "Tests de table, tests parallèles et ce que la couverture ne dit pas"
source: { chapter: 15, pages: "404-410" }
duration_min: 50
concepts:
  - id: go-test-table
    label: "Un test de table décrit chaque cas dans une slice de structures anonymes, puis lance la même vérification pour chacun avec t.Run, qui crée un sous-test nommé"
  - id: go-test-parallel
    label: "t.Parallel() fait tourner un test en même temps que les autres tests parallèles ; à éviter avec un état partagé modifiable, et interdit avec t.Setenv"
  - id: go-test-coverage
    label: "go test -cover mesure la part des instructions exécutées par les tests ; -coverprofile et go tool cover montrent lesquelles ne le sont pas"
  - id: go-test-coverage-limits
    label: "Une ligne couverte a tourné, mais son résultat n'a peut-être jamais été vérifié : 100 % de couverture peut laisser passer des bugs"
  - id: go-test-mutation
    label: "Le test de mutation introduit un petit bug à la fois dans le code et vérifie qu'au moins un test échoue ; un mutant qui survit montre un cas manquant, souvent une borne"
glossary:
  - term: "test de table"
    definition: "Test qui décrit ses cas comme des données (entrées et résultat attendu) dans une slice, et les vérifie tous avec la même boucle."
  - term: "sous-test"
    definition: "Test lancé par t.Run à l'intérieur d'un autre. Il a son propre nom (Parent/cas), son propre *testing.T, et peut être sélectionné avec -run."
  - term: "couverture"
    definition: "Pourcentage des instructions du code exécutées au moins une fois pendant les tests. En anglais : code coverage."
  - term: "mutant"
    definition: "Copie du code dans laquelle on a introduit un seul petit changement (un < devenu <=, un + devenu *). Il est éliminé si un test échoue, et survit sinon."
visuals: [go-ch13-coverage-vs-mutants]
labs: [go-ch13-l02-lab-kill-the-mutants]
xp: 70
checkpoints:
  - id: c1
    type: single
    prompt: "Un cas de table s'appelle `\"unknown coupon\"`. Quel nom complet go test -v affiche-t-il pour ce sous-test de TestPrice ?"
    choices:
      - "TestPrice/unknown coupon"
      - "TestPrice/unknown_coupon"
      - "TestPrice.unknown-coupon"
      - "unknown coupon"
    answer: 1
    explanation: "Le nom du sous-test suit celui du parent après un /, et les espaces deviennent des _. Vérifié avec Go 1.27 : `go test -run 'TestPrice/coupon'` lance les sous-tests dont le nom contient coupon."
    concept: go-test-table
  - id: c2
    type: single
    prompt: "Un module déclare `go 1.21` dans go.mod. Une table de trois cas (a, b, c) lance chaque sous-test avec t.Parallel() et affiche `d.name` depuis la fonction passée à t.Run. Qu'affichent les sous-tests ?"
    choices:
      - "a, b et c, dans un ordre quelconque"
      - "c trois fois"
      - "a trois fois"
      - "Rien : le test ne compile pas"
    answer: 1
    explanation: "Avant Go 1.22, la variable de boucle est partagée par tous les tours ; les sous-tests parallèles ne reprennent qu'après la fin de la boucle et voient tous la dernière valeur. Vérifié avec Go 1.27 et `go 1.21` dans go.mod : « c 50 » trois fois, et go vet signale « loop variable d captured by func literal ». Avec `go 1.22` ou plus, chaque tour a sa variable."
    concept: go-test-parallel
  - id: c3
    type: single
    prompt: "La table du livre teste DoMath avec 2 + 2, 2 - 2, 2 * 2, 2 / 2 et 2 / 0. La couverture affiche 87,5 %. Quelle ligne manque ?"
    choices:
      - "La multiplication"
      - "Le cas default, qui renvoie « unknown operator »"
      - "La division par zéro"
      - "Aucune : 87,5 % veut dire que tout est couvert"
    answer: 1
    explanation: "Aucun cas n'utilise un opérateur inconnu. DoMath a 8 blocs d'instructions, 7 sont exécutés : 7/8 = 87,5 %. Vérifié avec Go 1.27."
    concept: go-test-coverage
  - id: c4
    type: single
    prompt: "Après l'ajout du cas `bad_op`, la couverture atteint 100 %. Pourtant, le cas `*` de DoMath fait `num1 + num2`. Pourquoi aucun test n'échoue-t-il ?"
    choices:
      - "La couverture est fausse"
      - "Le seul cas de multiplication est 2 * 2, et 2 + 2 donne aussi 4 : la ligne a tourné, mais rien n'a pu distinguer + de *"
      - "go test ignore les multiplications"
      - "Le cas bad_op masque l'erreur"
    answer: 1
    explanation: "C'est la leçon du livre : la couverture est nécessaire, pas suffisante. Le cas 2 * 3 attend 6, obtient 5, et révèle le bug."
    concept: go-test-coverage-limits
  - id: c5
    type: multiple
    prompt: "Le code dit `if total < FreeShippingFrom` (5000). Quels cas éliminent le mutant `if total <= FreeShippingFrom` ?"
    choices:
      - "Un total de 4999"
      - "Un total de 5000"
      - "Un total de 6000"
      - "Un total de 100"
    answer: [1]
    explanation: "Les deux versions ne diffèrent que pour 5000 tout juste. Pour éliminer un mutant de borne, il faut un cas exactement sur la borne : c'est pour cela que les bornes sont les cas les plus utiles d'une table."
    concept: go-test-mutation
---

## Quatre tests pour une seule idée

Tu testes la fonction de calcul du prix d'une commande. Premier test : 1 crédit. Puis 10 crédits, pour la remise. Puis un coupon. Chaque test fait quatre lignes, et ces quatre lignes sont presque les mêmes : appeler `Price`, comparer, écrire un message. Au dixième, tu copies-colles, et tu oublies de changer une valeur attendue.

Le livre montre ce problème avec `DoMath`, une calculatrice :

```go
func DoMath(num1, num2 int, op string) (int, error) {
	switch op {
	case "+":
		return num1 + num2, nil
	case "-":
		return num1 - num2, nil
	case "*":
		return num1 + num2, nil
	case "/":
		if num2 == 0 {
			return 0, errors.New("division by zero")
		}
		return num1 / num2, nil
	default:
		return 0, fmt.Errorf("unknown operator %s", op)
	}
}
```

Regarde bien le cas `"*"`. On y reviendra.

## Le test de table

L'idée : séparer **les données** des cas de **la logique** de vérification. Les cas deviennent une slice de structures anonymes :

```go
data := []struct {
	name     string
	num1     int
	num2     int
	op       string
	expected int
	errMsg   string
}{
	{"addition", 2, 2, "+", 4, ""},
	{"subtraction", 2, 2, "-", 0, ""},
	{"multiplication", 2, 2, "*", 4, ""},
	{"division", 2, 2, "/", 1, ""},
	{"bad_division", 2, 0, "/", 0, `division by zero`},
}
```

Puis une seule boucle vérifie chaque cas dans un **sous-test**, avec `t.Run(nom, fonction)` :

```go
for _, d := range data {
	t.Run(d.name, func(t *testing.T) {
		result, err := DoMath(d.num1, d.num2, d.op)
		if result != d.expected {
			t.Errorf("Expected %d, got %d", d.expected, result)
		}
		var errMsg string
		if err != nil {
			errMsg = err.Error()
		}
		if errMsg != d.errMsg {
			t.Errorf("Expected error message `%s`, got `%s`", d.errMsg, errMsg)
		}
	})
}
```

Ajouter un cas, c'est ajouter une ligne. Et chaque sous-test a un nom :

::checkpoint{id="c1"}

Deux précisions du livre et de la pratique :

- comparer des **messages** d'erreur est fragile, puisque leur texte n'est pas garanti. Le livre ne le fait que parce que `DoMath` crée ses erreurs avec `errors.New` et `fmt.Errorf`. Avec des erreurs sentinelles, mets un champ `err error` dans la table et vérifie avec `errors.Is` ;
- un `t.Fatal` dans un sous-test n'arrête **que ce cas** : les autres cas tournent quand même.

## Lancer les tests en parallèle

Par défaut, les tests d'un paquet tournent l'un après l'autre. Un test qui appelle `t.Parallel()` en première ligne tourne en même temps que les autres tests parallèles. Cela accélère les longues suites, avec deux limites :

- des tests qui modifient **le même état partagé** donnent des résultats aléatoires en parallèle ;
- `t.Parallel()` et `t.Setenv` sont incompatibles : le test panique.

Dans une table, le livre signale un piège historique, celui de la variable de boucle :

::checkpoint{id="c2"}

> **Sous le capot :** vérifié avec Go 1.27. Un sous-test qui appelle `t.Parallel()` se met en pause, et la boucle continue. Les sous-tests parallèles ne reprennent qu'au moment où la fonction parente revient. Avec l'ancienne sémantique, la boucle a déjà fini, et la variable partagée contient le dernier cas. La version de Go qui compte est celle du `go.mod`, pas celle du compilateur.

## La couverture : ce que les tests ont exécuté

`go test -cover` ajoute à la sortie la part des instructions exécutées pendant les tests. Pour voir lesquelles, enregistre un profil puis ouvre-le :

```
$ go test -cover -coverprofile=c.out
$ go tool cover -html=c.out     # le code en couleur, dans le navigateur
$ go tool cover -func=c.out     # le pourcentage par fonction, dans le terminal
```

::checkpoint{id="c3"}

> **Sous le capot :** vérifié avec Go 1.27. `-cover` réécrit ton code avant de le compiler : il ajoute un compteur au début de chaque **bloc** d'instructions sans branchement. Le profil contient une ligne par bloc : `dm.go:22.3,22.50 1 0` veut dire « de la ligne 22, colonne 3, à la ligne 22, colonne 50, 1 instruction, exécutée 0 fois ». C'est le cas `default` de DoMath.

Le livre ajoute un cas `bad_op`, et la couverture monte à **100 %**. Tout est vert. Mais il y a toujours un bug.

## Ce que la couverture ne dit pas

::checkpoint{id="c4"}

Une ligne **couverte** est une ligne qui a tourné. Elle n'a pas forcément été **vérifiée**. Avec `2 * 2`, le test exécute bien la ligne `num1 + num2`, compare 4 à 4, et ne peut pas voir que l'opération est fausse. Le livre conclut : la couverture est nécessaire, mais pas suffisante.

Essaie toi-même. Les cases cochées sont les cas du livre (avec `*` corrigé). Les lignes vertes ont tourné. En dessous, six **mutants** : six copies de DoMath avec chacune un petit bug.

::visual{id="go-ch13-coverage-vs-mutants"}

Avec les cas du livre, la couverture est de 100 %, et trois mutants survivent : `*` changé en `+`, `+` changé en `*` et la soustraction inversée. Tous à cause d'une valeur mal choisie : avec 2 et 2, `+` et `*` donnent le même résultat, et `2 - 2` vaut `2 - 2` dans les deux sens.

## Le test de mutation : tester les tests

Cette idée ne vient pas du livre, mais elle prolonge sa conclusion. Pour savoir si tes tests **vérifient** vraiment, introduis toi-même un bug et regarde s'ils le voient :

1. on change un seul détail dans le code : un `<` devient `<=`, un `*` devient `+`, un `%w` devient `%v` ;
2. on relance les tests ;
3. si au moins un test échoue, le mutant est **éliminé** ; si tout passe, il **survit**, et il montre un cas que ta table ne contient pas.

Des outils le font sur tout un projet. Dans ce module, les labs le font pour toi : le correcteur génère les mutants, et te nomme ceux qui survivent.

Les survivants sont presque toujours des **bornes**. Une table de 8 cas pour la fonction de prix du lab atteint 100 % de couverture (vérifié avec Go 1.27) et laisse survivre 4 mutants sur 11 : les remises qui commencent à 11 ou à 101 crédits au lieu de 10 et 100, la livraison payante à 5000 tout juste, et la livraison offerte dès 4999. Pour éliminer un mutant de borne, il faut un cas **exactement** sur la borne, et souvent un juste avant :

::checkpoint{id="c5"}

Une méthode simple pour remplir une table : pour chaque condition du code, un cas juste avant la borne, un cas sur la borne, et un cas pour chaque erreur.

> **Si tu viens de Java/Groovy :** le test de table, c'est le bloc `where:` de Spock, ou `@ParameterizedTest` avec `@MethodSource` dans JUnit 5, sans framework : une slice et une boucle. `t.Run` joue le rôle de `@DisplayName` pour chaque ligne, et `-run 'TestPrice/coupon'` celui du filtre de l'IDE. La couverture se lit comme avec JaCoCo, et le test de mutation est celui de PIT (pitest), que tu as peut-être croisé dans un build Maven ou Gradle.

> **Dans Laravel Go :** les tests de l'application peuvent tourner en parallèle parce que chacun construit sa propre application : « Each call to tests.New builds a new application that has its own services, clock, sessions, and configuration, so one test can't change what another sees, and tests may run in parallel with t.Parallel(). » Et pour ne lancer qu'une partie des tests : « To run only some of them, name the package and pass a pattern that matches part of their names » ([Testing](https://laravel.com/go/docs/testing)). Documentation 0.x consultée le 3 décembre 2026.

## Pièges fréquents

- **Des valeurs de test « neutres »** comme 2 et 2, 0 ou 1 : elles ne distinguent pas les opérations entre elles.
- **Viser 100 % de couverture** comme objectif. C'est un plancher pour trouver le code jamais exécuté, pas une preuve.
- **Oublier les bornes** : un cas juste avant, un cas dessus.
- **Comparer des messages d'erreur** quand une sentinelle et `errors.Is` sont possibles.
- **Des tests parallèles qui partagent une map** ou une variable de paquet.
- **Un `go.mod` qui déclare `go 1.21`** ou moins : la variable de boucle est partagée.

## À retenir

- Une table : une slice de cas, une boucle, `t.Run(name, …)` par cas.
- `t.Parallel()` pour accélérer, sans état partagé ni `t.Setenv`.
- `-cover`, `-coverprofile`, `go tool cover -html` : ce qui a tourné.
- Couvert n'est pas vérifié. Un mutant qui survit montre le cas qui manque.
- Pour chaque condition : avant la borne, sur la borne, et chaque erreur.

## Pour aller plus loin

- [Using Subtests and Sub-benchmarks, sur le blog Go](https://go.dev/blog/subtests)
- [The cover story, sur le blog Go](https://go.dev/blog/cover)
- [Le wiki Go sur les tests de table](https://go.dev/wiki/TableDrivenTests)

> **Source :** *Learning Go*, 2e éd., chapitre 15, pages 404 à 410. Le test de mutation est un complément, absent du livre.
