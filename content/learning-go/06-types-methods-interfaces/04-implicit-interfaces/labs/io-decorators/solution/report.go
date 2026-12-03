package lab

import (
	"fmt"
	"io"
	"time"
)

// Job est un job terminé.
type Job struct {
	ID       string
	Status   string
	Duration time.Duration
}

// WriteReport écrit une ligne par job dans w.
func WriteReport(w io.Writer, jobs []Job) error {
	for _, j := range jobs {
		if _, err := fmt.Fprintf(w, "%s %s %v\n", j.ID, j.Status, j.Duration); err != nil {
			return err
		}
	}
	return nil
}
