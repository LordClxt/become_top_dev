// Package di est un petit conteneur d'injection de dépendances par réflexion :
// des constructeurs déclarent leurs dépendances dans leurs paramètres, et le
// conteneur les appelle dans le bon ordre, une seule fois chacun.
package di

import (
	"errors"
	"fmt"
	"reflect"
	"strings"
	"sync"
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

func (e *MissingError) Error() string {
	if len(e.Path) == 0 {
		return fmt.Sprintf("di: no provider for %v", e.Type)
	}
	return fmt.Sprintf("di: no provider for %v (needed by %s)", e.Type, join(e.Path))
}

func (e *MissingError) Unwrap() error { return ErrMissing }

// CycleError : les constructeurs forment une boucle. Cycle commence et finit
// par le même type, par exemple [A B A].
type CycleError struct {
	Cycle []reflect.Type
}

func (e *CycleError) Error() string { return "di: dependency cycle: " + join(e.Cycle) }

func (e *CycleError) Unwrap() error { return ErrCycle }

func join(ts []reflect.Type) string {
	parts := make([]string, len(ts))
	for i, t := range ts {
		parts[i] = t.String()
	}
	return strings.Join(parts, " -> ")
}

var errorType = reflect.TypeFor[error]()

type provider struct {
	fn     reflect.Value
	hasErr bool
}

// Container garde les constructeurs et les valeurs déjà construites.
// Ses méthodes peuvent être appelées depuis plusieurs goroutines.
type Container struct {
	mu        sync.Mutex
	providers map[reflect.Type]provider
	values    map[reflect.Type]reflect.Value
}

// New renvoie un conteneur vide.
func New() *Container {
	return &Container{providers: map[reflect.Type]provider{}, values: map[reflect.Type]reflect.Value{}}
}

// Provide enregistre un constructeur : une fonction non variadique dont les
// paramètres sont des dépendances, et qui renvoie T ou (T, error).
func (c *Container) Provide(constructor any) error {
	fv := reflect.ValueOf(constructor)
	if fv.Kind() != reflect.Func || fv.IsNil() {
		return fmt.Errorf("%w: %T", ErrNotFunc, constructor)
	}
	ft := fv.Type()
	if ft.IsVariadic() {
		return fmt.Errorf("%w: %v is variadic", ErrBadSignature, ft)
	}
	switch {
	case ft.NumOut() == 1 && ft.Out(0) != errorType:
	case ft.NumOut() == 2 && ft.Out(0) != errorType && ft.Out(1) == errorType:
	default:
		return fmt.Errorf("%w: %v must return T or (T, error)", ErrBadSignature, ft)
	}
	t := ft.Out(0)
	c.mu.Lock()
	defer c.mu.Unlock()
	if _, ok := c.providers[t]; ok {
		return fmt.Errorf("%w: %v", ErrDuplicate, t)
	}
	c.providers[t] = provider{fn: fv, hasErr: ft.NumOut() == 2}
	return nil
}

// Invoke construit les paramètres de fn, puis l'appelle. fn ne renvoie rien,
// ou une error, qui est alors renvoyée telle quelle.
func (c *Container) Invoke(fn any) error {
	fv := reflect.ValueOf(fn)
	if fv.Kind() != reflect.Func || fv.IsNil() {
		return fmt.Errorf("%w: %T", ErrNotFunc, fn)
	}
	ft := fv.Type()
	if ft.IsVariadic() || ft.NumOut() > 1 || ft.NumOut() == 1 && ft.Out(0) != errorType {
		return fmt.Errorf("%w: %v must return nothing or error", ErrBadSignature, ft)
	}
	c.mu.Lock()
	args, err := c.args(ft, nil)
	c.mu.Unlock()
	if err != nil {
		return err
	}
	out := fv.Call(args)
	if len(out) == 1 && !out[0].IsNil() {
		return out[0].Interface().(error)
	}
	return nil
}

// Resolve construit (ou reprend) la valeur de type T.
func Resolve[T any](c *Container) (T, error) {
	var zero T
	c.mu.Lock()
	defer c.mu.Unlock()
	v, err := c.resolve(reflect.TypeFor[T](), nil)
	if err != nil {
		return zero, err
	}
	return v.Interface().(T), nil
}

func (c *Container) args(ft reflect.Type, stack []reflect.Type) ([]reflect.Value, error) {
	args := make([]reflect.Value, ft.NumIn())
	for i := range ft.NumIn() {
		v, err := c.resolve(ft.In(i), stack)
		if err != nil {
			return nil, err
		}
		args[i] = v
	}
	return args, nil
}

// resolve doit être appelée avec c.mu verrouillé. stack contient les types
// en cours de construction, du plus ancien au plus récent.
func (c *Container) resolve(t reflect.Type, stack []reflect.Type) (reflect.Value, error) {
	if v, ok := c.values[t]; ok {
		return v, nil
	}
	for i, s := range stack {
		if s == t {
			cycle := append([]reflect.Type{}, stack[i:]...)
			return reflect.Value{}, &CycleError{Cycle: append(cycle, t)}
		}
	}
	p, ok := c.providers[t]
	if !ok {
		path := make([]reflect.Type, 0, len(stack))
		for i := len(stack) - 1; i >= 0; i-- {
			path = append(path, stack[i])
		}
		return reflect.Value{}, &MissingError{Type: t, Path: path}
	}
	args, err := c.args(p.fn.Type(), append(stack, t))
	if err != nil {
		return reflect.Value{}, err
	}
	out := p.fn.Call(args)
	if p.hasErr && !out[1].IsNil() {
		return reflect.Value{}, fmt.Errorf("di: constructing %v: %w", t, out[1].Interface().(error))
	}
	c.values[t] = out[0]
	return out[0], nil
}
