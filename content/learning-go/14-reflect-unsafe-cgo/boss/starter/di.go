// Package di est un petit conteneur d'injection de dépendances par réflexion :
// des constructeurs déclarent leurs dépendances dans leurs paramètres, et le
// conteneur les appelle dans le bon ordre, une seule fois chacun.
package di

import (
	"errors"
	"reflect"
)

var (
	ErrNotFunc      = errors.New("di: not a function")
	ErrBadSignature = errors.New("di: bad constructor signature")
	ErrDuplicate    = errors.New("di: type already provided")
	ErrMissing      = errors.New("di: no provider")
	ErrCycle        = errors.New("di: dependency cycle")
)

// MissingError : aucun constructeur ne fournit Type. Path est la chaîne des
// types qui en avaient besoin, du plus proche au plus lointain.
type MissingError struct {
	Type reflect.Type
	Path []reflect.Type
}

func (e *MissingError) Error() string { return "di: no provider" }

func (e *MissingError) Unwrap() error { return ErrMissing }

// CycleError : les constructeurs forment une boucle. Cycle commence et finit
// par le même type, par exemple [A B A].
type CycleError struct {
	Cycle []reflect.Type
}

func (e *CycleError) Error() string { return "di: dependency cycle" }

func (e *CycleError) Unwrap() error { return ErrCycle }

// Container garde les constructeurs et les valeurs déjà construites.
// Ses méthodes peuvent être appelées depuis plusieurs goroutines.
type Container struct {
	// TODO
}

// New renvoie un conteneur vide.
func New() *Container {
	return &Container{}
}

// Provide enregistre un constructeur : une fonction non variadique dont les
// paramètres sont des dépendances, et qui renvoie T ou (T, error).
func (c *Container) Provide(constructor any) error {
	// TODO
	return nil
}

// Invoke construit les paramètres de fn, puis l'appelle. fn ne renvoie rien,
// ou une error, qui est alors renvoyée telle quelle.
func (c *Container) Invoke(fn any) error {
	// TODO
	return nil
}

// Resolve construit (ou reprend) la valeur de type T.
func Resolve[T any](c *Container) (T, error) {
	var zero T
	// TODO
	return zero, nil
}
