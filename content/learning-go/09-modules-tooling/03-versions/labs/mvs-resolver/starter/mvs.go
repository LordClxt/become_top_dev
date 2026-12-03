package lab

import "errors"

// ErrMissing signale un module atteint dont on ne connaît pas les exigences (son go.mod).
var ErrMissing = errors.New("missing go.mod")

// Module est un module à une version précise.
type Module struct {
	Path    string
	Version string
}

func (m Module) String() string { return m.Path + "@" + m.Version }

// Graph donne, pour chaque module à une version, les exigences de son go.mod.
type Graph map[Module][]Module

// BuildList applique la sélection de version minimale : elle parcourt toutes les exigences
// atteignables depuis root et garde, pour chaque chemin, la plus haute version demandée.
// Les exigences qui visent une version de exclude sont ignorées.
// Le résultat commence par root, puis les autres modules triés par chemin.
func BuildList(root Module, g Graph, exclude ...Module) ([]Module, error) {
	return nil, nil // TODO
}
