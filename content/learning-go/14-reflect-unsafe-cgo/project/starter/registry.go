package jobs

import (
	"context"
	"fmt"
	"reflect"
)

// FieldError signale un champ qui ne peut pas être stocké en JSON.
type FieldError struct {
	Job  string       // nom du job
	Path string       // chemin du champ, par exemple "Hooks[].OnDone"
	Kind reflect.Kind // kind fautif
}

func (e *FieldError) Error() string {
	return fmt.Sprintf("jobs: %s: field %s of kind %s cannot be stored as JSON", e.Job, e.Path, e.Kind)
}

func (e *FieldError) Unwrap() error { return ErrNotStored }

// PanicError signale un job dont Handle a paniqué.
type PanicError struct {
	Name  string
	Value any
}

func (e *PanicError) Error() string { return fmt.Sprintf("jobs: %s panicked: %v", e.Name, e.Value) }

// Registry associe des noms de jobs à leurs types.
type Registry struct {
	// TODO
}

// NewRegistry renvoie un registre vide.
func NewRegistry() *Registry {
	return &Registry{}
}

// Name renvoie le nom d'un job : le résultat de JobName s'il implémente Namer,
// sinon le chemin du paquet suivi du nom du type, sans l'étoile d'un pointeur
// (par exemple "relay/mail.SendEmail"). Name fonctionne aussi sur un pointeur nil.
func Name(job Job) string {
	// TODO (étape 1)
	return ""
}

// Register enregistre le type de chaque job. Les valeurs ne servent qu'à
// donner le type : une valeur zéro suffit. En cas d'erreur, aucun des jobs
// de cet appel n'est enregistré.
func (r *Registry) Register(jobs ...Job) error {
	// TODO (étapes 1 et 3)
	return nil
}

// Names renvoie les noms enregistrés, triés.
func (r *Registry) Names() []string {
	// TODO (étape 1)
	return nil
}

// Encode renvoie le Payload JSON d'un job dont le type est enregistré.
func (r *Registry) Encode(job Job) ([]byte, error) {
	// TODO (étape 2)
	return nil, nil
}

// Decode lit un Payload et renvoie une nouvelle valeur du type enregistré sous
// son nom : un *T si le type a été enregistré par pointeur, un T sinon.
func (r *Registry) Decode(raw []byte) (Job, error) {
	// TODO (étape 2)
	return nil, nil
}

// Run décode un Payload et exécute le job. Une panique de Handle est
// rattrapée et renvoyée sous forme de *PanicError.
func (r *Registry) Run(ctx context.Context, raw []byte) error {
	// TODO (étape 2)
	return nil
}
