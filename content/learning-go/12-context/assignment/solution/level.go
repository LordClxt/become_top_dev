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

type levelKey struct{}

// ContextWithLevel renvoie un contexte enfant qui porte le niveau.
func ContextWithLevel(ctx context.Context, l Level) context.Context {
	return context.WithValue(ctx, levelKey{}, l)
}

// LevelFromContext lit le niveau.
func LevelFromContext(ctx context.Context) (Level, bool) {
	l, ok := ctx.Value(levelKey{}).(Level)
	return l, ok
}

// LevelMiddleware lit le paramètre log_level (debug ou info) et le range dans le contexte.
// Une valeur absente ou invalide ne range rien.
func LevelMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch l := Level(r.URL.Query().Get("log_level")); l {
		case Debug, Info:
			r = r.WithContext(ContextWithLevel(r.Context(), l))
		}
		next.ServeHTTP(w, r)
	})
}

// Out reçoit les messages de Log.
var Out io.Writer = os.Stdout

// Log écrit message si le niveau du contexte le permet.
func Log(ctx context.Context, level Level, message string) {
	inLevel, _ := LevelFromContext(ctx)
	if level == Debug && inLevel == Debug {
		fmt.Fprintln(Out, message)
	}
	if level == Info && (inLevel == Debug || inLevel == Info) {
		fmt.Fprintln(Out, message)
	}
}
