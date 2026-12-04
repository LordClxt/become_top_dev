# Boss : un moteur de tests de propriétés, avec réduction

Le fuzzer de Go a deux qualités que tu as vues à l'œuvre : il **rejoue** une exécution, et il **réduit** l'entrée qui échoue jusqu'à un exemple minimal. Tu vas construire un petit moteur qui fait la même chose pour des valeurs Go typées, à la manière de QuickCheck : `quick`.

```go
quick.Check(t, quick.SliceOf(quick.Int(0, 1000), 20), func(s []int) bool {
	return slices.IsSorted(Sort(s))
}, quick.Config{Seed: 42})
```

Les types et signatures sont fixés dans `quick.go`. Écris leur implémentation.

## Ce qui est attendu

**`Int(min, max)`**
- `Generate(r, size)` renvoie toujours un entier de `[min, max]`. Les petits `size` restent près de la cible, et `size = 100` couvre tout l'intervalle ;
- la **cible** est 0, ou la borne la plus proche de 0 si l'intervalle ne contient pas 0 ;
- `Shrink(v)` propose des candidats de plus en plus proches de `v` : la cible d'abord, puis par moitiés, jusqu'à `v ± 1`. Chaque candidat est strictement plus proche de la cible que `v`, et reste dans l'intervalle. `Shrink(cible)` ne propose rien.

**`SliceOf(g, maxLen)`**
- génère des slices de 0 à `min(maxLen, size)` éléments ;
- `Shrink` propose d'abord de **retirer des blocs** d'éléments, des plus grands aux plus petits, puis de **réduire chaque élément** avec `g.Shrink` ;
- un candidat ne partage jamais son tableau avec la slice d'origine.

**`Run(g, prop, cfg)`**
- tire `cfg.Tests` entrées (100 par défaut) avec un générateur `math/rand/v2` initialisé par `cfg.Seed`, avec un `size` qui grandit de 1 à 100 ;
- une propriété qui renvoie `false` **ou qui panique** a échoué ; garde la valeur de la panique ;
- à la première entrée qui échoue, réduis : prends le premier candidat qui échoue encore, et recommence à partir de lui, jusqu'à ce qu'aucun candidat n'échoue ou que `cfg.MaxShrinks` réductions (1000 par défaut) aient eu lieu ;
- la même graine donne exactement le même `Result`.

**`Check(t, g, prop, cfg)`** appelle `Run`, et en cas d'échec un seul `t.Errorf` qui contient le contre-exemple réduit, l'entrée d'origine et la graine.

## Comment c'est vérifié

Les tests sont lancés avec `-race`. Ils vérifient les intervalles, les candidats de réduction, et des contre-exemples minimaux qui n'ont qu'une réponse possible :

| Propriété | Générateur | Contre-exemple attendu |
|---|---|---|
| `x < 500` | `Int(0, 1000)` | `500` |
| `x > -50` | `Int(-1000, 1000)` | `-50` |
| `x < 15` | `Int(10, 20)` | `15` |
| tous les éléments `< 100` | `SliceOf(Int(0, 1000), 20)` | `[100]` |
| la slice est triée | `SliceOf(Int(0, 1000), 20)` | `[1 0]` |
| `len(s) < 4 \|\| s[3] < 900` | `SliceOf(Int(0, 1000), 10)` | `[0 0 0 900]` |

Une boucle de réduction qui ne termine pas fait échouer le test après 10 secondes. Pas d'indice pour ce boss.
