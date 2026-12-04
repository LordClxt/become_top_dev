# Partager un budget de temps entre plusieurs appels

Une requête de Relay a 2 secondes pour répondre. Pendant ce temps, elle appelle un service de tarification, puis doit encore écrire en base et répondre. Si le service de tarification prend les 2 secondes, il ne reste rien pour la suite, et la requête échoue de toute façon.

La solution : donner à chaque appel **une part** du temps restant, et garder une réserve pour la suite.

## Ce que tu dois faire, dans `budget.go`

1. **`Remaining(ctx)`** renvoie le temps qui reste avant l'échéance de `ctx`, et `false` s'il n'y en a pas.
2. **`Reserve(ctx, keep, max)`** crée le contexte d'un appel :
   - son échéance est la plus proche de deux limites : l'échéance du parent **moins `keep`**, et maintenant **plus `max`** ;
   - sans échéance parente, seule la seconde compte ;
   - quand c'est cette échéance qui arrête l'enfant, `context.Cause` doit renvoyer `ErrBudget` (regarde `context.WithDeadlineCause`) ;
   - s'il reste `keep` ou moins, renvoie `nil, nil, ErrNoTime` sans créer de contexte.
3. **`Score(ctx, items, f)`** additionne `f(x)` pour chaque élément. Le calcul peut être long et n'appelle aucune bibliothèque qui surveille le contexte : vérifie toi-même `context.Cause(ctx)` **tous les 64 éléments** (au début de l'élément 0, 64, 128…). En cas d'arrêt, renvoie la somme partielle, le nombre d'éléments traités et la cause.

## Comment c'est vérifié

Les tests mesurent les échéances obtenues (à 50 ms près), laissent expirer un enfant pendant que le parent vit encore pour lire sa cause, et lancent `Score` sur 100 000 éléments lents avec un contexte de 50 ms.
