package lab

import (
	"errors"
	"fmt"
)

// Result est la réponse HTTP de l'endpoint d'import.
type Result struct {
	Status  int
	Message string
}

// Handle importe body dans store et choisit la réponse.
func Handle(store Store, body string) (res Result) {
	defer func() {
		// recover doit être appelé directement par la fonction différée.
		if p := recover(); p != nil {
			logPanic(p)
			res = Result{Status: 500, Message: "internal error"}
		}
	}()
	n, err := Import(store, body)
	if err == nil {
		return Result{Status: 200, Message: fmt.Sprintf("imported %d jobs", n)}
	}
	var re RowError
	if errors.As(err, &re) {
		return Result{Status: 422, Message: re.Error()}
	}
	if errors.Is(err, ErrDuplicate) {
		return Result{Status: 409, Message: fmt.Sprintf("duplicate job after %d imported", n)}
	}
	return Result{Status: 500, Message: "internal error"}
}
