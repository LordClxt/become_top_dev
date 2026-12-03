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
		fmt.Println(j.ID, j.Status, j.Duration)
	}
	return nil
}
