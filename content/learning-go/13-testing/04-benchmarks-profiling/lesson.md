---
id: go-ch13-l04
title: "Mesurer avant d'optimiser : benchmarks et profils"
source: { chapter: 15, pages: "417-421" }
duration_min: 50
concepts:
  - id: go-bench-basics
    label: "Un benchmark est une fonction BenchmarkXxx(b *testing.B) lancée par go test -bench ; go test la rappelle avec un b.N croissant jusqu'à atteindre la durée visée, puis affiche le temps par opération"
  - id: go-bench-loop
    label: "Depuis Go 1.24, for b.Loop() remplace la boucle sur b.N : la fonction n'est appelée qu'une fois, la préparation n'est pas chronométrée, et le compilateur ne peut pas supprimer l'appel mesuré"
  - id: go-bench-allocs
    label: "-benchmem ou b.ReportAllocs() ajoutent les octets et le nombre d'allocations par opération ; testing.AllocsPerRun les compte dans un test ordinaire"
  - id: go-bench-optimize
    label: "La plupart des gains viennent d'allocations évitées : réutiliser un tampon, réserver la bonne taille une fois, éviter fmt dans une boucle chaude"
  - id: go-pprof
    label: "go test -cpuprofile et -memprofile écrivent des profils que go tool pprof analyse : flat est le temps passé dans la fonction elle-même, cum le temps avec ce qu'elle appelle"
glossary:
  - term: "benchmark"
    definition: "Mesure répétée du temps (et de la mémoire) que prend une opération, pour comparer deux versions d'un code. En français : banc d'essai."
  - term: "allocation"
    definition: "Réservation de mémoire sur le tas, que le ramasse-miettes devra libérer. Une variable qui ne quitte pas sa fonction reste en général sur la pile, sans allocation."
  - term: "profil"
    definition: "Relevé, pendant l'exécution, de l'endroit où le programme passe son temps ou alloue sa mémoire, fonction par fonction."
visuals: [go-ch13-bench-ramp]
labs: [go-ch13-l04-lab-alloc-budget]
xp: 70
checkpoints:
  - id: c1
    type: single
    prompt: "Que veut dire la ligne `BenchmarkFileLen1-12  25  47201025 ns/op  65342 B/op  65208 allocs/op` ?"
    choices:
      - "12 opérations ont pris 25 ns"
      - "GOMAXPROCS valait 12, la dernière série a fait 25 tours, chaque tour a pris 47 ms, alloué 65 342 octets en 65 208 allocations"
      - "Le benchmark a échoué 25 fois"
      - "Le fichier fait 65 342 octets, lus en 25 ms"
    answer: 1
    explanation: "Ce sont les cinq colonnes que détaille le livre. Avec un tampon d'un octet, FileLen alloue un tampon à chaque lecture : presque une allocation par octet."
    concept: go-bench-allocs
  - id: c2
    type: single
    prompt: "Un benchmark à l'ancienne ajoute b.N à une slice à chaque appel. Sur une machine, une opération prend 34 ns et -benchtime vaut 200ms. Que contient la slice à la fin ?"
    choices:
      - "[6107990] : la fonction n'est appelée qu'une fois"
      - "[1 100 10000 1000000 6107990] : go test rappelle la fonction avec un b.N croissant"
      - "[1 2 3 4 5]"
      - "[200]"
    answer: 1
    explanation: "Vérifié avec Go 1.27. Après chaque appel, go test prévoit le b.N qui atteindra la durée visée, avec 20 % de marge, mais jamais plus de 100 fois le précédent. D'où 1, 100, 10 000, 1 000 000, puis la valeur finale."
    concept: go-bench-basics
  - id: c3
    type: code-output
    prompt: "On lit 1000 octets par paquets de 100. Qu'affiche ce programme ?"
    code: |
      package main

      import (
      	"bytes"
      	"fmt"
      	"testing"
      )

      var data = bytes.Repeat([]byte("x"), 1000)

      func read(size int, reuse bool) int {
      	r := bytes.NewReader(data)
      	n := 0
      	var buf []byte
      	if reuse {
      		buf = make([]byte, size)
      	}
      	for {
      		if !reuse {
      			buf = make([]byte, size)
      		}
      		m, err := r.Read(buf)
      		n += m
      		if err != nil {
      			return n
      		}
      	}
      }

      func main() {
      	fmt.Println(testing.AllocsPerRun(100, func() { read(100, false) }))
      	fmt.Println(testing.AllocsPerRun(100, func() { read(100, true) }))
      	fmt.Println(testing.AllocsPerRun(100, func() {
      		buf := make([]byte, 100)
      		_ = buf
      	}))
      }
    answer: |
      11
      1
      0
    explanation: "10 lectures pleines plus la lecture qui renvoie io.EOF : 11 tampons, contre 1 s'il est créé avant la boucle. C'est l'amélioration du livre sur FileLen. Le dernier cas : une taille constante et un tampon qui ne quitte pas la fonction, le compilateur le place sur la pile. Vérifié avec Go 1.27."
    concept: go-bench-optimize
  - id: c4
    type: single
    prompt: "Un benchmark prépare 50 ms de données avant `for i := 0; i < b.N; i++`. Que se passe-t-il ?"
    choices:
      - "Rien : la préparation n'est jamais mesurée"
      - "La préparation est refaite à chaque appel de la fonction et comptée dans le temps mesuré, sauf si tu appelles b.ResetTimer() ; avec for b.Loop(), elle est faite une fois et exclue"
      - "Le benchmark échoue"
      - "go test la déplace hors du benchmark"
    answer: 1
    explanation: "Vérifié avec Go 1.27 : 44 ns/op avec b.N contre 34 ns/op avec b.Loop, pour la même opération et 50 ms de préparation."
    concept: go-bench-loop
  - id: c5
    type: single
    prompt: "Dans `go tool pprof -top`, strings.Repeat a flat = 70ms et cum = 210ms. Que comprendre ?"
    choices:
      - "La mesure est fausse"
      - "70 ms passées dans le code de Repeat lui-même, 210 ms en comptant les fonctions qu'il appelle (ici, l'allocation de mémoire)"
      - "Repeat a été appelé 70 fois"
      - "Repeat a pris 280 ms"
    answer: 1
    explanation: "Une fonction dont cum est bien plus grand que flat délègue l'essentiel de son temps. Ici, le profil montre que l'allocation coûte plus que la copie."
    concept: go-pprof
---

## « C'est lent » ne suffit pas

Le tableau de bord de Relay est lent. Un collègue propose de remplacer `fmt.Sprintf` par de la concaténation, un autre de mettre un cache, un troisième de tout réécrire. Chacun a une intuition, et aucun n'a de chiffre.

Le livre est net : avant de passer du temps sur une optimisation, vérifie qu'elle est **nécessaire**. Si le programme répond assez vite et utilise une mémoire acceptable, ton temps est mieux employé ailleurs. C'est le besoin métier qui dit ce qu'est « assez vite ». Et s'il faut optimiser, on **mesure** d'abord, puis on mesure à nouveau après le changement.

## Un benchmark

Le livre mesure une fonction qui compte les octets d'un fichier en le lisant par blocs de `bufsize` octets :

```go
func FileLen(f string, bufsize int) (int, error) {
	file, err := os.Open(f)
	if err != nil {
		return 0, err
	}
	defer file.Close()
	count := 0
	for {
		buf := make([]byte, bufsize)
		num, err := file.Read(buf)
		count += num
		if err != nil {
			break
		}
	}
	return count, nil
}
```

Un benchmark est une fonction `BenchmarkXxx(b *testing.B)` dans un fichier de test. `*testing.B` sait tout ce que sait `*testing.T`, plus la mesure :

```go
var blackhole int

func BenchmarkFileLen1(b *testing.B) {
	for i := 0; i < b.N; i++ {
		result, err := FileLen("testdata/data.txt", 1)
		if err != nil {
			b.Fatal(err)
		}
		blackhole = result
	}
}
```

`go test -bench=.` lance les benchmarks, **après** les tests : on ne mesure que du code qui passe ses tests. `-benchmem` ajoute la mémoire.

::checkpoint{id="c1"}

## D'où vient b.N ?

Tu ne choisis pas le nombre de tours. `go test` appelle ta fonction avec `b.N = 1`, regarde le temps, prévoit un `b.N` plus grand, et recommence jusqu'à ce qu'un appel dure au moins `-benchtime` (1 seconde par défaut).

::checkpoint{id="c2"}

Joue avec le coût d'une opération et la durée visée. Puis ajoute une préparation avant la boucle, et coche `b.Loop` :

::visual{id="go-ch13-bench-ramp"}

Deux conséquences de ce mécanisme :

- une **préparation** placée avant la boucle est refaite à chaque appel, et comptée dans le temps, sauf si tu appelles `b.ResetTimer()` juste avant la boucle ;
- si le résultat de l'appel n'est jamais utilisé, le compilateur peut supprimer l'appel : le livre l'écrit dans une variable de paquet, `blackhole`.

## b.Loop : la boucle moderne

Go 1.24 a ajouté une boucle qui règle ces deux problèmes, et qui est aujourd'hui recommandée :

```go
func BenchmarkFileLen1(b *testing.B) {
	for b.Loop() {
		if _, err := FileLen("testdata/data.txt", 1); err != nil {
			b.Fatal(err)
		}
	}
}
```

Avec `b.Loop`, ta fonction n'est appelée **qu'une fois** : c'est la boucle qui enchaîne les tours. Ce qui précède la boucle n'est pas chronométré, et le compilateur garde les appels faits dans la boucle, sans `blackhole`.

::checkpoint{id="c4"}

> **Sous le capot :** vérifié avec Go 1.27. Un benchmark à l'ancienne, appelé avec `-benchtime=200ms`, a reçu successivement `b.N` = 1, 100, 10 000, 1 000 000 puis 6 107 990. Le même code écrit avec `b.Loop` n'a été appelé qu'une fois. Le premier `b.Loop()` remet le chronomètre à zéro, et la boucle ajuste elle-même le nombre de tours.

## Lire les allocations

Le livre compare des tampons de 1 à 100 000 octets avec `b.Run`, comme `t.Run` dans un test de table :

```go
for _, v := range []int{1, 10, 100, 1000, 10000, 100000} {
	b.Run(fmt.Sprintf("FileLen-%d", v), func(b *testing.B) { … })
}
```

Le temps baisse quand le tampon grandit, jusqu'à dépasser la taille du fichier. Mais le gain le plus net vient d'ailleurs : sortir le `make` de la boucle. Le nombre d'allocations tombe à 4 pour toutes les tailles.

::checkpoint{id="c3"}

Pour garder ce gain, tu n'as pas besoin d'un benchmark dans ta suite de tests : **`testing.AllocsPerRun(n, f)`** compte les allocations moyennes d'un appel, et un test ordinaire peut vérifier un budget. Le temps varie selon la machine, mais pas le nombre d'allocations : c'est une valeur fiable à tester.

> **Sous le capot :** vérifié avec Go 1.27. Dans le lab de cette leçon, la version d'origine de `Summary` (concaténation et `fmt.Sprintf`) fait **298 allocations** et 16,9 µs pour 50 jobs. La version avec `strings.Builder`, `Grow` et `strconv.AppendInt` en fait **une**, en 1,1 µs. Le compilateur décide de ce qui va sur le tas : `go build -gcflags=-m` affiche ses décisions, comme « make([]byte, size) escapes to heap ».

Pour comparer deux versions sérieusement, lance chaque benchmark plusieurs fois (`-count=10`) et compare les séries avec l'outil `benchstat` de l'équipe Go, qui dit si l'écart dépasse le bruit.

## Le profil : où va le temps ?

Un benchmark te dit **combien**. Un profil te dit **où**. Le livre s'arrête là et renvoie vers des ressources en ligne ; voici le minimum pour démarrer.

```
$ go test -run='^$' -bench=Summary -cpuprofile=cpu.out -memprofile=mem.out
$ go tool pprof -top cpu.out
$ go tool pprof -sample_index=alloc_space -top mem.out
```

Chaque ligne de `-top` a deux colonnes clés :

- **flat** : le temps passé dans le code de la fonction elle-même ;
- **cum** : le temps en comptant tout ce qu'elle appelle.

::checkpoint{id="c5"}

`go tool pprof -http=:8080 cpu.out` ouvre la même analyse dans le navigateur, avec un graphe d'appels et un flame graph. Pour un serveur en production, le paquet `net/http/pprof` expose les profils sur une route HTTP ; garde-la sur un port privé.

> **Sous le capot :** vérifié avec Go 1.27. Avec `-cpuprofile`, `go test` garde aussi le binaire de test (`summary.test`) dans le répertoire : pprof en a besoin pour retrouver les noms des fonctions. Le profil CPU échantillonne la pile 100 fois par seconde : un benchmark trop court donne trop peu d'échantillons pour conclure.

> **Si tu viens de Java/Groovy :** `testing.B` joue le rôle de JMH, sans plugin Maven ni annotations `@Benchmark` et `@Warmup`. Il n'y a pas de JIT à faire chauffer : le code Go est compilé à l'avance, et la mesure se stabilise plus vite. `b.Loop` règle le même problème que le `Blackhole` de JMH, celui d'un calcul que l'optimiseur supprime. `pprof` tient la place de JFR et de async-profiler, et le `-gcflags=-m` correspond à l'analyse d'échappement de la JVM, mais Go te montre ses décisions au moment de la compilation.

> **Dans Laravel Go :** le compromis vitesse contre coût est réglable là où il compte. Pour les mots de passe, la lenteur est voulue : « Bcrypt is a great choice for passwords because you can tune how long a hash takes, and raise it as hardware gets faster. » Et les tests la réduisent pour garder une suite rapide : « Tests that use laraveltest.New, as the tests in new applications do, automatically hash with 4 rounds to stay fast » ([Hashing](https://laravel.com/go/docs/hashing)). Un benchmark de ton propre code de connexion te dira combien coûte chaque tour en production. Documentation 0.x consultée le 3 décembre 2026.

## Pièges fréquents

- **Optimiser sans mesurer**, ou mesurer une seule fois.
- **Une préparation coûteuse dans le temps mesuré** avec `b.N` : `b.ResetTimer()`, ou mieux `b.Loop()`.
- **Un résultat inutilisé** dans une boucle sur `b.N` : le compilateur peut supprimer l'appel.
- **Tester un temps** dans une suite de tests : il varie. Teste plutôt un nombre d'allocations.
- **Allouer dans une boucle chaude** : `make`, `fmt.Sprintf` et la concaténation `+=` allouent à chaque tour.
- **Lire flat sans cum**, et accuser une fonction qui ne fait que déléguer.

## À retenir

- `func BenchmarkXxx(b *testing.B) { for b.Loop() { … } }`, lancé par `go test -bench=. -benchmem`.
- Les colonnes : nom-GOMAXPROCS, nombre de tours, ns/op, B/op, allocs/op.
- `testing.AllocsPerRun` pour vérifier un budget d'allocations dans un test.
- `-cpuprofile`, `-memprofile`, `go tool pprof -top` : flat (soi-même) et cum (avec les appelés).

## Pour aller plus loin

- [La documentation de testing.B et de b.Loop](https://pkg.go.dev/testing#B.Loop)
- [More predictable benchmarking with testing.B.Loop, sur le blog Go](https://go.dev/blog/testing-b-loop)
- [Profiling Go Programs, sur le blog Go](https://go.dev/blog/pprof)
- [Profiling Go programs with pprof, par Julia Evans, l'article que cite le livre](https://jvns.ca/blog/2017/09/24/profiling-go-with-pprof/)
- [benchstat](https://pkg.go.dev/golang.org/x/perf/cmd/benchstat)

> **Source :** *Learning Go*, 2e éd., chapitre 15, pages 417 à 421. `b.Loop`, `testing.AllocsPerRun` et pprof sont des compléments.
