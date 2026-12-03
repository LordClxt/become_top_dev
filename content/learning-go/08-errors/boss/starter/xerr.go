package lab

import "iter"

// Ce fichier ne doit pas importer le package errors.

// All parcourt l'arbre de err en profondeur : le nœud, puis ses enfants dans l'ordre.
func All(err error) iter.Seq[error] {
	return func(yield func(error) bool) {}
}

// Is se comporte comme errors.Is.
func Is(err, target error) bool { return false }

// AsType se comporte comme errors.AsType.
func AsType[E error](err error) (E, bool) {
	var zero E
	return zero, false
}

// Join se comporte comme errors.Join.
func Join(errs ...error) error { return nil }

// Format affiche l'arbre de err, un nœud par ligne, indenté de deux espaces par niveau :
// "<type>: <message>", les retours à la ligne du message remplacés par " | ".
func Format(err error) string { return "" }
