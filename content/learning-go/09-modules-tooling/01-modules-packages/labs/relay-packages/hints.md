## Hint 1
Chaque répertoire est un package : tous ses fichiers commencent par la même clause (`package jobs`, `package textfmt`). Pour utiliser `jobs` depuis `text-format`, importe `"lab/jobs"` : le chemin du module suivi du répertoire.

## Hint 2
Renomme en supprimant le bégaiement : `NewJob` → `jobs.New`, `ErrInvalidJob` → `jobs.ErrInvalid`, `FormatJob` → `textfmt.Job`. Pour rendre l'aide privée, renomme `ValidPriority` en `validPriority`.

## Hint 3
Dans `relay.go` :
```go
import (
	"fmt"
	"strings"

	"lab/jobs"
	textfmt "lab/text-format"
)
```
puis supprime tout ce qui a déménagé : le package racine n'exporte plus que `Summary`.
