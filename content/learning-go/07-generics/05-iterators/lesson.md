---
id: go-ch07-l05
title: "Itérateurs : range sur une fonction (Go 1.23)"
source: { chapter: 8, pages: "222", url: "https://go.dev/blog/range-functions" }
extra: true
duration_min: 50
concepts:
  - id: go-range-over-func
    label: "Depuis Go 1.23, range accepte une fonction func(yield func(V) bool) : le compilateur transforme le corps de la boucle en fonction yield ; break, continue, return et defer gardent leur sens habituel"
  - id: go-iter-seq
    label: "iter.Seq[V] et iter.Seq2[K, V] nomment les deux formes d'itérateur ; par convention, une méthode All renvoie un Seq2 et une fonction Values un Seq"
  - id: go-iterator-yield-false
    label: "Quand yield renvoie false (break, return), l'itérateur doit s'arrêter ; s'il continue, le programme panique : range function continued iteration after function for loop body returned false"
  - id: go-iterator-laziness
    label: "Les adaptateurs (Filter, Map, Take) composent des itérateurs sans rien calculer d'avance : seules les valeurs demandées par la boucle sont produites"
  - id: go-iter-pull
    label: "iter.Pull transforme un itérateur « push » en paire next/stop pour tirer les valeurs une à une (parcourir deux séquences ensemble) ; stop doit toujours être appelé"
glossary:
  - term: "itérateur"
    definition: "En Go, une fonction qui reçoit une fonction yield et l'appelle pour chaque valeur, tant que yield renvoie true."
  - term: "yield"
    definition: "La fonction que l'itérateur appelle pour transmettre une valeur à la boucle. Elle renvoie false quand la boucle veut s'arrêter."
  - term: "itérateur push / pull"
    definition: "Push : l'itérateur pousse les valeurs vers la boucle (iter.Seq). Pull : l'appelant les tire une à une avec next() (iter.Pull, ou Iterator en Java)."
  - term: "paresseux"
    definition: "Qui ne calcule une valeur qu'au moment où on la demande."
visuals: [go-ch07-yield-flow]
labs: [go-ch07-l05-lab-job-iterators]
xp: 50
checkpoints:
  - id: c1
    type: code-output
    prompt: "Qu'affiche ce programme ? (Les deux fonctions écrivent sur la même ligne.)"
    code: |
      package main

      import (
      	"fmt"
      	"iter"
      )

      func Count(n int) iter.Seq[int] {
      	return func(yield func(int) bool) {
      		for i := 1; i <= n; i++ {
      			fmt.Print("p", i, " ")
      			if !yield(i) {
      				return
      			}
      		}
      	}
      }

      func main() {
      	for v := range Count(3) {
      		fmt.Print("r", v, " ")
      		if v == 2 {
      			break
      		}
      	}
      }
    answer: "p1 r1 p2 r2"
    explanation: "Le contrôle alterne : Count produit 1, le corps de la boucle l'affiche, Count produit 2, le corps l'affiche puis fait break. yield(2) renvoie false et Count s'arrête : 3 n'est jamais produit."
    concept: go-range-over-func
  - id: c2
    type: single
    prompt: "Un itérateur appelle `yield(1)` puis `yield(2)` sans regarder ce que renvoie yield. Que se passe-t-il avec `for v := range it { break }` ?"
    choices:
      - "La boucle s'arrête, et la deuxième valeur est ignorée en silence"
      - "Le programme panique : « range function continued iteration after function for loop body returned false »"
      - "Le compilateur refuse l'itérateur"
      - "La boucle reprend après le break et affiche 2"
    answer: 1
    explanation: "Après un break, le corps de la boucle ne doit plus jamais s'exécuter. Le runtime détecte l'appel de trop et panique : un itérateur doit toujours tester le résultat de yield."
    concept: go-iterator-yield-false
  - id: c3
    type: code-output
    prompt: "Des itérateurs de la bibliothèque standard. Qu'affiche ce code ?"
    code: |
      m := map[string]int{"b": 2, "a": 1, "c": 3}
      fmt.Println(slices.Sorted(maps.Keys(m)))
      fmt.Println(slices.Collect(slices.Chunk([]int{1, 2, 3, 4, 5}, 2)))
    answer: |
      [a b c]
      [[1 2] [3 4] [5]]
    explanation: "maps.Keys renvoie un iter.Seq des clés (dans un ordre aléatoire) que slices.Sorted collecte et trie. slices.Chunk renvoie un iter.Seq de sous-slices, que slices.Collect rassemble."
    concept: go-iter-seq
  - id: c4
    type: single
    prompt: "Pourquoi utiliser `iter.Pull` pour associer deux séquences élément par élément ?"
    choices:
      - "Parce que range ne fonctionne pas sur un iter.Seq"
      - "Parce qu'avec range, c'est l'itérateur qui mène : on ne peut pas avancer dans deux séquences au même rythme avec deux boucles imbriquées. Pull donne une fonction next pour tirer les valeurs de l'une pendant qu'on parcourt l'autre ; il faut appeler stop"
      - "Parce que Pull est plus rapide que range"
      - "Parce que Pull copie la séquence dans un slice"
    answer: 1
    explanation: "Deux range imbriqués parcourent toutes les paires (a₁b₁, a₁b₂…), pas a₁b₁ puis a₂b₂. Pull inverse le contrôle ; stop libère l'itérateur si on s'arrête avant sa fin."
    concept: go-iter-pull
---

> **Leçon complémentaire.** Les itérateurs sont arrivés avec Go 1.23, après la rédaction du livre, qui note encore qu'on « ne peut pas utiliser range sur un conteneur défini par l'utilisateur ». Tout ce qui suit a été vérifié avec Go 1.27.

## Pourquoi c'est important

Relay garde l'historique des derniers jobs dans un anneau de taille fixe. Le tableau de bord veut le parcourir. Avant Go 1.23, trois solutions, toutes imparfaites :

1. **Renvoyer une copie** (`func (r *Ring) Jobs() []Job`) : une allocation de toute la liste à chaque appel, même pour lire le premier job.
2. **Prendre une fonction** (`r.Each(func(j Job) bool {…})`) : pas de copie, mais `break` et `return` ne marchent pas dans la fonction ; il faut renvoyer `false` à la main, et un `return` à l'intérieur ne sort pas de la fonction appelante.
3. **Renvoyer un channel** : une goroutine par parcours, environ 50 fois plus lent, et une goroutine bloquée pour toujours si la boucle s'arrête avant la fin (module 10).

Go 1.23 a gardé l'idée de la solution 2 et a demandé au compilateur de la rendre aussi naturelle qu'une boucle sur un slice.

## L'idée : range sur une fonction

Un itérateur est une fonction qui reçoit une fonction `yield` et l'appelle pour chaque valeur :

```go
func (r *Ring) Backward() iter.Seq[Job] {
	return func(yield func(Job) bool) {
		for i := r.n - 1; i >= 0; i-- {
			if !yield(r.buf[(r.start+i)%len(r.buf)]) {
				return // la boucle a demandé l'arrêt
			}
		}
	}
}

for j := range ring.Backward() {
	fmt.Println(j.ID)
}
```

Le package `iter` nomme les deux formes :

```go
type Seq[V any] func(yield func(V) bool)
type Seq2[K, V any] func(yield func(K, V) bool)
```

`Seq` donne une valeur par tour (`for v := range seq`), `Seq2` en donne deux (`for k, v := range seq2`), comme l'index et la valeur d'un slice. Par convention, une méthode `All` renvoie un `Seq2` (position et valeur), et une méthode `Backward` ou `Values` un `Seq`.

Le compilateur réécrit le corps de la boucle en une fonction, qu'il passe comme `yield`. Le contrôle fait donc des allers-retours : l'itérateur produit une valeur, le corps s'exécute, l'itérateur reprend.

::checkpoint{id="c1"}

::visual{id="go-ch07-yield-flow"}

## La règle d'or : s'arrêter quand yield renvoie false

`yield` renvoie `false` quand le corps de la boucle y met fin : `break`, ou `return` vers la fonction appelante. La spécification le dit ainsi : « yield returns false and must not be called again ». L'itérateur doit alors rendre la main **sans plus jamais appeler yield**. S'il continue, le runtime l'arrête net :

```text
panic: runtime error: range function continued iteration after function for loop body returned false
```

::checkpoint{id="c2"}

En échange, le corps de la boucle garde tout son sens : `return` sort de la fonction qui contient la boucle (pas seulement du corps), et un `defer` écrit dans la boucle s'exécute à la fin de cette fonction, comme avec une boucle ordinaire.

## Composer sans rien calculer d'avance

Un adaptateur prend un itérateur et en renvoie un autre :

```go
func Filter[V any](seq iter.Seq[V], keep func(V) bool) iter.Seq[V] {
	return func(yield func(V) bool) {
		for v := range seq {
			if keep(v) && !yield(v) {
				return
			}
		}
	}
}
```

`Filter(Count(1_000_000), pair)` ne calcule **rien** : il renvoie une fonction. Les valeurs ne sont produites qu'au moment où une boucle les demande, une par une, et s'arrêtent avec elle. On peut donc enchaîner `Filter`, `Map` et `Take` sur une source infinie.

La bibliothèque standard fournit déjà les itérateurs courants :

- `slices.All`, `slices.Values`, `slices.Backward`, `slices.Chunk` produisent des itérateurs à partir d'un slice ;
- `slices.Collect`, `slices.Sorted`, `slices.AppendSeq` construisent un slice à partir d'un itérateur ;
- `maps.Keys`, `maps.Values`, `maps.All` parcourent une map ; `maps.Collect` et `maps.Insert` en remplissent une.

::checkpoint{id="c3"}

## Tirer plutôt que pousser : iter.Pull

Avec `range`, c'est l'itérateur qui mène. Pour avancer dans **deux** séquences au même rythme (associer le premier job au premier libellé, le deuxième au deuxième…), deux boucles imbriquées ne conviennent pas. `iter.Pull` renverse le contrôle :

```go
next, stop := iter.Pull(labels)
defer stop()
for job := range jobs {
	label, ok := next()
	if !ok {
		return
	}
	// …
}
```

`next()` renvoie la valeur suivante et `false` à la fin. `stop()` signale qu'on n'en veut plus : l'itérateur voit `yield` renvoyer `false` et peut libérer ses ressources. **Oublier `stop`** laisse l'itérateur suspendu en mémoire.

::checkpoint{id="c4"}

> **Sous le capot :** dans l'assembleur, le corps de `for v := range Count(10)` dans `main` devient une fonction nommée `main.main-range1` : c'est le `yield` que reçoit l'itérateur. Quand l'itérateur et le corps sont assez petits, le compilateur intègre tout (« inlining call to seq.func1 ») et le coût disparaît : dans le bac à sable du cours, sommer un million d'entiers prend 2,1 ms avec un slice, 2,1 ms avec un `iter.Seq` (0 allocation), et 115 ms avec un channel et une goroutine. `iter.Pull`, lui, s'appuie sur des coroutines du runtime (`runtime.newcoro`, `coroswitch`) : chaque `next()` est un changement de contexte, plus cher qu'un appel de `yield`. Préfère `range`, et garde `Pull` pour les cas où il est indispensable. Vérifié avec Go 1.27.

> **Si tu viens de Java/Groovy :** un `Iterator<T>` Java est un itérateur **pull** (`hasNext`/`next`) ; l'itérateur Go est **push**, comme `Iterable.forEach` ou le `each { }` de Groovy. La différence : dans un `each` Groovy, `return` ne fait que passer à l'élément suivant, et sortir tôt demande `find`, `any` ou une exception ; en Go, `break` et `return` fonctionnent dans le corps de la boucle. La chaîne `Filter`/`Map`/`Take` ressemble à un `Stream` Java (paresseux, une valeur à la fois), mais sans type spécial : un itérateur n'est qu'une fonction. `iter.Pull` fournit l'équivalent d'un `Iterator` quand on en a besoin.

> **Dans Laravel Go :** pour traiter une grande table sans tout charger en mémoire, la documentation recommande `for subscriber, err := range db.Cursor[Subscriber](ctx, "select * from subscribers order by id")`. C'est un `iter.Seq2` dont la deuxième valeur est une erreur : chaque ligne arrive avec l'erreur éventuelle de sa lecture. La documentation prévient que le curseur « garde une connexion du pool jusqu'à la fin de la boucle » : il faut donc laisser le travail lent hors de la boucle, et un `break` libère la connexion, ce qui est exactement le rôle du `false` renvoyé par `yield` ([Database](https://laravel.com/go/docs/database)). Documentation 0.x consultée le 3 décembre 2026.

## Pièges fréquents

- **Ignorer le résultat de `yield`** : panique au premier `break`.
- **Oublier `stop` après `iter.Pull`** : l'itérateur reste suspendu en mémoire.
- **Croire qu'un adaptateur calcule tout de suite** : rien ne se passe avant la boucle, et une source infinie ne pose aucun problème tant que la boucle s'arrête.
- **Parcourir deux fois un itérateur à usage unique** : un itérateur qui lit un fichier ou un curseur de base de données ne peut souvent servir qu'une fois. Les itérateurs d'un slice ou d'une map, eux, peuvent être relancés.
- **Utiliser un channel comme générateur** : plus lent, et une goroutine fuit si la boucle s'arrête avant la fin.

## À retenir

- Un itérateur est une fonction `func(yield func(V) bool)` ; `iter.Seq` et `iter.Seq2` la nomment.
- `range` transforme le corps de la boucle en `yield` ; `break`, `return` et `defer` gardent leur sens.
- Quand `yield` renvoie `false`, l'itérateur s'arrête.
- Les adaptateurs sont paresseux ; `slices` et `maps` en fournissent déjà beaucoup.
- `iter.Pull` donne `next` et `stop` pour tirer les valeurs ; toujours appeler `stop`.

## Pour aller plus loin

- [Le blog Go : Range Over Function Types](https://go.dev/blog/range-functions)
- [La documentation du package iter](https://pkg.go.dev/iter)
- [La spécification : l'instruction for avec range](https://go.dev/ref/spec#For_range)
