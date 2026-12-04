package calc

import (
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

func TestCalc(t *testing.T) {
	tests := []struct {
		name string
		in   Input
		want int
		err  error
	}{
		{"add", Input{"+", 2, 3}, 5, nil},
		{"subtract", Input{"-", 2, 5}, -3, nil},
		{"multiply", Input{"*", 6, 7}, 42, nil},
		{"divide", Input{"/", 7, 2}, 3, nil},
		{"divide by zero", Input{"/", 7, 0}, 0, ErrDivByZero},
		{"unknown operator", Input{"%", 7, 2}, 0, ErrUnknownOp},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Calc(tt.in)
			if got != tt.want || !errors.Is(err, tt.err) || (tt.err == nil && err != nil) {
				t.Errorf("Calc(%+v) = %d, %v ; want %d, %v", tt.in, got, err, tt.want, tt.err)
			}
		})
	}
}

func TestParse(t *testing.T) {
	tests := []struct {
		name string
		data string
		want Input
		err  error
	}{
		{"simple", "*\n6\n7\n", Input{"*", 6, 7}, nil},
		{"spaces and no final newline", " + \n 1 \n-2", Input{"+", 1, -2}, nil},
		{"too few lines", "+\n1", Input{}, ErrSyntax},
		{"too many lines", "+\n1\n2\n3", Input{}, ErrSyntax},
		{"empty", "", Input{}, ErrSyntax},
		{"bad first number", "+\nx\n2", Input{}, ErrSyntax},
		{"bad second number", "+\n1\ny", Input{}, ErrSyntax},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Parse([]byte(tt.data))
			if got != tt.want || !errors.Is(err, tt.err) || (tt.err == nil && err != nil) {
				t.Errorf("Parse(%q) = %+v, %v ; want %+v, %v", tt.data, got, err, tt.want, tt.err)
			}
		})
	}
}

func do(t *testing.T, s *Server, method, path, body string) (int, string) {
	t.Helper()
	rec := httptest.NewRecorder()
	s.ServeHTTP(rec, httptest.NewRequest(method, path, strings.NewReader(body)))
	b, err := io.ReadAll(rec.Body)
	if err != nil {
		t.Fatal(err)
	}
	return rec.Code, string(b)
}

func TestServer(t *testing.T) {
	s := NewServer()
	tests := []struct {
		method, path, body string
		code               int
		want               string
	}{
		{http.MethodPost, "/calc", "*\n6\n7\n", http.StatusOK, "42\n"},
		{http.MethodPost, "/calc", "/\n1\n0\n", http.StatusBadRequest, "calc: division by zero\n"},
		{http.MethodPost, "/calc", "+\n1\n", http.StatusBadRequest, "calc: syntax error: want 3 lines, got 2\n"},
		{http.MethodGet, "/calc", "", http.StatusMethodNotAllowed, "method not allowed\n"},
		{http.MethodPost, "/calc", "+\n1\n2", http.StatusOK, "3\n"},
		{http.MethodGet, "/stats", "", http.StatusOK, `{"*":1,"+":1}`},
		{http.MethodGet, "/nope", "", http.StatusNotFound, "404 page not found\n"},
	}
	for _, tt := range tests {
		code, body := do(t, s, tt.method, tt.path, tt.body)
		if code != tt.code || body != tt.want {
			t.Errorf("%s %s %q = %d %q ; want %d %q", tt.method, tt.path, tt.body, code, body, tt.code, tt.want)
		}
	}
}

func TestServerConcurrent(t *testing.T) {
	s := NewServer()
	var wg sync.WaitGroup
	for range 8 {
		wg.Go(func() {
			for range 50 {
				do(t, s, http.MethodPost, "/calc", "+\n1\n1")
				do(t, s, http.MethodGet, "/stats", "")
			}
		})
	}
	wg.Wait()
	if _, body := do(t, s, http.MethodGet, "/stats", ""); body != `{"+":400}` {
		t.Errorf("stats = %s", body)
	}
}
