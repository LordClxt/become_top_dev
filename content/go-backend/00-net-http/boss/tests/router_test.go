package router_test

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"router"
)

func h(name string, keys ...string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var b strings.Builder
		b.WriteString(name)
		for _, k := range keys {
			fmt.Fprintf(&b, " %s=%s", k, r.PathValue(k))
		}
		fmt.Fprintf(&b, " [%s]", r.Pattern)
		io.WriteString(w, b.String())
	})
}

func must(t *testing.T, rt *router.Router, method, path string, hd http.Handler) {
	t.Helper()
	if err := rt.Handle(method, path, hd); err != nil {
		t.Fatalf("Handle(%s %s) = %v", method, path, err)
	}
}

func call(rt http.Handler, method, path string) (int, string, string) {
	rec := httptest.NewRecorder()
	rt.ServeHTTP(rec, httptest.NewRequest(method, path, nil))
	res := rec.Result()
	b, _ := io.ReadAll(res.Body)
	return res.StatusCode, strings.TrimSpace(string(b)), res.Header.Get("Allow")
}

type tc struct {
	method, path string
	status       int
	body, allow  string
}

func check(t *testing.T, rt http.Handler, cases []tc) {
	t.Helper()
	for _, c := range cases {
		s, b, a := call(rt, c.method, c.path)
		if s != c.status || b != c.body || a != c.allow {
			t.Errorf("%s %s = %d %q Allow=%q ; want %d %q Allow=%q", c.method, c.path, s, b, a, c.status, c.body, c.allow)
		}
	}
}

func TestMatchAndPrecedence(t *testing.T) {
	routes := []struct{ m, p, name string }{
		{"GET", "/orders/{id}", "show"},
		{"GET", "/orders/latest", "latest"},
		{"DELETE", "/orders/{id}", "cancel"},
		{"POST", "/orders", "create"},
		{"GET", "/orders/{id}/lines/{n}", "line"},
		{"GET", "/files/{path...}", "file"},
		{"GET", "/files/public/{path...}", "public"},
		{"GET", "/a/{x}/c", "axc"},
		{"GET", "/a/{p...}", "arest"},
		{"GET", "/", "home"},
	}
	cases := []tc{
		{"GET", "/orders/7", 200, "show id=7 [GET /orders/{id}]", ""},
		{"GET", "/orders/latest", 200, "latest id= [GET /orders/latest]", ""},
		{"HEAD", "/orders/latest", 200, "latest id= [GET /orders/latest]", ""},
		{"DELETE", "/orders/latest", 200, "cancel id=latest [DELETE /orders/{id}]", ""},
		{"GET", "/orders/7/lines/2", 200, "line id=7 n=2 [GET /orders/{id}/lines/{n}]", ""},
		{"GET", "/files/a/b.pdf", 200, "file path=a/b.pdf [GET /files/{path...}]", ""},
		{"GET", "/files/", 200, "file path= [GET /files/{path...}]", ""},
		{"GET", "/files/public/x/y", 200, "public path=x/y [GET /files/public/{path...}]", ""},
		{"GET", "/a/b/c", 200, "axc x=b [GET /a/{x}/c]", ""},
		{"GET", "/a/b/d", 200, "arest p=b/d [GET /a/{p...}]", ""},
		{"GET", "/", 200, "home [GET /]", ""},
		{"GET", "/files", 404, "404 page not found", ""},
		{"GET", "/orders/7/", 404, "404 page not found", ""},
		{"GET", "/orders/", 404, "404 page not found", ""},
		{"GET", "/nope", 404, "404 page not found", ""},
		{"PUT", "/orders/7", 405, "Method Not Allowed", "DELETE, GET, HEAD"},
		{"GET", "/orders", 405, "Method Not Allowed", "POST"},
		{"POST", "/orders/latest", 405, "Method Not Allowed", "DELETE, GET, HEAD"},
	}
	keys := map[string][]string{"show": {"id"}, "latest": {"id"}, "cancel": {"id"}, "line": {"id", "n"}, "file": {"path"}, "public": {"path"}, "axc": {"x"}, "arest": {"p"}}
	// L'ordre d'enregistrement ne doit rien changer.
	for _, reverse := range []bool{false, true} {
		rt := router.New()
		for i := range routes {
			r := routes[i]
			if reverse {
				r = routes[len(routes)-1-i]
			}
			must(t, rt, r.m, r.p, h(r.name, keys[r.name]...))
		}
		check(t, rt, cases)
	}
}

func TestConflicts(t *testing.T) {
	cases := []struct {
		first, second [2]string
		ok            bool
	}{
		{[2]string{"GET", "/posts/{id}"}, [2]string{"GET", "/{resource}/latest"}, false},
		{[2]string{"GET", "/{a}/{b}"}, [2]string{"GET", "/x/{p...}"}, false},
		{[2]string{"GET", "/x"}, [2]string{"GET", "/x"}, false},
		{[2]string{"GET", "/orders/{id}"}, [2]string{"GET", "/orders/{ref}"}, false},
		{[2]string{"GET", "/files/{p...}"}, [2]string{"POST", "/files/{q...}"}, false},
		{[2]string{"GET", "/x"}, [2]string{"POST", "/x"}, true},
		{[2]string{"GET", "/orders/{id}"}, [2]string{"POST", "/orders/{id}"}, true},
		{[2]string{"GET", "/images/{p...}"}, [2]string{"GET", "/images/thumbs/{p...}"}, true},
		{[2]string{"GET", "/a/{x}"}, [2]string{"GET", "/b/{x}"}, true},
		{[2]string{"GET", "/a/{x}"}, [2]string{"GET", "/a/{x}/b"}, true},
	}
	for _, c := range cases {
		rt := router.New()
		must(t, rt, c.first[0], c.first[1], h("first"))
		err := rt.Handle(c.second[0], c.second[1], h("second"))
		if c.ok && err != nil {
			t.Errorf("%v puis %v : %v, want nil", c.first, c.second, err)
		}
		if !c.ok && !errors.Is(err, router.ErrConflict) {
			t.Errorf("%v puis %v : %v, want ErrConflict", c.first, c.second, err)
		}
		if !c.ok {
			// Rien n'a été enregistré : la première route répond toujours seule.
			s, b, _ := call(rt, c.first[0], strings.NewReplacer("{id}", "1", "{a}", "x", "{b}", "y", "{p...}", "z", "{x}", "q").Replace(c.first[1]))
			if s != 200 || !strings.HasPrefix(b, "first") {
				t.Errorf("après un conflit refusé, %v répond %d %q", c.first, s, b)
			}
		}
	}
}

func TestBadPatterns(t *testing.T) {
	bad := [][2]string{
		{"GET", "orders"},
		{"GET", "/b_{x}"},
		{"GET", "/{x}y"},
		{"GET", "/{p...}/x"},
		{"GET", "/{x}/{x}"},
		{"GET", "/{}"},
		{"", "/x"},
		{"GET POST", "/x"},
	}
	for _, b := range bad {
		rt := router.New()
		if err := rt.Handle(b[0], b[1], h("x")); !errors.Is(err, router.ErrBadPattern) {
			t.Errorf("Handle(%q, %q) = %v, want ErrBadPattern", b[0], b[1], err)
		}
	}
}

func TestConcurrentServe(t *testing.T) {
	rt := router.New()
	must(t, rt, "GET", "/orders/{id}", h("show", "id"))
	must(t, rt, "GET", "/orders/latest", h("latest"))
	var wg sync.WaitGroup
	for i := range 50 {
		wg.Go(func() {
			path := fmt.Sprintf("/orders/%d", i)
			if _, b, _ := call(rt, "GET", path); b != fmt.Sprintf("show id=%d [GET /orders/{id}]", i) {
				t.Errorf("%s = %q", path, b)
			}
		})
	}
	wg.Wait()
}
