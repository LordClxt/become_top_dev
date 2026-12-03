package lab

import (
	"context"
	"errors"
)

// ---- Jalon 1 : des erreurs de job qui disent tout ----

// ErrPermanent est la sentinelle des erreurs qu'il ne sert à rien de réessayer.
var ErrPermanent = errors.New("permanent failure")

// JobError situe une erreur : quel job, quelle tentative.
type JobError struct {
	JobID   string
	Attempt int
	Err     error
}

// Error renvoie "job j1 (attempt 2): <message de Err>". TODO, ainsi que Unwrap.
func (e *JobError) Error() string { return "TODO" }

// Permanent marque err comme définitive : errors.Is(…, ErrPermanent) devient vrai,
// et l'erreur d'origine reste trouvable. Permanent(nil) renvoie nil.
func Permanent(err error) error {
	return err
}

// IsRetryable dit si un nouvel essai a une chance de réussir.
func IsRetryable(err error) bool {
	return err != nil
}

// ---- Jalon 2 : une panique devient une erreur ----

// PanicError garde la valeur d'une panique et la pile au moment où elle a eu lieu.
type PanicError struct {
	Value any
	Stack []byte
}

// Error renvoie "panic: <valeur>". TODO, ainsi que Unwrap.
func (e *PanicError) Error() string { return "TODO" }

// SafeRun exécute fn et transforme une éventuelle panique en *PanicError.
func SafeRun(ctx context.Context, fn func(context.Context) error) (err error) {
	return fn(ctx)
}

// ---- Jalon 3 : réessayer ce qui peut l'être ----

// Retry exécute fn au plus attempts fois (au moins 1), avec SafeRun, et s'arrête au premier
// succès ou à la première erreur non réessayable. Il renvoie nil en cas de succès, sinon
// l'ensemble des erreurs des tentatives, chacune enveloppée dans un *JobError.
func Retry(ctx context.Context, jobID string, attempts int, fn func(context.Context) error) error {
	return fn(ctx)
}

// RunAll exécute chaque job avec Retry, dans l'ordre, et regroupe les échecs ; nil si tous réussissent.
func RunAll(ctx context.Context, jobs map[string]func(context.Context) error, order []string, attempts int) error {
	return nil
}
