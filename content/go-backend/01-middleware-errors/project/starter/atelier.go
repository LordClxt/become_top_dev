// Package atelier est un mini-framework web construit sur net/http.
//
// Ce fichier reprend le jalon du module 00, avec deux changements : les
// routes reçoivent des HandlerFunc qui renvoient une error, et New et add
// passent par stack et endpoint, que tu écris dans web.go. Ne le modifie pas.
package atelier

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"sync/atomic"
	"time"
)

// Erreurs renvoyées par Err, URL et Run.
var (
	ErrRoute         = errors.New("atelier: invalid route")
	ErrDuplicateName = errors.New("atelier: duplicate route name")
	ErrNoRoute       = errors.New("atelier: no route with this name")
	ErrParams        = errors.New("atelier: wrong route parameters")
)

// Middleware enveloppe un handler.
type Middleware func(http.Handler) http.Handler

// RouteInfo décrit une route enregistrée.
type RouteInfo struct {
	Method, Path, Name string
}

// App est une application Atelier. Elle implémente http.Handler.
type App struct {
	mux      *http.ServeMux
	handler  http.Handler
	routes   []*Route
	names    map[string]*Route
	errs     []error
	draining atomic.Bool
	web      webState
}

// New crée une application ; mws enveloppent toutes les requêtes, routées
// ou non, le premier étant le plus à l'extérieur.
func New(mws ...Middleware) *App {
	a := &App{mux: http.NewServeMux(), names: map[string]*Route{}}
	a.handler = a.stack(chain(a.mux, mws))
	return a
}

func chain(h http.Handler, mws []Middleware) http.Handler {
	for i := len(mws) - 1; i >= 0; i-- {
		h = mws[i](h)
	}
	return h
}

// ServeHTTP répond à /up avant tout middleware, puis passe la requête aux
// middlewares globaux et au routeur.
func (a *App) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path == "/up" && (r.Method == http.MethodGet || r.Method == http.MethodHead) {
		if a.draining.Load() {
			http.Error(w, "draining", http.StatusServiceUnavailable)
			return
		}
		io.WriteString(w, "ok")
		return
	}
	a.handler.ServeHTTP(w, r)
}

// Route est une route enregistrée.
type Route struct {
	app          *App
	method, path string
	name         string
}

// Name donne un nom à la route, pour URL.
func (rt *Route) Name(name string) *Route {
	if rt == nil {
		return nil
	}
	if _, dup := rt.app.names[name]; dup {
		rt.app.errs = append(rt.app.errs, fmt.Errorf("%w: %q", ErrDuplicateName, name))
		return rt
	}
	rt.name = name
	rt.app.names[name] = rt
	return rt
}

// Group regroupe des routes sous un préfixe et des middlewares.
type Group struct {
	app    *App
	prefix string
	mws    []Middleware
}

func (a *App) root() *Group { return &Group{app: a} }

// Group crée un groupe de routes.
func (a *App) Group(prefix string, mws ...Middleware) *Group { return a.root().Group(prefix, mws...) }

// Group crée un sous-groupe : préfixes et middlewares s'ajoutent à ceux du parent.
func (g *Group) Group(prefix string, mws ...Middleware) *Group {
	return &Group{app: g.app, prefix: g.prefix + prefix, mws: append(slices.Clip(g.mws), mws...)}
}

func (a *App) Get(path string, h HandlerFunc) *Route    { return a.root().Get(path, h) }
func (a *App) Post(path string, h HandlerFunc) *Route   { return a.root().Post(path, h) }
func (a *App) Put(path string, h HandlerFunc) *Route    { return a.root().Put(path, h) }
func (a *App) Patch(path string, h HandlerFunc) *Route  { return a.root().Patch(path, h) }
func (a *App) Delete(path string, h HandlerFunc) *Route { return a.root().Delete(path, h) }

func (g *Group) Get(path string, h HandlerFunc) *Route  { return g.add(http.MethodGet, path, h) }
func (g *Group) Post(path string, h HandlerFunc) *Route { return g.add(http.MethodPost, path, h) }
func (g *Group) Put(path string, h HandlerFunc) *Route  { return g.add(http.MethodPut, path, h) }
func (g *Group) Patch(path string, h HandlerFunc) *Route {
	return g.add(http.MethodPatch, path, h)
}
func (g *Group) Delete(path string, h HandlerFunc) *Route {
	return g.add(http.MethodDelete, path, h)
}

func (g *Group) add(method, path string, h HandlerFunc) (rt *Route) {
	full := g.prefix + path
	pattern := method + " " + full
	if strings.HasSuffix(full, "/") {
		pattern += "{$}" // un chemin Atelier est exact, jamais un sous-arbre
	}
	defer func() {
		if p := recover(); p != nil {
			g.app.errs = append(g.app.errs, fmt.Errorf("%w: %v", ErrRoute, p))
			rt = nil
		}
	}()
	g.app.mux.Handle(pattern, g.app.endpoint(pattern, h, g.mws))
	rt = &Route{app: g.app, method: method, path: full}
	g.app.routes = append(g.app.routes, rt)
	return rt
}

// Err renvoie toutes les erreurs d'enregistrement, réunies, ou nil.
func (a *App) Err() error { return errors.Join(a.errs...) }

// Routes renvoie les routes triées par chemin puis par méthode.
func (a *App) Routes() []RouteInfo {
	out := make([]RouteInfo, 0, len(a.routes))
	for _, r := range a.routes {
		out = append(out, RouteInfo{Method: r.method, Path: r.path, Name: r.name})
	}
	slices.SortFunc(out, func(x, y RouteInfo) int {
		return cmp.Or(cmp.Compare(x.Path, y.Path), cmp.Compare(x.Method, y.Method))
	})
	return out
}

// URL construit le chemin de la route nommée name. params donne les
// valeurs des jokers par paires nom, valeur.
func (a *App) URL(name string, params ...string) (string, error) {
	rt, ok := a.names[name]
	if !ok {
		return "", fmt.Errorf("%w: %q", ErrNoRoute, name)
	}
	if len(params)%2 != 0 {
		return "", fmt.Errorf("%w: odd number of arguments", ErrParams)
	}
	vals := map[string]string{}
	for i := 0; i < len(params); i += 2 {
		vals[params[i]] = params[i+1]
	}
	segs := strings.Split(rt.path, "/")
	used := 0
	for i, s := range segs {
		if !strings.HasPrefix(s, "{") || !strings.HasSuffix(s, "}") {
			continue
		}
		key := strings.Trim(s, "{}")
		if key == "$" {
			segs[i] = ""
			continue
		}
		rest := strings.HasSuffix(key, "...")
		key = strings.TrimSuffix(key, "...")
		v, ok := vals[key]
		if !ok {
			return "", fmt.Errorf("%w: missing %q", ErrParams, key)
		}
		used++
		if rest {
			parts := strings.Split(v, "/")
			for j, p := range parts {
				parts[j] = url.PathEscape(p)
			}
			segs[i] = strings.Join(parts, "/")
		} else {
			segs[i] = url.PathEscape(v)
		}
	}
	if used != len(vals) {
		return "", fmt.Errorf("%w: unknown parameter", ErrParams)
	}
	return strings.Join(segs, "/"), nil
}

// RunOptions règle l'arrêt de Run.
type RunOptions struct {
	Drain time.Duration // /up répond 503 pendant ce temps avant Shutdown
	Grace time.Duration // délai laissé aux requêtes en cours
}

// NewServer renvoie le http.Server de l'application, avec des délais sûrs.
func (a *App) NewServer() *http.Server {
	return &http.Server{
		Handler:           a,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      60 * time.Second,
		IdleTimeout:       2 * time.Minute,
		MaxHeaderBytes:    32 << 10,
	}
}

// Run refuse de démarrer si des routes sont invalides, puis sert l'application
// sur ln jusqu'à l'annulation de ctx et l'arrête avec vidange et grâce.
func (a *App) Run(ctx context.Context, ln net.Listener, opts RunOptions) error {
	if err := a.Err(); err != nil {
		ln.Close()
		return err
	}
	base, cancelBase := context.WithCancel(context.Background())
	defer cancelBase()
	srv := a.NewServer()
	srv.BaseContext = func(net.Listener) context.Context { return base }
	served := make(chan error, 1)
	go func() { served <- srv.Serve(ln) }()
	select {
	case err := <-served:
		return fmt.Errorf("serve: %w", err)
	case <-ctx.Done():
	}
	a.draining.Store(true)
	time.Sleep(opts.Drain)
	sctx, cancel := context.WithTimeout(context.Background(), opts.Grace)
	defer cancel()
	err := srv.Shutdown(sctx)
	<-served
	if err != nil {
		cancelBase()
		srv.Close()
		return fmt.Errorf("graceful shutdown: %w", err)
	}
	return nil
}
