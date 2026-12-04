package atelier_test

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"atelier"
)

func say(s string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "%s|%s", s, r.PathValue("id"))
	}
}

// tag ajoute son nom à l'en-tête X-Trace, à l'aller.
func tag(name string) atelier.Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Add("X-Trace", name)
			next.ServeHTTP(w, r)
		})
	}
}

func call(h http.Handler, method, path string) (int, string, []string, string) {
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(method, path, nil))
	res := rec.Result()
	b, _ := io.ReadAll(res.Body)
	return res.StatusCode, strings.TrimSpace(string(b)), res.Header.Values("X-Trace"), res.Header.Get("Allow")
}

// ---------- M1 : routes, groupes, middlewares, erreurs d'enregistrement ----------

func TestM1Routes(t *testing.T) {
	app := atelier.New()
	app.Get("/", say("home"))
	app.Get("/orders/{id}", say("show"))
	app.Post("/orders", say("create"))
	app.Put("/orders/{id}", say("put"))
	app.Patch("/orders/{id}", say("patch"))
	app.Delete("/orders/{id}", say("delete"))
	if err := app.Err(); err != nil {
		t.Fatalf("Err() = %v", err)
	}
	cases := []struct {
		method, path string
		status       int
		body, allow  string
	}{
		{"GET", "/orders/7", 200, "show|7", ""},
		{"POST", "/orders", 200, "create|", ""},
		{"PUT", "/orders/7", 200, "put|7", ""},
		{"PATCH", "/orders/7", 200, "patch|7", ""},
		{"DELETE", "/orders/7", 200, "delete|7", ""},
		{"POST", "/orders/7", 405, "Method Not Allowed", "DELETE, GET, HEAD, PATCH, PUT"},
		{"GET", "/", 200, "home|", ""},
		{"GET", "/nope", 404, "404 page not found", ""},
	}
	for _, c := range cases {
		s, b, _, allow := call(app, c.method, c.path)
		if s != c.status || b != c.body || allow != c.allow {
			t.Errorf("%s %s = %d %q Allow=%q ; want %d %q Allow=%q", c.method, c.path, s, b, allow, c.status, c.body, c.allow)
		}
	}
}

func TestM1GroupsAndMiddlewareOrder(t *testing.T) {
	app := atelier.New(tag("global1"), tag("global2"))
	api := app.Group("/api", tag("api"))
	v1 := api.Group("/v1", tag("v1a"), tag("v1b"))
	v1.Get("/orders/{id}", say("v1show"))
	api.Get("/health", say("health"))
	admin := app.Group("/admin", tag("admin"))
	admin.Delete("/orders/{id}", say("purge"))
	if err := app.Err(); err != nil {
		t.Fatalf("Err() = %v", err)
	}
	s, b, trace, _ := call(app, "GET", "/api/v1/orders/3")
	if s != 200 || b != "v1show|3" || !slices.Equal(trace, []string{"global1", "global2", "api", "v1a", "v1b"}) {
		t.Errorf("GET /api/v1/orders/3 = %d %q trace=%v ; want 200 v1show|3 [global1 global2 api v1a v1b]", s, b, trace)
	}
	_, _, trace, _ = call(app, "GET", "/api/health")
	if !slices.Equal(trace, []string{"global1", "global2", "api"}) {
		t.Errorf("trace /api/health = %v : les middlewares de v1 ne doivent pas s'y appliquer", trace)
	}
	_, _, trace, _ = call(app, "DELETE", "/admin/orders/1")
	if !slices.Equal(trace, []string{"global1", "global2", "admin"}) {
		t.Errorf("trace /admin = %v", trace)
	}
	s, _, trace, _ = call(app, "GET", "/missing")
	if s != 404 || !slices.Equal(trace, []string{"global1", "global2"}) {
		t.Errorf("404 : %d trace=%v ; les middlewares globaux enveloppent aussi les 404", s, trace)
	}
}

func TestM1GroupDoesNotLeak(t *testing.T) {
	app := atelier.New()
	base := app.Group("/a", tag("a"))
	b1 := base.Group("/b", tag("b"))
	b2 := base.Group("/c", tag("c"))
	b1.Get("/x", say("bx"))
	b2.Get("/x", say("cx"))
	_, _, t1, _ := call(app, "GET", "/a/b/x")
	_, _, t2, _ := call(app, "GET", "/a/c/x")
	if !slices.Equal(t1, []string{"a", "b"}) || !slices.Equal(t2, []string{"a", "c"}) {
		t.Errorf("traces %v et %v ; want [a b] et [a c] : deux sous-groupes partagent la slice de middlewares du parent", t1, t2)
	}
}

func TestM1RegistrationErrorsAreCollected(t *testing.T) {
	app := atelier.New()
	app.Get("/posts/{id}", say("a"))
	app.Get("/{resource}/latest", say("b"))
	app.Get("/b_{x}", say("c"))
	app.Get("/ok", say("ok"))
	err := app.Err()
	if !errors.Is(err, atelier.ErrRoute) {
		t.Fatalf("Err() = %v, want une erreur qui enveloppe ErrRoute", err)
	}
	joined, ok := err.(interface{ Unwrap() []error })
	if !ok || len(joined.Unwrap()) != 2 {
		t.Errorf("Err() doit réunir les 2 erreurs avec errors.Join (toutes les erreurs à la fois) : %v", err)
	}
	if s, _, _, _ := call(app, "GET", "/ok"); s != 200 {
		t.Errorf("les routes valides restent enregistrées : /ok = %d", s)
	}
}

// ---------- M2 : noms, URL, liste des routes ----------

func TestM2URL(t *testing.T) {
	app := atelier.New()
	app.Get("/orders/{id}", say("show")).Name("orders.show")
	app.Group("/shops/{shop}").Get("/files/{path...}", say("file")).Name("files")
	app.Get("/{$}", say("home")).Name("home")
	cases := []struct {
		name   string
		params []string
		want   string
		err    error
	}{
		{"orders.show", []string{"id", "42"}, "/orders/42", nil},
		{"orders.show", []string{"id", "a b/c"}, "/orders/a%20b%2Fc", nil},
		{"files", []string{"shop", "lyon", "path", "docs/a b.pdf"}, "/shops/lyon/files/docs/a%20b.pdf", nil},
		{"home", nil, "/", nil},
		{"nope", nil, "", atelier.ErrNoRoute},
		{"orders.show", nil, "", atelier.ErrParams},
		{"orders.show", []string{"id"}, "", atelier.ErrParams},
		{"orders.show", []string{"id", "1", "x", "2"}, "", atelier.ErrParams},
	}
	for _, c := range cases {
		got, err := app.URL(c.name, c.params...)
		if c.err != nil {
			if !errors.Is(err, c.err) {
				t.Errorf("URL(%q, %q) erreur = %v, want %v", c.name, c.params, err, c.err)
			}
			continue
		}
		if err != nil || got != c.want {
			t.Errorf("URL(%q, %q) = %q, %v ; want %q", c.name, c.params, got, err, c.want)
		}
	}
	// L'URL construite atteint bien la route.
	u, _ := app.URL("orders.show", "id", "a b")
	if _, b, _, _ := call(app, "GET", u); b != "show|a b" {
		t.Errorf("GET %s = %q, want show|a b", u, b)
	}
}

func TestM2DuplicateNameAndRoutes(t *testing.T) {
	app := atelier.New()
	app.Post("/orders", say("create")).Name("orders.store")
	app.Get("/orders/{id}", say("show")).Name("orders.show")
	app.Get("/orders", say("list")).Name("orders.index")
	app.Delete("/orders/{id}", say("delete")).Name("orders.show")
	if err := app.Err(); !errors.Is(err, atelier.ErrDuplicateName) {
		t.Errorf("Err() = %v, want ErrDuplicateName", err)
	}
	want := []atelier.RouteInfo{
		{Method: "GET", Path: "/orders", Name: "orders.index"},
		{Method: "POST", Path: "/orders", Name: "orders.store"},
		{Method: "DELETE", Path: "/orders/{id}", Name: ""},
		{Method: "GET", Path: "/orders/{id}", Name: "orders.show"},
	}
	if got := app.Routes(); !slices.Equal(got, want) {
		t.Errorf("Routes() = %v\nwant %v", got, want)
	}
}

// ---------- M3 : /up, délais, démarrage refusé, arrêt avec vidange ----------

func TestM3UpBypassesMiddleware(t *testing.T) {
	blocked := func(http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { http.Error(w, "forbidden", 403) })
	}
	app := atelier.New(blocked)
	app.Get("/x", say("x"))
	if s, b, _, _ := call(app, "GET", "/up"); s != 200 || b != "ok" {
		t.Errorf("/up = %d %q, want 200 ok avant tout middleware", s, b)
	}
	if s, _, _, _ := call(app, "GET", "/x"); s != 403 {
		t.Errorf("/x = %d, want 403 (le middleware global s'applique)", s)
	}
}

func TestM3ServerTimeouts(t *testing.T) {
	s := atelier.New().NewServer()
	if s.Handler == nil || s.ReadHeaderTimeout <= 0 || s.ReadHeaderTimeout > 10*time.Second ||
		s.WriteTimeout <= 0 || s.IdleTimeout <= 0 || s.MaxHeaderBytes <= 0 || s.MaxHeaderBytes > 64<<10 {
		t.Errorf("NewServer : Handler=%v ReadHeaderTimeout=%v WriteTimeout=%v IdleTimeout=%v MaxHeaderBytes=%d",
			s.Handler != nil, s.ReadHeaderTimeout, s.WriteTimeout, s.IdleTimeout, s.MaxHeaderBytes)
	}
}

func TestM3RunRefusesInvalidApp(t *testing.T) {
	app := atelier.New()
	app.Get("/a/{x", say("bad"))
	ln, _ := net.Listen("tcp", "127.0.0.1:0")
	defer ln.Close()
	errc := make(chan error, 1)
	go func() { errc <- app.Run(context.Background(), ln, atelier.RunOptions{Grace: time.Second}) }()
	select {
	case err := <-errc:
		if !errors.Is(err, atelier.ErrRoute) {
			t.Errorf("Run = %v, want ErrRoute", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("Run a démarré une application aux routes invalides")
	}
}

func TestM3RunDrainsThenStops(t *testing.T) {
	app := atelier.New()
	started := make(chan struct{})
	var once sync.Once
	app.Post("/orders", func(w http.ResponseWriter, r *http.Request) {
		once.Do(func() { close(started) })
		time.Sleep(500 * time.Millisecond)
		io.WriteString(w, "saved")
	})
	ln, _ := net.Listen("tcp", "127.0.0.1:0")
	url := "http://" + ln.Addr().String()
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() {
		done <- app.Run(ctx, ln, atelier.RunOptions{Drain: 200 * time.Millisecond, Grace: 2 * time.Second})
	}()
	c := &http.Client{Transport: &http.Transport{DisableKeepAlives: true}}
	slow := make(chan string, 1)
	go func() {
		r, err := c.Post(url+"/orders", "text/plain", nil)
		if err != nil {
			slow <- "error: " + err.Error()
			return
		}
		b, _ := io.ReadAll(r.Body)
		r.Body.Close()
		slow <- string(b)
	}()
	<-started
	cancel()
	time.Sleep(50 * time.Millisecond)
	if r, err := c.Get(url + "/up"); err != nil || r.StatusCode != 503 {
		t.Errorf("/up pendant la vidange : %v %v, want 503", r, err)
	}
	select {
	case err := <-done:
		if err != nil {
			t.Errorf("Run = %v, want nil", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("Run n'a pas rendu la main")
	}
	if got := <-slow; got != "saved" {
		t.Errorf("requête en cours : %q, want saved", got)
	}
}
