# Fuzzer le format des lots de jobs

Relay accepte des lots de jobs envoyés en fichier texte : une ligne avec le nombre de jobs, puis une ligne `priorité|nom` par job. `Decode` lit ce format, `Encode` l'écrit ; les règles exactes sont en tête de `batch.go`.

Les tests unitaires existants passent. Mais ce fichier vient de l'extérieur, et **toute donnée extérieure est suspecte**. Le code contient au moins trois bugs qu'aucun test n'a vus.

## Étape 1 : écrire la cible de fuzz, dans `batch_fuzz_test.go`

Complète `FuzzRoundTrip`, en gardant la forme `f.Fuzz(func(t *testing.T, data []byte) { … })` :

1. ajoute quelques graines avec `f.Add`, dont un lot vide (`"0\n"`) ;
2. décode `data` ; si `Decode` renvoie une erreur, l'entrée est refusée proprement : `t.Skip` ;
3. sinon, la propriété : `Encode` doit réussir, et `Decode` du résultat doit redonner **exactement** le même lot (`slices.Equal`). Toute autre situation est un échec.

## Étape 2 : corriger `batch.go`

Le correcteur lance une **vraie session de fuzzing de 8 secondes** sur ton code avec ta cible, et t'affiche l'entrée qui casse quelque chose, déjà réduite au minimum. Corrige, relance, recommence jusqu'à ce qu'il ne trouve plus rien. Les règles attendues :

- un nombre de jobs négatif ou supérieur à `MaxJobs` renvoie une erreur `ErrCount`, sans paniquer ni réserver de mémoire ;
- un nom qui contient `\r` est refusé par `Decode` et par `Encode` avec `ErrBadName` ;
- `Encode` écrit les noms tels quels : `Decode(Encode(jobs))` redonne `jobs`.

## Comment c'est noté

1. Des tests de non-régression sur les entrées trouvées, et un petit fuzzer déterministe de 30 000 entrées sur ton code.
2. **Ta cible de fuzz est testée elle-même** : le correcteur la lance sur cinq versions boguées d'un code de référence, avec un corpus qui contient l'entrée révélatrice de chaque bug. Elle doit échouer sur les cinq, et passer sur le code correct.
3. La session de fuzzing de 8 secondes ne doit rien trouver.

Le correcteur compile une version instrumentée de ton code pour le fuzzing : compte une trentaine de secondes par exécution.
