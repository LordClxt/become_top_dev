// Package atelier est un mini-framework web construit sur net/http.
package atelier

import (
	"context"
	"errors"
	"net"
	"net/http"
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
	// TODO
}

// New crée une application ; mws enveloppent toutes les requêtes, routées
// ou non, le premier étant le plus à l'extérieur.
func New(mws ...Middleware) *App {
	return &App{}
}

// ServeHTTP répond à /up avant tout middleware, puis passe la requête aux
// middlewares globaux et au routeur.
func (a *App) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	http.NotFound(w, r)
}

// Route est une route enregistrée.
type Route struct {
	// TODO
}

// Name donne un nom à la route, pour URL.
func (rt *Route) Name(name string) *Route { return rt }

// Group regroupe des routes sous un préfixe et des middlewares.
type Group struct {
	// TODO
}

// Group crée un groupe de routes.
func (a *App) Group(prefix string, mws ...Middleware) *Group { return &Group{} }

// Group crée un sous-groupe : préfixes et middlewares s'ajoutent à ceux du parent.
func (g *Group) Group(prefix string, mws ...Middleware) *Group { return &Group{} }

func (a *App) Get(path string, h http.HandlerFunc) *Route    { return nil }
func (a *App) Post(path string, h http.HandlerFunc) *Route   { return nil }
func (a *App) Put(path string, h http.HandlerFunc) *Route    { return nil }
func (a *App) Patch(path string, h http.HandlerFunc) *Route  { return nil }
func (a *App) Delete(path string, h http.HandlerFunc) *Route { return nil }

func (g *Group) Get(path string, h http.HandlerFunc) *Route    { return nil }
func (g *Group) Post(path string, h http.HandlerFunc) *Route   { return nil }
func (g *Group) Put(path string, h http.HandlerFunc) *Route    { return nil }
func (g *Group) Patch(path string, h http.HandlerFunc) *Route  { return nil }
func (g *Group) Delete(path string, h http.HandlerFunc) *Route { return nil }

// Err renvoie toutes les erreurs d'enregistrement, réunies, ou nil.
func (a *App) Err() error { return nil }

// Routes renvoie les routes triées par chemin puis par méthode.
func (a *App) Routes() []RouteInfo { return nil }

// URL construit le chemin de la route nommée name. params donne les
// valeurs des jokers par paires nom, valeur.
func (a *App) URL(name string, params ...string) (string, error) {
	return "", ErrNoRoute
}

// RunOptions règle l'arrêt de Run.
type RunOptions struct {
	Drain time.Duration // /up répond 503 pendant ce temps avant Shutdown
	Grace time.Duration // délai laissé aux requêtes en cours
}

// NewServer renvoie le http.Server de l'application, avec des délais sûrs.
func (a *App) NewServer() *http.Server {
	return &http.Server{Handler: a}
}

// Run refuse de démarrer si des routes sont invalides, puis sert l'application
// sur ln jusqu'à l'annulation de ctx et l'arrête avec vidange et grâce.
func (a *App) Run(ctx context.Context, ln net.Listener, opts RunOptions) error {
	return http.Serve(ln, a)
}
