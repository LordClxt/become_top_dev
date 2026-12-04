package lab

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
)

// Level est un niveau de journal.
type Level string

// Les niveaux reconnus.
const (
	Debug Level = "debug"
	Info  Level = "info"
)

// ContextWithLevel renvoie un contexte enfant qui porte le niveau.
func ContextWithLevel(ctx context.Context, l Level) context.Context {
	return ctx
}

// LevelFromContext lit le niveau.
func LevelFromContext(ctx context.Context) (Level, bool) {
	return "", false
}

// LevelMiddleware lit le paramètre log_level (debug ou info) et le range dans le contexte.
// Une valeur absente ou invalide ne range rien.
func LevelMiddleware(next http.Handler) http.Handler {
	return next
}

// Out reçoit les messages de Log.
var Out io.Writer = os.Stdout

// Log écrit message si le niveau du contexte le permet.
func Log(ctx context.Context, level Level, message string) {
	var inLevel Level
	// TODO lire le niveau dans le contexte et l'affecter à inLevel
	if level == Debug && inLevel == Debug {
		fmt.Fprintln(Out, message)
	}
	if level == Info && (inLevel == Debug || inLevel == Info) {
		fmt.Fprintln(Out, message)
	}
}
