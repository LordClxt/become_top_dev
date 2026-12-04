package calc

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"sync"
)

var (
	ErrDivByZero = errors.New("calc: division by zero")
	ErrUnknownOp = errors.New("calc: unknown operator")
)

// Calc calcule l'opération.
func Calc(in Input) (int, error) {
	switch in.Op {
	case "+":
		return in.A + in.B, nil
	case "-":
		return in.A - in.B, nil
	case "*":
		return in.A * in.B, nil
	case "/":
		if in.B == 0 {
			return 0, ErrDivByZero
		}
		return in.A / in.B, nil
	}
	return 0, fmt.Errorf("%w: %q", ErrUnknownOp, in.Op)
}

// Server sert POST /calc et GET /stats. Il est sûr pour un usage concurrent.
type Server struct {
	mu    sync.Mutex
	stats map[string]int
}

// NewServer renvoie un serveur sans statistiques.
func NewServer() *Server {
	return &Server{stats: map[string]int{}}
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	switch r.URL.Path {
	case "/calc":
		s.calc(w, r)
	case "/stats":
		s.mu.Lock()
		body, err := json.Marshal(s.stats)
		s.mu.Unlock()
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write(body)
	default:
		http.NotFound(w, r)
	}
}

// calc répond 200 avec le résultat suivi d'un saut de ligne, 400 avec le
// message d'erreur pour une entrée invalide, 405 pour une autre méthode que POST.
// Seules les opérations réussies sont comptées.
func (s *Server) calc(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	data, err := io.ReadAll(io.LimitReader(r.Body, 1<<10))
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	in, err := Parse(data)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	result, err := Calc(in)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	s.mu.Lock()
	s.stats[in.Op]++
	s.mu.Unlock()
	fmt.Fprintln(w, result)
}
