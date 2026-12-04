## Hint 1
`defer cancel()` est le bon réflexe… dans la fonction qui **utilise** le contexte jusqu'au bout. `Start` rend la main tout de suite : un `defer` y annule le contexte avant même que la boucle ait commencé. Ici, c'est l'appelant qui annule, avec `stop`.

## Hint 2
Un envoi `out <- id` bloque jusqu'à ce que quelqu'un lise. Si le consommateur est parti, il bloque pour toujours, et la vérification de `ctx.Done()` plus bas n'est jamais atteinte. Fais de chaque envoi un `select` avec un cas `<-ctx.Done()`. Même remède pour la lecture dans `Drain` : `for … range` ne regarde que le canal.

## Hint 3
`client.Do` n'annonce pas `context.Canceled` directement : il l'enveloppe dans un `*url.Error` (`Get "…": context canceled`). La comparaison `==` échoue ; `errors.Is` parcourt la chaîne d'enveloppes.
