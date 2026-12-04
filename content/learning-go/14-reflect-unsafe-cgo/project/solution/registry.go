package jobs

import (
	"context"
	"encoding/json"
	"fmt"
	"reflect"
	"slices"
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

type entry struct {
	t   reflect.Type // le type structure
	ptr bool         // enregistré sous la forme *T
}

// Registry associe des noms de jobs à leurs types.
type Registry struct {
	byName map[string]entry
}

// NewRegistry renvoie un registre vide.
func NewRegistry() *Registry {
	return &Registry{byName: map[string]entry{}}
}

// structType renvoie le type structure d'un job, et s'il est utilisé par pointeur.
func structType(job Job) (reflect.Type, bool, error) {
	if job == nil {
		return nil, false, ErrNilJob
	}
	t := reflect.TypeOf(job)
	ptr := t.Kind() == reflect.Pointer
	if ptr {
		t = t.Elem()
	}
	if t.Kind() != reflect.Struct {
		return nil, false, fmt.Errorf("%w: %T", ErrNotStruct, job)
	}
	return t, ptr, nil
}

// Name renvoie le nom d'un job : le résultat de JobName s'il implémente Namer,
// sinon le chemin du paquet suivi du nom du type, sans l'étoile d'un pointeur
// (par exemple "relay/mail.SendEmail"). Name fonctionne aussi sur un pointeur nil.
func Name(job Job) string {
	t, ptr, err := structType(job)
	if err != nil {
		return ""
	}
	v := reflect.ValueOf(job)
	if ptr && v.IsNil() {
		v = reflect.New(t)
	}
	if n, ok := v.Interface().(Namer); ok {
		return n.JobName()
	}
	return t.PkgPath() + "." + t.Name()
}

// Register enregistre le type de chaque job. Les valeurs ne servent qu'à
// donner le type : une valeur zéro suffit. En cas d'erreur, aucun des jobs
// de cet appel n'est enregistré.
func (r *Registry) Register(jobs ...Job) error {
	add := map[string]entry{}
	for _, job := range jobs {
		t, ptr, err := structType(job)
		if err != nil {
			return err
		}
		name := Name(job)
		if path, kind, ok := storable(t, "", map[reflect.Type]bool{}); !ok {
			return &FieldError{Job: name, Path: path, Kind: kind}
		}
		_, dupOld := r.byName[name]
		_, dupNew := add[name]
		if dupOld || dupNew {
			return fmt.Errorf("%w: %s", ErrDuplicate, name)
		}
		add[name] = entry{t: t, ptr: ptr}
	}
	for name, e := range add {
		r.byName[name] = e
	}
	return nil
}

// Names renvoie les noms enregistrés, triés.
func (r *Registry) Names() []string {
	names := make([]string, 0, len(r.byName))
	for n := range r.byName {
		names = append(names, n)
	}
	slices.Sort(names)
	return names
}

// Encode renvoie le Payload JSON d'un job dont le type est enregistré.
func (r *Registry) Encode(job Job) ([]byte, error) {
	t, _, err := structType(job)
	if err != nil {
		return nil, err
	}
	name := Name(job)
	if e, ok := r.byName[name]; !ok || e.t != t {
		return nil, fmt.Errorf("%w: %s", ErrUnknownJob, name)
	}
	data, err := json.Marshal(job)
	if err != nil {
		return nil, err
	}
	return json.Marshal(Payload{Name: name, Data: data})
}

// Decode lit un Payload et renvoie une nouvelle valeur du type enregistré sous
// son nom : un *T si le type a été enregistré par pointeur, un T sinon.
func (r *Registry) Decode(raw []byte) (Job, error) {
	var p Payload
	if err := json.Unmarshal(raw, &p); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrBadPayload, err)
	}
	e, ok := r.byName[p.Name]
	if !ok {
		return nil, fmt.Errorf("%w: %q", ErrUnknownJob, p.Name)
	}
	if len(p.Data) == 0 {
		return nil, fmt.Errorf("%w: missing data", ErrBadPayload)
	}
	v := reflect.New(e.t)
	if err := json.Unmarshal(p.Data, v.Interface()); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrBadPayload, err)
	}
	if e.ptr {
		return v.Interface().(Job), nil
	}
	return v.Elem().Interface().(Job), nil
}

// Run décode un Payload et exécute le job. Une panique de Handle est
// rattrapée et renvoyée sous forme de *PanicError.
func (r *Registry) Run(ctx context.Context, raw []byte) (err error) {
	job, err := r.Decode(raw)
	if err != nil {
		return err
	}
	defer func() {
		if v := recover(); v != nil {
			err = &PanicError{Name: Name(job), Value: v}
		}
	}()
	return job.Handle(ctx)
}

// storable vérifie qu'un type peut être stocké en JSON. Il renvoie le chemin
// et le kind du premier champ fautif.
func storable(t reflect.Type, path string, seen map[reflect.Type]bool) (string, reflect.Kind, bool) {
	switch t.Kind() {
	case reflect.Chan, reflect.Func, reflect.UnsafePointer, reflect.Complex64, reflect.Complex128:
		return path, t.Kind(), false
	case reflect.Pointer:
		return storable(t.Elem(), path, seen)
	case reflect.Slice, reflect.Array:
		return storable(t.Elem(), path+"[]", seen)
	case reflect.Map:
		switch t.Key().Kind() {
		case reflect.String, reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
			reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		default:
			return path, reflect.Map, false
		}
		return storable(t.Elem(), path+"[]", seen)
	case reflect.Struct:
		if seen[t] {
			return "", 0, true
		}
		seen[t] = true
		for i := range t.NumField() {
			f := t.Field(i)
			if !f.IsExported() || f.Tag.Get("json") == "-" {
				continue
			}
			p := f.Name
			if path != "" {
				p = path + "." + f.Name
			}
			if bad, kind, ok := storable(f.Type, p, seen); !ok {
				return bad, kind, false
			}
		}
	}
	return "", 0, true
}
