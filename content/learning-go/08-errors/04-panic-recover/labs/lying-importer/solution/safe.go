package lab

import (
	"log"
	"runtime/debug"
)

// logPanic journalise une panique rattrapée, avec sa pile.
// recover reste dans la fonction différée : appelé ici, il renverrait nil.
func logPanic(p any) {
	log.Printf("panic: %v\n%s", p, debug.Stack())
}
