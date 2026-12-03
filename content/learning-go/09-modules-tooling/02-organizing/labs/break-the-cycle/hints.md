## Hint 1
Lis l'erreur du haut vers le bas : `jobs` importe `queue` depuis `jobs.go`, et `queue` importe `jobs` depuis `queue.go`. Une des deux flèches doit disparaître. `queue` a vraiment besoin de `jobs.Job` ; `jobs` n'a besoin de `queue` que pour `Submit`.

## Hint 2
Une fois le cycle cassé, le compilateur signale `use of internal package lab/queue/internal/codec not allowed` : `jobs` n'est pas sous `lab/queue`. Écris `String` avec `fmt.Sprintf("%s (P%d)", j.ID, j.Priority)` et retire l'import du codec.

## Hint 3
Un commentaire de documentation se place juste au-dessus de la déclaration, sans ligne vide :
```go
// Package jobs définit les jobs de Relay et leur validation.
package jobs

// Validate renvoie [ErrInvalid] si le job est incomplet.
func (j Job) Validate() error {
```
Fais de même pour `ErrInvalid`, `Job`, `String`, et dans `queue` pour `Queue`, `New`, `Push`, `Pop`, `Len` et `Snapshot`.
