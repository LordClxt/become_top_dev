package lab

import (
	"cmp"
	"errors"
	"fmt"
	"slices"
)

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
	selected := map[string]string{}
	seen := map[Module]bool{root: true}
	queue := []Module{root}
	for len(queue) > 0 {
		m := queue[0]
		queue = queue[1:]
		reqs, ok := g[m]
		if !ok {
			return nil, fmt.Errorf("%s: %w", m, ErrMissing)
		}
		for _, r := range reqs {
			if slices.Contains(exclude, r) {
				continue
			}
			if r.Path != root.Path {
				if cur, ok := selected[r.Path]; !ok || Compare(r.Version, cur) > 0 {
					selected[r.Path] = r.Version
				}
			}
			if !seen[r] && r.Path != root.Path {
				seen[r] = true
				queue = append(queue, r)
			}
		}
	}
	list := []Module{root}
	for p, v := range selected {
		list = append(list, Module{p, v})
	}
	slices.SortFunc(list[1:], func(a, b Module) int { return cmp.Compare(a.Path, b.Path) })
	return list, nil
}
