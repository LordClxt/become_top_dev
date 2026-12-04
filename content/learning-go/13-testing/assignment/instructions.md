# Les exercices du livre : couvrir, trouver la course, fuzzer le parseur

Le chapitre se termine par trois exercices sur une petite application web. Le livre la fournit en téléchargement ; les exercices tournent sans réseau, alors en voici une du même genre : `calc`, un service qui calcule des opérations.

- `POST /calc` reçoit un corps de trois lignes (l'opérateur `+`, `-`, `*` ou `/`, puis deux entiers) et répond le résultat suivi d'un saut de ligne, ou 400 avec le message d'erreur ;
- `GET /stats` renvoie en JSON le nombre d'opérations **réussies** par opérateur ;
- toute autre méthode sur `/calc` donne 405, tout autre chemin 404.

Les règles exactes sont dans les commentaires de `parser.go` et `app.go`. Le code contient des bugs.

## Exercice 1 : des tests unitaires, au plus près de 100 %

Dans `app_test.go`, écris des tests de table pour `Parse` et `Calc`, et des tests du serveur avec `httptest.NewRecorder`. Si tu trouves des bugs, corrige-les.

Ils sont notés **sur un code de référence correct**, pas sur le tien :

- ils doivent y passer et couvrir **au moins 80 %** de ses instructions ;
- ils doivent éliminer **12 mutants** de ce code de référence.

N'utilise donc que l'API publique : `Parse`, `Calc`, `Input`, `NewServer`, `ServeHTTP`, `ErrSyntax`, `ErrDivByZero`, `ErrUnknownOp`. Une fonction d'aide déclarée dans `app_test.go` est permise.

## Exercice 2 : le détecteur de courses

Les tests sont lancés avec `go test -race`. Écris un test qui envoie des requêtes au même serveur depuis plusieurs goroutines, lis le rapport du détecteur, et corrige la course dans `app.go`.

## Exercice 3 : fuzzer le parseur

Dans `parser_fuzz_test.go`, complète `FuzzParse` : pour toute entrée, `Parse` ne doit pas paniquer, une erreur doit être une `ErrSyntax`, et une entrée acceptée doit se relire à l'identique une fois réécrite. Corrige `Parse`.

Le correcteur vérifie que ta cible voit le bug d'origine de `Parse`, puis lance une vraie session de fuzzing de 6 secondes sur ton code. Compte environ une minute par exécution complète.
