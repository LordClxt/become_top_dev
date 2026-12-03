// Package lab contient un routeur HTTP compatible avec les motifs de http.ServeMux.
package lab

import (
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"unicode"
)

var (
	// ErrInvalidPattern signale un motif mal écrit.
	ErrInvalidPattern = errors.New("invalid pattern")
	// ErrConflict signale deux motifs qui se recouvrent sans que l'un soit plus spécifique.
	ErrConflict = errors.New("conflicting patterns")
)

type segment struct {
	lit   string // littéral ; "/" pour {$}
	wild  bool
	multi bool
	name  string
}

type route struct {
	str     string
	method  string
	segs    []segment
	handler http.Handler
}

// Router associe des motifs « [MÉTHODE ]/chemin » à des handlers.
type Router struct {
	routes []*route
}

func validName(s string) bool {
	if s == "" {
		return false
	}
	for i, c := range s {
		if !unicode.IsLetter(c) && c != '_' && (i == 0 || !unicode.IsDigit(c)) {
			return false
		}
	}
	return true
}

func parse(pattern string) (*route, error) {
	bad := func(format string, args ...any) error {
		return fmt.Errorf("%w %q: %s", ErrInvalidPattern, pattern, fmt.Sprintf(format, args...))
	}
	rt := &route{str: pattern}
	path := pattern
	if i := strings.IndexAny(pattern, " \t"); i >= 0 {
		rt.method, path = pattern[:i], strings.TrimLeft(pattern[i:], " \t")
		if rt.method == "" || strings.IndexFunc(rt.method, func(r rune) bool { return r < 'A' || r > 'Z' }) >= 0 {
			return nil, bad("bad method %q", rt.method)
		}
	}
	if !strings.HasPrefix(path, "/") {
		return nil, bad("path must start with /")
	}
	names := map[string]bool{}
	rest := path[1:]
	for {
		seg, after, more := strings.Cut(rest, "/")
		last := !more
		switch {
		case seg == "" && last:
			// motif terminé par / : sous-arbre
			if len(rt.segs) == 0 || !rt.segs[len(rt.segs)-1].multi {
				rt.segs = append(rt.segs, segment{multi: true})
			}
		case seg == "{$}":
			if !last {
				return nil, bad("{$} not at end")
			}
			rt.segs = append(rt.segs, segment{lit: "/"})
		case strings.HasPrefix(seg, "{"):
			if !strings.HasSuffix(seg, "}") {
				return nil, bad("bad wildcard segment %q", seg)
			}
			name := seg[1 : len(seg)-1]
			s := segment{wild: true}
			if n, ok := strings.CutSuffix(name, "..."); ok {
				if !last {
					return nil, bad("{...} wildcard not at end")
				}
				s = segment{multi: true}
				name = n
			}
			if !validName(name) {
				return nil, bad("bad wildcard name %q", name)
			}
			if names[name] {
				return nil, bad("duplicate wildcard name %q", name)
			}
			names[name] = true
			s.name = name
			rt.segs = append(rt.segs, s)
		case strings.ContainsAny(seg, "{}"):
			return nil, bad("bad wildcard segment %q", seg)
		case seg == "":
			return nil, bad("empty segment")
		default:
			u, err := url.PathUnescape(seg)
			if err != nil {
				return nil, bad("bad escape in %q", seg)
			}
			rt.segs = append(rt.segs, segment{lit: u})
		}
		if last {
			break
		}
		rest = after
	}
	return rt, nil
}

type relation int

const (
	equivalent relation = iota
	moreGeneral
	moreSpecific
	disjoint
	overlaps
)

func inverse(r relation) relation {
	switch r {
	case moreGeneral:
		return moreSpecific
	case moreSpecific:
		return moreGeneral
	}
	return r
}

func combine(r1, r2 relation) relation {
	switch r1 {
	case equivalent:
		return r2
	case disjoint:
		return disjoint
	case overlaps:
		if r2 == disjoint {
			return disjoint
		}
		return overlaps
	}
	switch r2 {
	case equivalent:
		return r1
	case inverse(r1):
		return overlaps
	}
	return r2
}

func compareMethods(m1, m2 string) relation {
	switch {
	case m1 == m2:
		return equivalent
	case m1 == "":
		return moreGeneral
	case m2 == "":
		return moreSpecific
	case m1 == "GET" && m2 == "HEAD":
		return moreGeneral
	case m1 == "HEAD" && m2 == "GET":
		return moreSpecific
	}
	return disjoint
}

func compareSegments(s1, s2 segment) relation {
	switch {
	case s1.multi && s2.multi:
		return equivalent
	case s1.multi:
		return moreGeneral
	case s2.multi:
		return moreSpecific
	case s1.wild && s2.wild:
		return equivalent
	case s1.wild:
		if s2.lit == "/" {
			return disjoint
		}
		return moreGeneral
	case s2.wild:
		if s1.lit == "/" {
			return disjoint
		}
		return moreSpecific
	case s1.lit == s2.lit:
		return equivalent
	}
	return disjoint
}

func comparePaths(p1, p2 []segment) relation {
	last1, last2 := p1[len(p1)-1].multi, p2[len(p2)-1].multi
	if len(p1) != len(p2) && !last1 && !last2 {
		return disjoint
	}
	rel := equivalent
	i := 0
	for ; i < len(p1) && i < len(p2); i++ {
		rel = combine(rel, compareSegments(p1[i], p2[i]))
		if rel == disjoint {
			return rel
		}
	}
	switch {
	case len(p1) == len(p2):
		return rel
	case len(p1) < len(p2) && last1:
		return combine(rel, moreGeneral)
	case len(p2) < len(p1) && last2:
		return combine(rel, moreSpecific)
	}
	return disjoint
}

func compare(a, b *route) relation {
	m := compareMethods(a.method, b.method)
	if m == disjoint {
		return disjoint
	}
	return combine(m, comparePaths(a.segs, b.segs))
}

// Handle enregistre h pour pattern.
func (rt *Router) Handle(pattern string, h http.Handler) error {
	r, err := parse(pattern)
	if err != nil {
		return err
	}
	for _, o := range rt.routes {
		if rel := compare(r, o); rel == equivalent || rel == overlaps {
			return fmt.Errorf("%w: %q and %q", ErrConflict, pattern, o.str)
		}
	}
	r.handler = h
	rt.routes = append(rt.routes, r)
	return nil
}

func methodMatches(pm, m string) bool {
	return pm == "" || pm == m || (pm == "GET" && m == "HEAD")
}

// matchPath renvoie les valeurs des jokers si r correspond aux segments de la requête.
func (r *route) matchPath(segs []string) ([][2]string, bool) {
	var vals [][2]string
	for i, s := range r.segs {
		if s.multi {
			if len(segs) <= i {
				return nil, false
			}
			if s.name != "" {
				vals = append(vals, [2]string{s.name, strings.Join(segs[i:], "/")})
			}
			return vals, true
		}
		if i >= len(segs) {
			return nil, false
		}
		switch {
		case s.wild:
			if segs[i] == "" {
				return nil, false
			}
			vals = append(vals, [2]string{s.name, segs[i]})
		case s.lit == "/":
			if segs[i] != "" || i != len(segs)-1 {
				return nil, false
			}
		case s.lit != segs[i]:
			return nil, false
		}
	}
	return vals, len(segs) == len(r.segs)
}

func split(path string) []string {
	segs := strings.Split(path[1:], "/")
	for i, s := range segs {
		if u, err := url.PathUnescape(s); err == nil {
			segs[i] = u
		}
	}
	return segs
}

func (rt *Router) match(method, path string) (*route, [][2]string) {
	segs := split(path)
	var best *route
	var bestVals [][2]string
	for _, r := range rt.routes {
		if !methodMatches(r.method, method) {
			continue
		}
		vals, ok := r.matchPath(segs)
		if !ok {
			continue
		}
		if best == nil || compare(r, best) == moreSpecific {
			best, bestVals = r, vals
		}
	}
	return best, bestVals
}

// exact dit si r correspond à path sans qu'un joker multiple absorbe une partie non vide.
func exact(r *route, path string) bool {
	if r == nil {
		return false
	}
	if !r.segs[len(r.segs)-1].multi {
		return true
	}
	if !strings.HasSuffix(path, "/") {
		return false
	}
	return len(r.segs) == strings.Count(path, "/")
}

// ServeHTTP choisit le motif le plus spécifique et appelle son handler.
func (rt *Router) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	path := req.URL.EscapedPath()
	if path == "" {
		path = "/"
	}
	r, vals := rt.match(req.Method, path)
	if !exact(r, path) && !strings.HasSuffix(path, "/") {
		if r2, _ := rt.match(req.Method, path+"/"); exact(r2, path+"/") {
			u := &url.URL{Path: req.URL.Path + "/", RawQuery: req.URL.RawQuery}
			http.Redirect(w, req, u.String(), http.StatusTemporaryRedirect)
			return
		}
	}
	if r == nil {
		allowed := rt.allowed(path)
		if len(allowed) > 0 {
			w.Header().Set("Allow", strings.Join(allowed, ", "))
			http.Error(w, http.StatusText(http.StatusMethodNotAllowed), http.StatusMethodNotAllowed)
			return
		}
		http.NotFound(w, req)
		return
	}
	for _, v := range vals {
		req.SetPathValue(v[0], v[1])
	}
	req.Pattern = r.str
	r.handler.ServeHTTP(w, req)
}

func (rt *Router) allowed(path string) []string {
	set := map[string]bool{}
	add := func(p string) {
		segs := split(p)
		for _, r := range rt.routes {
			if r.method == "" {
				continue
			}
			if _, ok := r.matchPath(segs); ok {
				set[r.method] = true
				if r.method == "GET" {
					set["HEAD"] = true
				}
			}
		}
	}
	add(path)
	if !strings.HasSuffix(path, "/") {
		add(path + "/")
	}
	var out []string
	for m := range set {
		out = append(out, m)
	}
	slices.Sort(out)
	return out
}
