// Package textfmt met en forme les jobs pour les logs et la console.
package textfmt

import (
	"fmt"

	"lab/jobs"
)

// Job renvoie par exemple "j1 [P2]".
func Job(j jobs.Job) string { return fmt.Sprintf("%s [P%d]", j.ID, j.Priority) }
