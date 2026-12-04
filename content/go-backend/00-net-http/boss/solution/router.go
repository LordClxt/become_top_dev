// Package router est le routeur d'Atelier, écrit sans http.ServeMux.
package router

import (
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"
)

// Erreurs d'enregistrement.
var (
	ErrBadPattern = errors.New("router: bad pattern")
	ErrConflict   = errors.New("router: conflicting patterns")
)

type segKind int

const (
	lit segKind = iota
	param
	rest
)

type seg struct {
	kind segKind
	text string // littéral, ou nom du joker
}

type shape struct {
	path     string // tel qu'enregistré
	segs     []seg
	handlers map[string]http.Handler
}

// Router associe des motifs « MÉTHODE /chemin » à des handlers.
type Router struct {
	shapes []*shape
}

// New renvoie un routeur vide.
func New() *Router { return &Router{} }

func parse(path string) ([]seg, error) {
	if !strings.HasPrefix(path, "/") {
		return nil, fmt.Errorf("%w: %q must start with /", ErrBadPattern, path)
	}
	parts := strings.Split(path[1:], "/")
	segs := make([]seg, 0, len(parts))
	names := map[string]bool{}
	for i, p := range parts {
		if !strings.ContainsAny(p, "{}") {
			segs = append(segs, seg{lit, p})
			continue
		}
		if !strings.HasPrefix(p, "{") || !strings.HasSuffix(p, "}") || strings.Count(p, "{") != 1 || strings.Count(p, "}") != 1 {
			return nil, fmt.Errorf("%w: %q: a wildcard must be a whole segment", ErrBadPattern, path)
		}
		name := p[1 : len(p)-1]
		k := param
		if n, ok := strings.CutSuffix(name, "..."); ok {
			if i != len(parts)-1 {
				return nil, fmt.Errorf("%w: %q: {%s} must be last", ErrBadPattern, path, name)
			}
			name, k = n, rest
		}
		if name == "" || names[name] {
			return nil, fmt.Errorf("%w: %q: empty or repeated wildcard name", ErrBadPattern, path)
		}
		names[name] = true
		segs = append(segs, seg{k, name})
	}
	return segs, nil
}

// relation compare deux formes : 0 disjointes, 1 a plus précise, -1 b plus
// précise, 2 mêmes requêtes, 3 conflit.
func relation(a, b []seg) int {
	aMore, bMore := false, false
	for i := 0; ; i++ {
		aEnd, bEnd := i == len(a), i == len(b)
		switch {
		case aEnd && bEnd:
			return verdict(aMore, bMore, 2)
		case aEnd || bEnd:
			return 0 // longueurs différentes sans joker final : aucune requête commune
		}
		x, y := a[i], b[i]
		switch {
		case x.kind == rest && y.kind == rest:
			return verdict(aMore, bMore, 2)
		case x.kind == rest:
			return verdict(aMore, true, 0)
		case y.kind == rest:
			return verdict(true, bMore, 0)
		case x.kind == lit && y.kind == lit:
			if x.text != y.text {
				return 0
			}
		case x.kind == lit:
			aMore = true
		case y.kind == lit:
			bMore = true
		}
	}
}

func verdict(aMore, bMore bool, same int) int {
	switch {
	case aMore && bMore:
		return 3
	case aMore:
		return 1
	case bMore:
		return -1
	}
	return same
}

// Handle enregistre h pour method et path. Rien n'est enregistré en cas d'erreur.
func (rt *Router) Handle(method, path string, h http.Handler) error {
	if method == "" || strings.ContainsAny(method, " /") || h == nil {
		return fmt.Errorf("%w: method %q", ErrBadPattern, method)
	}
	segs, err := parse(path)
	if err != nil {
		return err
	}
	var same *shape
	for _, s := range rt.shapes {
		switch relation(segs, s.segs) {
		case 3:
			return fmt.Errorf("%w: %s and %s both match some paths, and neither is more specific", ErrConflict, path, s.path)
		case 2:
			if !slices.Equal(segs, s.segs) {
				return fmt.Errorf("%w: %s and %s match the same paths", ErrConflict, path, s.path)
			}
			if _, dup := s.handlers[method]; dup {
				return fmt.Errorf("%w: %s %s is already registered", ErrConflict, method, path)
			}
			same = s
		}
	}
	if same == nil {
		same = &shape{path: path, segs: segs, handlers: map[string]http.Handler{}}
		rt.shapes = append(rt.shapes, same)
	}
	same.handlers[method] = h
	return nil
}

func (s *shape) match(parts []string) (map[string]string, bool) {
	vals := map[string]string{}
	for i, sg := range s.segs {
		if sg.kind == rest {
			if i > len(parts)-1 {
				return nil, false
			}
			vals[sg.text] = strings.Join(parts[i:], "/")
			return vals, true
		}
		if i >= len(parts) {
			return nil, false
		}
		switch sg.kind {
		case lit:
			if parts[i] != sg.text {
				return nil, false
			}
		case param:
			if parts[i] == "" {
				return nil, false
			}
			vals[sg.text] = parts[i]
		}
	}
	return vals, len(parts) == len(s.segs)
}

func (s *shape) handler(method string) (http.Handler, string) {
	if h, ok := s.handlers[method]; ok {
		return h, method
	}
	if method == http.MethodHead {
		if h, ok := s.handlers[http.MethodGet]; ok {
			return h, http.MethodGet
		}
	}
	return nil, ""
}

// ServeHTTP choisit la route la plus précise ; 404 si aucun chemin ne
// correspond, 405 avec Allow si aucune méthode ne correspond.
func (rt *Router) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	parts := strings.Split(strings.TrimPrefix(r.URL.Path, "/"), "/")
	type cand struct {
		s    *shape
		vals map[string]string
	}
	var matched []cand
	for _, s := range rt.shapes {
		if vals, ok := s.match(parts); ok {
			matched = append(matched, cand{s, vals})
		}
	}
	if len(matched) == 0 {
		http.NotFound(w, r)
		return
	}
	var best *cand
	var bestH http.Handler
	var bestM string
	for i := range matched {
		c := &matched[i]
		h, m := c.s.handler(r.Method)
		if h == nil {
			continue
		}
		if best == nil || relation(c.s.segs, best.s.segs) == 1 {
			best, bestH, bestM = c, h, m
		}
	}
	if best == nil {
		allow := map[string]bool{}
		for _, c := range matched {
			for m := range c.s.handlers {
				allow[m] = true
				if m == http.MethodGet {
					allow[http.MethodHead] = true
				}
			}
		}
		list := make([]string, 0, len(allow))
		for m := range allow {
			list = append(list, m)
		}
		slices.Sort(list)
		w.Header().Set("Allow", strings.Join(list, ", "))
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}
	for k, v := range best.vals {
		r.SetPathValue(k, v)
	}
	r.Pattern = bestM + " " + best.s.path
	bestH.ServeHTTP(w, r)
}
