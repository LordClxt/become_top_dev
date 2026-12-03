package lab

import (
	"fmt"
	"iter"
	"strings"
)

// children renvoie les erreurs enveloppées directement par err.
func children(err error) []error {
	switch x := err.(type) {
	case interface{ Unwrap() error }:
		if c := x.Unwrap(); c != nil {
			return []error{c}
		}
	case interface{ Unwrap() []error }:
		var out []error
		for _, c := range x.Unwrap() {
			if c != nil {
				out = append(out, c)
			}
		}
		return out
	}
	return nil
}

// equal compare deux erreurs sans paniquer sur un type dynamique non comparable.
func equal(a, b error) (eq bool) {
	defer func() {
		if recover() != nil {
			eq = false
		}
	}()
	return a == b
}

// All parcourt l'arbre de err en profondeur : le nœud, puis ses enfants dans l'ordre.
func All(err error) iter.Seq[error] {
	return func(yield func(error) bool) {
		var walk func(e error) bool
		walk = func(e error) bool {
			if !yield(e) {
				return false
			}
			for _, c := range children(e) {
				if !walk(c) {
					return false
				}
			}
			return true
		}
		if err != nil {
			walk(err)
		}
	}
}

// Is se comporte comme errors.Is.
func Is(err, target error) bool {
	if err == nil || target == nil {
		return equal(err, target)
	}
	for e := range All(err) {
		if equal(e, target) {
			return true
		}
		if x, ok := e.(interface{ Is(error) bool }); ok && x.Is(target) {
			return true
		}
	}
	return false
}

// AsType se comporte comme errors.AsType.
func AsType[E error](err error) (E, bool) {
	for e := range All(err) {
		if v, ok := e.(E); ok {
			return v, true
		}
		if x, ok := e.(interface{ As(any) bool }); ok {
			target := new(E)
			if x.As(target) {
				return *target, true
			}
		}
	}
	var zero E
	return zero, false
}

type joined struct{ errs []error }

func (j *joined) Error() string {
	msgs := make([]string, len(j.errs))
	for i, e := range j.errs {
		msgs[i] = e.Error()
	}
	return strings.Join(msgs, "\n")
}

func (j *joined) Unwrap() []error { return j.errs }

// Join se comporte comme errors.Join.
func Join(errs ...error) error {
	var kept []error
	for _, e := range errs {
		if e != nil {
			kept = append(kept, e)
		}
	}
	if len(kept) == 0 {
		return nil
	}
	return &joined{errs: kept}
}

// Format affiche l'arbre de err, un nœud par ligne, indenté de deux espaces par niveau :
// "<type>: <message>", les retours à la ligne du message remplacés par " | ".
func Format(err error) string {
	var b strings.Builder
	var walk func(e error, depth int)
	walk = func(e error, depth int) {
		msg := strings.ReplaceAll(e.Error(), "\n", " | ")
		fmt.Fprintf(&b, "%s%T: %s\n", strings.Repeat("  ", depth), e, msg)
		for _, c := range children(e) {
			walk(c, depth+1)
		}
	}
	if err != nil {
		walk(err, 0)
	}
	return b.String()
}
