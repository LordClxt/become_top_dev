package web_test

import (
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"comptoir/web"
)

type order struct {
	Item string `json:"item"`
	Qty  int    `json:"qty"`
}

func TestNewServer(t *testing.T) {
	h := http.NotFoundHandler()
	s := web.NewServer(":8080", h)
	if s.Addr != ":8080" || s.Handler == nil {
		t.Fatalf("Addr/Handler mal recopiés : %q %v", s.Addr, s.Handler)
	}
	check := func(name string, d, max time.Duration) {
		if d <= 0 || d > max {
			t.Errorf("%s = %v, want entre 0 (exclu) et %v", name, d, max)
		}
	}
	check("ReadHeaderTimeout", s.ReadHeaderTimeout, 10*time.Second)
	check("WriteTimeout", s.WriteTimeout, 2*time.Minute)
	check("IdleTimeout", s.IdleTimeout, 5*time.Minute)
	if s.MaxHeaderBytes <= 0 || s.MaxHeaderBytes > 64<<10 {
		t.Errorf("MaxHeaderBytes = %d, want entre 1 et 64 Kio (le défaut est 1 Mio)", s.MaxHeaderBytes)
	}
}

// server lance un vrai serveur dont le handler décode une commande avec une limite de 64 octets.
func server(t *testing.T) string {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var o order
		if err := web.DecodeJSON(w, r, &o, 64); err != nil {
			var re *web.RequestError
			if !errors.As(err, &re) {
				http.Error(w, "not a *RequestError: "+err.Error(), 500)
				return
			}
			http.Error(w, re.Msg, re.Status)
			return
		}
		w.Write([]byte(o.Item + " x" + strconv.Itoa(o.Qty)))
	}))
	t.Cleanup(srv.Close)
	return srv.URL
}

func TestDecodeJSON(t *testing.T) {
	url := server(t)
	cases := []struct {
		name, ctype, body string
		status            int
		msg               string
	}{
		{"valide", "application/json", `{"item":"café","qty":2}`, 200, "café x2"},
		{"charset accepté", "application/json; charset=utf-8", `{"item":"thé","qty":1}`, 200, "thé x1"},
		{"mauvais type de contenu", "text/plain", `{"item":"thé","qty":1}`, 415, "Content-Type must be application/json"},
		{"pas de type de contenu", "", `{"item":"thé","qty":1}`, 415, "Content-Type must be application/json"},
		{"vide", "application/json", ``, 400, "empty body"},
		{"syntaxe", "application/json", `{"item":"thé",,}`, 400, "malformed JSON at byte 16"},
		{"tronqué", "application/json", `{"item":"th`, 400, "malformed JSON"},
		{"mauvais type", "application/json", `{"item":"thé","qty":"deux"}`, 400, `field "qty" has the wrong type`},
		{"champ inconnu", "application/json", `{"item":"thé","qty":1,"price":0}`, 400, `unknown field "price"`},
		{"deux valeurs", "application/json", `{"item":"a","qty":1}{"item":"b","qty":2}`, 400, "body must contain a single JSON value"},
		{"trop gros", "application/json", `{"item":"` + strings.Repeat("x", 200) + `","qty":1}`, 413, "body exceeds 64 bytes"},
		{"trop gros après la valeur", "application/json", `{"item":"a","qty":1}` + strings.Repeat(" ", 100), 413, "body exceeds 64 bytes"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			req, _ := http.NewRequest("POST", url, strings.NewReader(c.body))
			if c.ctype != "" {
				req.Header.Set("Content-Type", c.ctype)
			}
			resp, err := http.DefaultClient.Do(req)
			if err != nil {
				t.Fatal(err)
			}
			defer resp.Body.Close()
			b, _ := io.ReadAll(resp.Body)
			if got := strings.TrimSpace(string(b)); resp.StatusCode != c.status || got != c.msg {
				t.Errorf("%d %q, want %d %q", resp.StatusCode, got, c.status, c.msg)
			}
		})
	}
}
