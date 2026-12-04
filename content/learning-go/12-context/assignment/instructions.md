# Les exercices du livre : délai, somme aléatoire et niveau de journal

Le chapitre 14 de *Learning Go* se termine par trois exercices. Tu les réalises ici, rendus testables.

## 1. Un middleware de délai (`timeout.go`)

`Timeout(ms)` renvoie un `func(http.Handler) http.Handler` : chaque requête reçoit un contexte qui expire après `ms` millisecondes. Ce contexte **enveloppe** celui de la requête, pour garder ses valeurs et son annulation.

## 2. Une somme jusqu'à 1234 ou 2 secondes (`sum.go`)

Le livre demande d'additionner des nombres aléatoires de 0 à 100 000 000 (exclu) jusqu'à tirer 1234, ou jusqu'à 2 secondes, puis d'afficher la somme, le nombre de tirages et la raison de l'arrêt.

- **`SumUntil(ctx, next, stop)`** fait le travail, avec un générateur et un contexte reçus en paramètres, pour que les tests en aient le contrôle. Le nombre `stop` est compté dans la somme et dans les tirages. La raison vaut `"number reached"` ou `"timeout"` (contexte terminé, quelle qu'en soit la cause). Si le contexte est déjà terminé, aucun tirage n'a lieu.
- **`RandomSum()`** est l'exercice tel que le livre l'écrit, avec `math/rand/v2`.

## 3. Le niveau de journal dans le contexte (`level.go`)

- Le type `Level` et les constantes `Debug` et `Info` sont fournis.
- **`ContextWithLevel`** et **`LevelFromContext`** rangent et lisent le niveau, avec une clé qu'aucun autre package ne peut reproduire.
- **`LevelMiddleware`** lit le paramètre de requête `log_level`. Seules les valeurs `debug` et `info` (en minuscules) sont rangées ; toute autre valeur, ou son absence, ne range rien.
- Complète le `TODO` de **`Log`**, dont la logique vient du livre : sans niveau valide dans le contexte, rien n'est écrit.

## Évaluation

Les tests comptent pour la moitié. Le reste porte sur l'usage du contexte (enveloppe, `cancel`, clés) et la lisibilité.
