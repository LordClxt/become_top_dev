// Package lab assemble Relay à partir de ses packages.
package lab

import (
	"fmt"
	"strings"

	"lab/jobs"
	textfmt "lab/text-format"
)

// Summary renvoie "2 jobs: j1 [P2], j2 [P5]".
func Summary(js []jobs.Job) string {
	parts := make([]string, len(js))
	for i, j := range js {
		parts[i] = textfmt.Job(j)
	}
	return fmt.Sprintf("%d jobs: %s", len(js), strings.Join(parts, ", "))
}
