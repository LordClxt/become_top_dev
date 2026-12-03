package lab

import (
	"context"
	"fmt"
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

// TODO : une méthode Is qui reconnaît toute erreur « introuvable » sur la même ressource
// quand la cible n'a pas d'ID.

// ValidationError : des champs du formulaire sont invalides.
type ValidationError struct {
	Fields map[string]string // champ → problème
}

// Error renvoie "invalid fields: email, name" (champs triés).
func (e *ValidationError) Error() string { return "TODO" }

// TODO : StatusCode 422.

// TODO : ErrForbidden, une sentinelle de statut 403 et de message "forbidden".
var ErrForbidden error

// WithStatus donne un statut à une erreur qui n'en a pas (celle d'une bibliothèque, par exemple).
type WithStatus struct {
	Status int
	Err    error
}

// TODO : Error, StatusCode et Unwrap.
func (e *WithStatus) Error() string { return e.Err.Error() }

// Respond choisit le statut et le corps de la réponse pour err.
func Respond(err error) (int, string) {
	switch e := err.(type) {
	case nil:
		return 200, "ok"
	case *NotFoundError:
		return 404, e.Error()
	}
	if err == context.DeadlineExceeded {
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
		err = fmt.Errorf("load post %s: %w", id, err)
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
