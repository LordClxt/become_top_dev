package lab

import (
	"errors"
	"fmt"
	"math/rand/v2"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// echo répond avec son nom, le motif choisi et les valeurs des jokers connus.
func echo(name string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "%s pattern=%q", name, r.Pattern)
		for _, k := range []string{"id", "x", "y", "rest"} {
			if v := r.PathValue(k); v != "" {
				fmt.Fprintf(w, " %s=%q", k, v)
			}
		}
	})
}

type result struct {
	code           int
	allow, loc, bd string
}

func serve(h http.Handler, method, target string) result {
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(method, target, nil))
	res := rec.Result()
	return result{res.StatusCode, res.Header.Get("Allow"), res.Header.Get("Location"), rec.Body.String()}
}

func mustHandle(t *testing.T, r *Router, patterns ...string) {
	t.Helper()
	for _, p := range patterns {
		if err := r.Handle(p, echo(p)); err != nil {
			t.Fatalf("Handle(%q) : %v", p, err)
		}
	}
}

func TestRouting(t *testing.T) {
	r := &Router{}
	mustHandle(t, r, "GET /jobs/{id}", "GET /jobs/latest", "GET /jobs/", "DELETE /jobs/{id}",
		"/files/{rest...}", "GET /{$}", "POST /jobs", "HEAD /ping", "GET /ping", "/a/{x}/b/{y}")
	cases := []struct {
		method, target string
		code           int
		want           string // préfixe du corps, ou en-tête Allow pour 405, ou Location pour 307
	}{
		{"GET", "/jobs/7", 200, `GET /jobs/{id} pattern="GET /jobs/{id}" id="7"`},
		{"GET", "/jobs/latest", 200, `GET /jobs/latest pattern="GET /jobs/latest"`},
		{"GET", "/jobs/7/logs", 200, `GET /jobs/ pattern="GET /jobs/"`},
		{"HEAD", "/jobs/7", 200, `GET /jobs/{id} `},
		{"DELETE", "/jobs/7", 200, `DELETE /jobs/{id} `},
		{"PUT", "/jobs/7", 405, "DELETE, GET, HEAD"},
		{"POST", "/jobs", 200, `POST /jobs `},
		{"GET", "/jobs", 307, "/jobs/"},
		{"GET", "/jobs?page=2", 307, "/jobs/?page=2"},
		{"DELETE", "/jobs", 405, "GET, HEAD, POST"},
		{"GET", "/files/a/b.txt", 200, `/files/{rest...} pattern="/files/{rest...}" rest="a/b.txt"`},
		{"PATCH", "/files/", 200, `/files/{rest...} pattern="/files/{rest...}"`},
		{"GET", "/files", 307, "/files/"},
		{"GET", "/", 200, `GET /{$} `},
		{"GET", "/nope", 404, ""},
		{"HEAD", "/ping", 200, `HEAD /ping `},
		{"GET", "/ping", 200, `GET /ping `},
		{"GET", "/a/1/b/2", 200, `/a/{x}/b/{y} pattern="/a/{x}/b/{y}" x="1" y="2"`},
		{"GET", "/a/1/b/", 404, ""},
		{"GET", "/jobs/a%2Fb", 200, `GET /jobs/{id} pattern="GET /jobs/{id}" id="a/b"`},
	}
	for _, c := range cases {
		got := serve(r, c.method, c.target)
		if got.code != c.code {
			t.Errorf("%s %s : statut %d, attendu %d (corps %q)", c.method, c.target, got.code, c.code, got.bd)
			continue
		}
		switch c.code {
		case 405:
			if got.allow != c.want {
				t.Errorf("%s %s : Allow %q, attendu %q", c.method, c.target, got.allow, c.want)
			}
		case 307:
			if got.loc != c.want {
				t.Errorf("%s %s : Location %q, attendu %q", c.method, c.target, got.loc, c.want)
			}
		case 200:
			if !strings.HasPrefix(got.bd, c.want) {
				t.Errorf("%s %s : corps %q, attendu le préfixe %q", c.method, c.target, got.bd, c.want)
			}
		}
	}
}

func TestInvalidPatterns(t *testing.T) {
	for _, p := range []string{"", "jobs", "GET jobs", "get /jobs", "/r/{x}/{x}", "/s/{x...}/t", "/u/{$}/v",
		"/v/{1x}", "/y{x}", "/z/{x", "/w/{}", "/q/{...}"} {
		err := (&Router{}).Handle(p, echo(p))
		if !errors.Is(err, ErrInvalidPattern) {
			t.Errorf("Handle(%q) = %v, attendu une erreur qui enveloppe ErrInvalidPattern", p, err)
		}
	}
	for _, p := range []string{"/", "GET  /w", "/a/{x}/", "/é/{été}", "/b/{_x9}"} {
		if err := (&Router{}).Handle(p, echo(p)); err != nil {
			t.Errorf("Handle(%q) = %v, attendu nil", p, err)
		}
	}
}

func TestConflicts(t *testing.T) {
	for _, pair := range [][2]string{
		{"/a/{x}", "/a/{y}"},
		{"/x/{a}/b", "/x/c/{d}"},
		{"GET /", "/z"},
		{"/p/{x...}", "/p/"},
		{"GET /jobs/{id}", "/jobs/latest"},
		{"POST /k", "POST /k"},
	} {
		r := &Router{}
		mustHandle(t, r, pair[0])
		err := r.Handle(pair[1], echo(pair[1]))
		if !errors.Is(err, ErrConflict) || !strings.Contains(err.Error(), pair[0]) || !strings.Contains(err.Error(), pair[1]) {
			t.Errorf("Handle(%q) après %q = %v ; attendu ErrConflict, avec les deux motifs dans le message", pair[1], pair[0], err)
		}
		if got := serve(r, "GET", "/a/1"); pair[0] == "/a/{x}" && !strings.HasPrefix(got.bd, "/a/{x} ") {
			t.Errorf("un motif refusé ne doit pas être enregistré : %q", got.bd)
		}
	}
	for _, pair := range [][2]string{{"HEAD /h", "GET /h"}, {"/q/{x}", "/q/{$}"}, {"GET /a", "POST /a"}, {"/b/", "/b/{x}"}} {
		r := &Router{}
		mustHandle(t, r, pair[0], pair[1])
	}
}

// Les tests suivants comparent ton routeur à http.ServeMux sur des motifs et des requêtes tirés au hasard.

var (
	methods  = []string{"", "", "GET", "POST", "HEAD"}
	segments = []string{"a", "b", "{x}", "{y}"}
	reqSegs  = []string{"a", "b", "c"}
)

func randomPattern(rng *rand.Rand) string {
	var sb strings.Builder
	if m := methods[rng.IntN(len(methods))]; m != "" {
		sb.WriteString(m + " ")
	}
	n := rng.IntN(3)
	used := map[string]bool{}
	for range n {
		s := segments[rng.IntN(len(segments))]
		if used[s] {
			s = "a"
		}
		used[s] = true
		sb.WriteString("/" + s)
	}
	switch rng.IntN(4) {
	case 0:
		if n == 0 {
			sb.WriteString("/")
		}
	case 1:
		sb.WriteString("/")
	case 2:
		sb.WriteString("/{rest...}")
	case 3:
		sb.WriteString("/{$}")
	}
	return sb.String()
}

func randomTarget(rng *rand.Rand) string {
	var sb strings.Builder
	for range rng.IntN(4) {
		sb.WriteString("/" + reqSegs[rng.IntN(len(reqSegs))])
	}
	if sb.Len() == 0 || rng.IntN(3) == 0 {
		sb.WriteString("/")
	}
	if rng.IntN(5) == 0 {
		sb.WriteString("?q=1")
	}
	return sb.String()
}

func register(mux *http.ServeMux, p string) (err error) {
	defer func() {
		if v := recover(); v != nil {
			err = fmt.Errorf("%v", v)
		}
	}()
	mux.Handle(p, echo(p))
	return nil
}

func TestAgainstServeMux(t *testing.T) {
	rng := rand.New(rand.NewPCG(11, 2026))
	for round := range 400 {
		mux := http.NewServeMux()
		r := &Router{}
		var accepted []string
		for range 2 + rng.IntN(6) {
			p := randomPattern(rng)
			want := register(mux, p)
			got := r.Handle(p, echo(p))
			if (want == nil) != (got == nil) {
				t.Fatalf("tour %d, motifs déjà acceptés %q : Handle(%q) = %v, mais ServeMux dit %v", round, accepted, p, got, want)
			}
			if want == nil {
				accepted = append(accepted, p)
			} else if !errors.Is(got, ErrConflict) {
				t.Fatalf("tour %d : Handle(%q) = %v, attendu ErrConflict", round, p, got)
			}
		}
		for range 25 {
			m := []string{"GET", "HEAD", "POST", "DELETE"}[rng.IntN(4)]
			target := randomTarget(rng)
			want, got := serve(mux, m, target), serve(r, m, target)
			if want != got {
				t.Fatalf("motifs %q\n%s %s :\n  ServeMux : %+v\n  Router   : %+v", accepted, m, target, want, got)
			}
		}
	}
}
