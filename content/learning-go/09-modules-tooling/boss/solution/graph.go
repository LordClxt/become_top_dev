package lab

import (
	"cmp"
	"errors"
	"fmt"
	"slices"
	"strings"
)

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
// Les lignes vides et celles qui commencent par # sont ignorées.
func Parse(text string) ([]Package, error) {
	var pkgs []Package
	for i, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		path, imps, ok := strings.Cut(line, ":")
		path = strings.TrimSpace(path)
		if !ok || path == "" || strings.ContainsAny(path, " \t") {
			return nil, fmt.Errorf("line %d: %q: %w", i+1, line, ErrSyntax)
		}
		pkgs = append(pkgs, Package{Path: path, Imports: strings.Fields(imps)})
	}
	return pkgs, nil
}

// inModule indique si path est le module ou un de ses packages.
func inModule(module, path string) bool {
	return path == module || strings.HasPrefix(path, module+"/")
}

// allowed applique la règle d'internal : un chemin qui contient l'élément internal n'est
// importable que depuis l'arbre du parent du dernier internal.
func allowed(importer, target string) bool {
	parts := strings.Split(target, "/")
	last := -1
	for j, p := range parts {
		if p == "internal" {
			last = j
		}
	}
	if last < 0 {
		return true
	}
	root := strings.Join(parts[:last], "/")
	return importer == root || strings.HasPrefix(importer, root+"/")
}

// Check vérifie le graphe d'imports des packages du module et renvoie l'ordre de compilation :
// chaque package après tous ses imports, et à égalité, par ordre de chemin.
//
// Les imports hors du module sont ignorés. Les violations (package en double, import d'un package
// du module qui n'existe pas, import interdit d'un internal) sont toutes renvoyées ensemble,
// triées ; sinon, un cycle est signalé par une erreur qui enveloppe ErrCycle.
func Check(module string, pkgs []Package) ([]string, error) {
	byPath := map[string]Package{}
	var errs []error
	for _, p := range pkgs {
		if _, dup := byPath[p.Path]; dup {
			errs = append(errs, fmt.Errorf("%s: %w", p.Path, ErrDuplicate))
			continue
		}
		byPath[p.Path] = p
	}
	paths := make([]string, 0, len(byPath))
	for p := range byPath {
		paths = append(paths, p)
	}
	slices.Sort(paths)

	deps := map[string][]string{}
	for _, path := range paths {
		imps := slices.Clone(byPath[path].Imports)
		slices.Sort(imps)
		imps = slices.Compact(imps)
		for _, imp := range imps {
			if !inModule(module, imp) {
				continue
			}
			if _, ok := byPath[imp]; !ok {
				errs = append(errs, fmt.Errorf("%s imports %s: %w", path, imp, ErrMissing))
				continue
			}
			if !allowed(path, imp) {
				errs = append(errs, fmt.Errorf("%s imports %s: %w", path, imp, ErrInternal))
			}
			deps[path] = append(deps[path], imp)
		}
	}
	if len(errs) > 0 {
		slices.SortFunc(errs, func(a, b error) int { return cmp.Compare(a.Error(), b.Error()) })
		return nil, errors.Join(errs...)
	}

	if cycle := findCycle(paths, deps); cycle != nil {
		return nil, fmt.Errorf("%s: %w", strings.Join(cycle, " -> "), ErrCycle)
	}
	return order(paths, deps), nil
}

// findCycle fait un parcours en profondeur, packages et imports dans l'ordre des chemins,
// et renvoie le premier cycle rencontré : du package déjà sur la pile jusqu'à lui-même.
func findCycle(paths []string, deps map[string][]string) []string {
	const (
		unseen = iota
		onStack
		done
	)
	state := map[string]int{}
	var stack []string
	var visit func(p string) []string
	visit = func(p string) []string {
		state[p] = onStack
		stack = append(stack, p)
		for _, d := range deps[p] {
			switch state[d] {
			case onStack:
				i := slices.Index(stack, d)
				return append(slices.Clone(stack[i:]), d)
			case unseen:
				if c := visit(d); c != nil {
					return c
				}
			}
		}
		stack = stack[:len(stack)-1]
		state[p] = done
		return nil
	}
	for _, p := range paths {
		if state[p] == unseen {
			if c := visit(p); c != nil {
				return c
			}
		}
	}
	return nil
}

// order est un tri topologique de Kahn qui prend toujours le plus petit chemin disponible.
func order(paths []string, deps map[string][]string) []string {
	remaining := map[string]int{}
	users := map[string][]string{}
	for _, p := range paths {
		remaining[p] = len(deps[p])
		for _, d := range deps[p] {
			users[d] = append(users[d], p)
		}
	}
	var ready, out []string
	for _, p := range paths {
		if remaining[p] == 0 {
			ready = append(ready, p)
		}
	}
	for len(ready) > 0 {
		slices.Sort(ready)
		p := ready[0]
		ready = ready[1:]
		out = append(out, p)
		for _, u := range users[p] {
			remaining[u]--
			if remaining[u] == 0 {
				ready = append(ready, u)
			}
		}
	}
	return out
}
