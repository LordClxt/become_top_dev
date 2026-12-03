package lab

import (
	"context"
	"errors"
	"fmt"
	"runtime/debug"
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

func (e *JobError) Error() string {
	return fmt.Sprintf("job %s (attempt %d): %v", e.JobID, e.Attempt, e.Err)
}

func (e *JobError) Unwrap() error { return e.Err }

type permanent struct{ err error }

func (p *permanent) Error() string        { return p.err.Error() }
func (p *permanent) Unwrap() error        { return p.err }
func (p *permanent) Is(target error) bool { return target == ErrPermanent }

// Permanent marque err comme définitive : errors.Is(…, ErrPermanent) devient vrai,
// et l'erreur d'origine reste trouvable. Permanent(nil) renvoie nil.
func Permanent(err error) error {
	if err == nil {
		return nil
	}
	return &permanent{err: err}
}

// IsRetryable dit si un nouvel essai a une chance de réussir.
func IsRetryable(err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, ErrPermanent) || errors.Is(err, context.Canceled) {
		return false
	}
	var pe *PanicError
	return !errors.As(err, &pe)
}

// ---- Jalon 2 : une panique devient une erreur ----

// PanicError garde la valeur d'une panique et la pile au moment où elle a eu lieu.
type PanicError struct {
	Value any
	Stack []byte
}

func (e *PanicError) Error() string { return fmt.Sprintf("panic: %v", e.Value) }

// Unwrap expose la valeur de la panique si c'est une erreur.
func (e *PanicError) Unwrap() error {
	err, _ := e.Value.(error)
	return err
}

// SafeRun exécute fn et transforme une éventuelle panique en *PanicError.
func SafeRun(ctx context.Context, fn func(context.Context) error) (err error) {
	defer func() {
		if p := recover(); p != nil {
			err = &PanicError{Value: p, Stack: debug.Stack()}
		}
	}()
	return fn(ctx)
}

// ---- Jalon 3 : réessayer ce qui peut l'être ----

// Retry exécute fn au plus attempts fois (au moins 1), avec SafeRun, et s'arrête au premier
// succès ou à la première erreur non réessayable. Il renvoie nil en cas de succès, sinon
// l'ensemble des erreurs des tentatives, chacune enveloppée dans un *JobError.
func Retry(ctx context.Context, jobID string, attempts int, fn func(context.Context) error) error {
	var errs []error
	for attempt := 1; attempt <= max(attempts, 1); attempt++ {
		err := SafeRun(ctx, fn)
		if err == nil {
			return nil
		}
		errs = append(errs, &JobError{JobID: jobID, Attempt: attempt, Err: err})
		if !IsRetryable(err) {
			break
		}
	}
	return errors.Join(errs...)
}

// RunAll exécute chaque job avec Retry, dans l'ordre, et regroupe les échecs ; nil si tous réussissent.
func RunAll(ctx context.Context, jobs map[string]func(context.Context) error, order []string, attempts int) error {
	var errs []error
	for _, id := range order {
		if err := Retry(ctx, id, attempts, jobs[id]); err != nil {
			errs = append(errs, err)
		}
	}
	return errors.Join(errs...)
}
