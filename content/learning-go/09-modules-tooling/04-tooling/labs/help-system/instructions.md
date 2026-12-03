## Le contexte

Relay est livré en un seul binaire. Son aide en ligne est donc **embarquée** dans le programme avec `//go:embed` : la bannière vient de `banner.txt`, les sujets du répertoire `help/`, et `help/_order.txt` donne l'ordre des sujets. Une commande `relay help --open` ouvre aussi la documentation dans le navigateur, avec une commande différente selon le système.

Ce code compile sans erreur sous Linux, et `go vet` ne dit rien. Pourtant :

- la bannière est vide ;
- `Topics()` répond `open help/_order.txt: file does not exist` ;
- `Show("jobs")` répond `open jobs.txt: file does not exist` ;
- le binaire macOS et le binaire Windows ne compilent pas : `OpenCommand redeclared in this block`.

## Ta mission

Trouve et corrige les **quatre** bugs, en modifiant seulement `help.go` et `opener_unix.go`. Ne renomme et ne déplace aucun fichier.

Les tests vérifient :

- `Banner()` renvoie `Relay — aide` ;
- `Topics()` renvoie `[intro jobs queues]` ;
- `Show("jobs")` renvoie le texte de `help/jobs.txt`, et `Show("billing")` une erreur qui correspond à `fs.ErrNotExist` ;
- pour `GOOS=linux`, `freebsd`, `darwin` et `windows`, **exactement un** fichier `opener_*.go` est compilé : `opener_unix.go` pour Linux et FreeBSD, `opener_darwin.go` pour macOS, `opener_windows.go` pour Windows. Le test interroge le package `go/build`, qui applique les mêmes règles que `go build`.

Lance `go test ./...` pour vérifier.
