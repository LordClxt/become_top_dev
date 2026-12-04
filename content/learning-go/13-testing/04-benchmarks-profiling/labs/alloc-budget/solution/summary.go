// Package summary fabrique la ligne de résumé que le tableau de bord de Relay
// affiche pour chaque lot de jobs. Elle est appelée des milliers de fois par
// seconde, et le profil mémoire montre qu'elle alloue beaucoup trop.
package summary

import (
	"strconv"
	"strings"
)

// Job est un job du tableau de bord.
type Job struct {
	ID   int
	Name string
	Done bool
}

// Summary renvoie par exemple "#1 send-email [x], #42 resize image [ ]".
func Summary(jobs []Job) string {
	size := 0
	for _, j := range jobs {
		size += len(j.Name) + 28 // ", #" + 20 chiffres au plus + " [x]"
	}
	var b strings.Builder
	b.Grow(size) // une seule allocation, de la bonne taille
	var num [20]byte
	for i, j := range jobs {
		if i > 0 {
			b.WriteString(", ")
		}
		b.WriteByte('#')
		b.Write(strconv.AppendInt(num[:0], int64(j.ID), 10))
		b.WriteByte(' ')
		b.WriteString(j.Name)
		if j.Done {
			b.WriteString(" [x]")
		} else {
			b.WriteString(" [ ]")
		}
	}
	return b.String()
}
