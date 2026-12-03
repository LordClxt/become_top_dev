package lab

import (
	"log"
	"runtime/debug"
)

// capturePanic journalise une panique en cours, avec sa pile, et renvoie sa valeur.
func capturePanic() any {
	p := recover()
	if p != nil {
		log.Printf("panic: %v\n%s", p, debug.Stack())
	}
	return p
}
