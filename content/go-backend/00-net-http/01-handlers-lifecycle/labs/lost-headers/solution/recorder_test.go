package orders

import (
	"net/http/httptest"
	"strings"
	"testing"
)

// rec.Result() fige la réponse telle que le client l'aurait reçue :
// un en-tête posé après WriteHeader n'y figure pas.
func TestCreateWithRecorder(t *testing.T) {
	s := NewStore()
	rec := httptest.NewRecorder()
	req := httptest.NewRequest("POST", "/orders", strings.NewReader(`{"item":"café","qty":2}`))
	s.Create(rec, req)
	res := rec.Result()
	if res.StatusCode != 201 {
		t.Fatalf("code = %d", res.StatusCode)
	}
	if got := res.Header.Get("Location"); got != "/orders/1" {
		t.Errorf("Location = %q", got)
	}
}
