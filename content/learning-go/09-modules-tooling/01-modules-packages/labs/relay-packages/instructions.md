## Le contexte

Tout Relay tient dans `relay.go`, dans le package racine `lab`. Tout y est exporté, avec des noms qui bégaient (`NewJob`, `FormatJob`), et l'aide `ValidPriority` est visible de tous alors qu'elle ne sert qu'à la validation. Tu découpes ce fichier en packages.

Le module s'appelle `lab` (voir `go.mod`) : un répertoire `jobs` devient le package d'import `lab/jobs`.

## Ta mission

1. **`jobs/jobs.go`**, package `jobs`, chemin `lab/jobs` : le type `Job`, la sentinelle `ErrInvalid` (message `invalid job`) et le constructeur `New(id, priority)`. L'aide de validation de la priorité y déménage aussi, **non exportée**. L'API exportée doit être exactement `ErrInvalid`, `Job` et `New`.
2. **`text-format/format.go`**, package **`textfmt`** (un tiret est impossible dans un identifiant), chemin `lab/text-format` : une seule fonction exportée, `Job(j jobs.Job) string`, qui renvoie `j1 [P2]`.
3. **`relay.go`**, package racine `lab` : ne garde que `Summary(js []jobs.Job) string` (`2 jobs: j1 [P2], j2 [P5]`), qui utilise les deux packages. Importe `lab/text-format` avec un alias explicite.

Tant que les packages ne déclarent pas ce que les tests utilisent, les tests ne compilent pas : c'est normal, et les messages du compilateur te guident.

Lance `go test ./...` pour vérifier. Des tests lisent aussi ton code source pour vérifier l'API exportée de chaque package.
