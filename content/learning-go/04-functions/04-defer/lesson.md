---
id: go-ch04-l04
title: "defer : nettoyer quoi qu'il arrive"
source: { chapter: 5, pages: "133-138" }
duration_min: 25
concepts:
  - id: go-defer-basics
    label: "defer différé jusqu'à la sortie de la fonction, en ordre inverse (LIFO)"
  - id: go-defer-args
    label: "Les arguments d'un defer sont évalués immédiatement"
  - id: go-defer-named-return
    label: "Un defer peut lire et modifier les retours nommés"
  - id: go-closer-pattern
    label: "Le motif « ressource + fonction de nettoyage »"
glossary:
  - term: "defer"
    definition: "Mot-clé qui repousse l'exécution d'un appel de fonction jusqu'à la sortie de la fonction englobante, quelle que soit la manière dont elle sort."
  - term: "LIFO"
    definition: "Last In, First Out : le dernier defer enregistré est le premier exécuté, comme une pile d'assiettes."
  - term: "ressource"
    definition: "Ce qu'il faut libérer après usage : fichier, connexion réseau, verrou, transaction."
  - term: "transaction"
    definition: "Suite d'opérations de base de données qui réussissent toutes (commit) ou sont toutes annulées (rollback)."
visuals: [go-ch04-defer-timeline]
labs: [go-ch04-l04-lab-defers]
xp: 30
checkpoints:
- id: c1
  type: code-output
  prompt: Trois defer dans une boucle. Qu'affiche ce programme ?
  code: "for i := 1; i <= 3; i++ {\n\tdefer fmt.Print(i, \" \")\n}\nfmt.Print(\"fin \")\n"
  answer: fin 3 2 1
  explanation: 'Les appels différés s''exécutent à la sortie de la fonction, dans l''ordre inverse de leur enregistrement : dernier arrivé, premier servi.'
  concept: go-defer-basics
- id: c2
  type: code-output
  prompt: Un defer, puis une modification de la variable. Qu'affiche ce programme ?
  code: |
    x := 1
    defer fmt.Println("defer voit", x)
    x = 2
    fmt.Println("main voit", x)
  answer: |-
    main voit 2
    defer voit 1
  explanation: 'Les arguments d''un appel différé sont évalués au moment du defer : x valait 1. Pour voir la valeur finale, il faut différer une closure : defer func() { fmt.Println(x) }().'
  concept: go-defer-args
- id: c3
  type: code-output
  prompt: Un defer qui modifie un résultat nommé. Qu'affiche ce programme ?
  code: "package main\n\nimport \"fmt\"\n\nfunc f() (n int) {\n\tdefer func() { n *= 2 }()\n\treturn 21\n}\n\nfunc main() {\n\tfmt.Println(f())\n}\n"
  answer: '42'
  explanation: return 21 affecte d'abord 21 au résultat nommé n, puis les defer s'exécutent, et seulement ensuite la fonction rend la main. La closure différée voit et modifie n.
  concept: go-defer-named-return
---

## Pourquoi c'est important

Un programme ouvre des fichiers, des connexions, des transactions, des verrous. Chacun doit être libéré, **quel que soit le chemin de sortie** de la fonction : fin normale, `return` anticipé sur une erreur, panique. Oublier une seule libération sur un seul chemin, c'est une fuite de ressource. Go résout ce problème avec `defer`, qui attache le nettoyage à l'endroit même où l'on acquiert la ressource.

## `defer` en action

```go
func main() {
	if len(os.Args) < 2 {
		log.Fatal("aucun fichier indiqué")
	}
	f, err := os.Open(os.Args[1])
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()          // sera exécuté à la sortie de main, quoi qu'il arrive

	data := make([]byte, 2048)
	for {
		count, err := f.Read(data)
		os.Stdout.Write(data[:count])
		if err != nil {
			if err != io.EOF {
				log.Fatal(err)
			}
			break
		}
	}
}
```

Un appel de fonction normal s'exécute tout de suite ; avec `defer`, il est **mémorisé** et ne s'exécute que lorsque la fonction se termine. Tu peux différer une fonction, une méthode ou une closure. Le `defer` se place juste après l'acquisition : tout ce qui suit, y compris les `return` anticipés, bénéficiera du nettoyage.

### Plusieurs `defer` : dernier arrivé, premier servi

Les appels différés s'exécutent dans l'ordre **inverse** de leur enregistrement (LIFO). C'est logique : on ferme d'abord ce qu'on a ouvert en dernier.

::checkpoint{id="c1"}


### Les arguments sont évalués tout de suite

Quand tu écris `defer f(x)`, la valeur de `x` est **fixée à ce moment-là**, pas à l'exécution différée :

```go
func deferExample() int {
	a := 10
	defer func(val int) {
		fmt.Println("premier :", val)
	}(a)                        // val = 10, figé ici
	a = 20
	defer func(val int) {
		fmt.Println("second :", val)
	}(a)                        // val = 20
	a = 30
	fmt.Println("sortie :", a)
	return a
}
// sortie : 30
// second : 20
// premier : 10
```

Le code différé s'exécute **après** le `return`, dans l'ordre inverse, avec les valeurs capturées au moment du `defer`.

::visual{id="go-ch04-defer-timeline"}

> **Piège classique.** Oublier les parenthèses d'une closure différée : `defer func() { … }` ne compile pas. Les parenthèses servent à passer les arguments, même quand il n'y en a pas : `defer func() { … }()`.

Si la fonction différée renvoie des valeurs, elles sont simplement perdues : on ne peut pas les lire.

::checkpoint{id="c2"}


## Lire et modifier le résultat : les retours nommés

Un `defer` peut **examiner et changer les valeurs de retour** de la fonction, à condition qu'elles soient nommées. C'est la meilleure raison d'utiliser des retours nommés. Exemple type : une transaction.

```go
func DoSomeInserts(ctx context.Context, db *sql.DB, value1, value2 string) (err error) {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() {
		if err == nil {
			err = tx.Commit()      // peut échouer : on remplace err
		}
		if err != nil {
			tx.Rollback()
		}
	}()
	_, err = tx.ExecContext(ctx, "INSERT INTO foo (val) VALUES ($1)", value1)
	if err != nil {
		return err
	}
	// … d'autres insertions
	return nil
}
```

Le `defer` fait tout le travail de fin : s'il n'y a pas d'erreur, il valide ; si l'une des étapes a échoué, ou si la validation elle-même échoue, il annule. Le corps de la fonction se contente de `return err` à chaque échec. Sans retour nommé, le `defer` ne pourrait pas modifier la valeur renvoyée.

> **Sans retour nommé :** `return n` copie `n` dans la valeur de retour *avant* l'exécution des `defer`. Modifier `n` ensuite ne change rien à ce qui est renvoyé.

::checkpoint{id="c3"}


## Motif : renvoyer le nettoyage avec la ressource

Une fonction qui acquiert une ressource peut aussi renvoyer **la fonction qui la libère** :

```go
func getFile(name string) (*os.File, func(), error) {
	file, err := os.Open(name)
	if err != nil {
		return nil, nil, err
	}
	return file, func() { file.Close() }, nil
}

f, closer, err := getFile(os.Args[1])
if err != nil {
	log.Fatal(err)
}
defer closer()
```

Comme Go interdit les variables inutilisées, l'appelant **ne peut pas oublier** d'utiliser `closer` : le code ne compile pas tant qu'il ne le fait pas. C'est une façon élégante de rappeler à l'appelant qu'il y a quelque chose à libérer.

### Pourquoi pas des blocs `try/finally` ?

Les langages à blocs (`try/finally`, `begin/ensure`) ajoutent un niveau d'indentation par ressource. Une étude sur la complexité du code a identifié l'**imbrication** comme l'un des facteurs qui la font croître le plus. Avec `defer`, le nettoyage reste à plat, juste sous l'acquisition.

> **Sous le capot :** depuis Go 1.14, la plupart des `defer` ne coûtent presque rien. Le compilateur les « déplie » (*open-coded defers*) : il copie l'appel différé à chaque sortie de la fonction, et tient un octet de bits qui dit quels `defer` ont été atteints. Cet octet explique la limite : au plus 8 `defer` par fonction (`maxOpenDefers = 8` dans `cmd/compile/internal/walk/walk.go`). Le compilateur renonce aussi à cette optimisation pour un `defer` **dans une boucle** (le nombre d'appels n'est pas connu à la compilation) ou quand le produit « nombre de `return` × nombre de `defer` » dépasse 15 (`ssagen/ssa.go`). Dans ces cas, chaque `defer` crée un enregistrement que le runtime dépile au retour, comme avant Go 1.14.


> **Si tu viens de Java/Groovy.** `defer` remplace `try/finally` et le *try-with-resources* : il s'écrit juste après l'ouverture de la ressource (`f, err := os.Open(…)` puis `defer f.Close()`), et s'exécute à la sortie de la **fonction**, pas du bloc. Dans une boucle qui ouvre 1 000 fichiers, les 1 000 `Close` attendent donc la fin de la fonction : extrais le corps de la boucle dans une fonction.


## Pièges fréquents

- **`defer` dans une boucle** : les appels s'accumulent jusqu'à la fin de la **fonction**, pas de l'itération. Pour libérer à chaque tour, extrais le corps dans une fonction.
- **Évaluation immédiate des arguments** : `defer fmt.Println(x)` affiche la valeur de `x` à l'instant du `defer`.
- **Oublier de vérifier l'erreur avant le `defer`** : fais `defer f.Close()` seulement une fois `err == nil`, sinon `f` peut être `nil`.
- **`:=` qui masque le retour nommé** dans le corps : le `defer` modifie le bon `err`, mais le corps en remplit un autre.

## À retenir

- `defer` repousse un appel à la sortie de la fonction : fin normale, `return` anticipé ou panique.
- Plusieurs `defer` s'exécutent en ordre inverse ; leurs arguments sont évalués à l'enregistrement.
- Avec des retours nommés, un `defer` peut lire et modifier le résultat, par exemple pour valider ou annuler une transaction.
- Renvoyer une fonction de nettoyage avec la ressource force l'appelant à penser à la libérer.

## Pour aller plus loin

- [Defer, Panic, and Recover](https://go.dev/blog/defer-panic-and-recover) : l'article d'origine du blog Go, avec les trois règles de defer.
- [Go by Example : Defer](https://gobyexample.com/defer) : l'usage courant avec les fichiers.
