package lab

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
)

// StatusCoder est une erreur qui choisit le statut HTTP de la réponse.
type StatusCoder interface {
	error
	StatusCode() int
}

// NotFoundError : la ressource demandée n'existe pas.
type NotFoundError struct {
	Resource string
	ID       string
}

func (e *NotFoundError) Error() string   { return e.Resource + " " + e.ID + " not found" }
func (e *NotFoundError) StatusCode() int { return 404 }

// Is reconnaît toute erreur « introuvable » sur la même ressource quand la cible n'a pas d'ID.
func (e *NotFoundError) Is(target error) bool {
	t, ok := target.(*NotFoundError)
	if !ok {
		return false
	}
	return t.Resource == e.Resource && (t.ID == "" || t.ID == e.ID)
}

// ValidationError : des champs du formulaire sont invalides.
type ValidationError struct {
	Fields map[string]string // champ → problème
}

func (e *ValidationError) Error() string {
	return "invalid fields: " + strings.Join(slices.Sorted(maps.Keys(e.Fields)), ", ")
}
func (e *ValidationError) StatusCode() int { return 422 }

type forbidden struct{}

func (forbidden) Error() string   { return "forbidden" }
func (forbidden) StatusCode() int { return 403 }

// ErrForbidden est une sentinelle qui porte son statut.
var ErrForbidden error = forbidden{}

// WithStatus donne un statut à une erreur qui n'en a pas (celle d'une bibliothèque, par exemple).
type WithStatus struct {
	Status int
	Err    error
}

func (e *WithStatus) Error() string   { return e.Err.Error() }
func (e *WithStatus) StatusCode() int { return e.Status }
func (e *WithStatus) Unwrap() error   { return e.Err }

// Respond choisit le statut et le corps de la réponse pour err.
func Respond(err error) (int, string) {
	if err == nil {
		return 200, "ok"
	}
	if sc, ok := errors.AsType[StatusCoder](err); ok {
		return sc.StatusCode(), sc.Error()
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return 504, "gateway timeout"
	}
	return 500, "internal server error"
}

// Post est un article.
type Post struct {
	ID    string
	Title string
}

// LoadPost charge un article ; toute erreur est enveloppée avec « load post <id>: ».
func LoadPost(ctx context.Context, db map[string]Post, id string) (_ Post, err error) {
	defer func() {
		if err != nil {
			err = fmt.Errorf("load post %s: %w", id, err)
		}
	}()
	if err := ctx.Err(); err != nil {
		return Post{}, err
	}
	p, ok := db[id]
	if !ok {
		return Post{}, &NotFoundError{Resource: "post", ID: id}
	}
	return p, nil
}
