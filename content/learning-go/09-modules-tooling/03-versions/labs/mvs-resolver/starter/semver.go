package lab

import "errors"

// ErrPathMajor signale un chemin de module qui ne respecte pas la règle des versions majeures.
var ErrPathMajor = errors.New("module path does not match major version")

// IsValid indique si v est une version sémantique de la forme vMAJEUR.MINEUR.CORRECTIF[-pré].
func IsValid(v string) bool {
	return false // TODO
}

// Compare renvoie -1, 0 ou +1 selon que v est plus ancienne, égale ou plus récente que w.
// Une version invalide est plus ancienne que toute version valide.
func Compare(v, w string) int {
	return 0 // TODO
}

// CheckPath vérifie la règle d'import sémantique : à partir de v2, le chemin finit par /vN,
// où N est la version majeure ; en v0 et v1, il n'a pas de suffixe de version.
func CheckPath(path, version string) error {
	return nil // TODO
}
