// Package summary fabrique la ligne de résumé que le tableau de bord de Relay
// affiche pour chaque lot de jobs. Elle est appelée des milliers de fois par
// seconde, et le profil mémoire montre qu'elle alloue beaucoup trop.
package summary

import "fmt"

// Job est un job du tableau de bord.
type Job struct {
	ID   int
	Name string
	Done bool
}

// Summary renvoie par exemple "#1 send-email [x], #42 resize image [ ]".
func Summary(jobs []Job) string {
	s := ""
	for i, j := range jobs {
		if i > 0 {
			s += ", "
		}
		mark := " "
		if j.Done {
			mark = "x"
		}
		s += fmt.Sprintf("#%d %s [%s]", j.ID, j.Name, mark)
	}
	return s
}
