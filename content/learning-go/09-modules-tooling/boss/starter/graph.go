package lab

import "errors"

// Les erreurs que Check et Parse peuvent envelopper.
var (
	ErrSyntax    = errors.New("syntax error")
	ErrDuplicate = errors.New("duplicate package")
	ErrMissing   = errors.New("no such package")
	ErrInternal  = errors.New("use of internal package not allowed")
	ErrCycle     = errors.New("import cycle not allowed")
)

// Package est un package du module et la liste de ses imports.
type Package struct {
	Path    string
	Imports []string
}

// Parse lit une description de la forme « chemin: import import… », une ligne par package.
func Parse(text string) ([]Package, error) {
	return nil, nil // TODO
}

// Check vérifie le graphe d'imports des packages du module et renvoie l'ordre de compilation.
func Check(module string, pkgs []Package) ([]string, error) {
	return nil, nil // TODO
}
