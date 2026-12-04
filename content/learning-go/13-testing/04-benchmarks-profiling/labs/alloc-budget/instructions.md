# Un budget d'une allocation

Le tableau de bord de Relay affiche une ligne de résumé par lot de jobs, par exemple `#1 send-email [x], #42 resize image [ ]`. Le profil mémoire de production désigne `Summary` : elle est appelée des milliers de fois par seconde et alloue à chaque morceau de texte.

## Étape 1 : mesurer, dans `summary_bench_test.go`

Écris `BenchmarkSummary` :

- prépare un lot de 50 jobs **avant** la boucle mesurée ;
- appelle `b.ReportAllocs()`, pour que la sortie montre `B/op` et `allocs/op` même sans `-benchmem` ;
- mesure avec `for b.Loop() { Summary(jobs) }`.

## Étape 2 : optimiser, dans `summary.go`

Réécris `Summary` pour qu'elle produise **exactement** le même texte, avec **au plus 1 allocation** pour 50 jobs, et aucune pour un lot vide.

Les outils de la bibliothèque standard suffisent :

- `strings.Builder`, et sa méthode `Grow` pour réserver la place en une fois ;
- `strconv.AppendInt`, qui écrit un nombre dans une slice que tu fournis, sans passer par `fmt`.

## Comment c'est vérifié

- Le texte produit est comparé à celui de la version d'origine sur plus de 200 lots, y compris des identifiants négatifs, `math.MaxInt` et des noms vides ou accentués.
- `testing.AllocsPerRun` compte les allocations : au plus 1 pour 50 jobs, 0 pour un lot vide.
- Ton benchmark est lancé avec `-bench=^BenchmarkSummary$ -benchtime=50x`, et sa sortie doit contenir `allocs/op`.

Aucun temps n'est vérifié : il varie d'une machine à l'autre. Le nombre d'allocations, lui, ne varie pas.
