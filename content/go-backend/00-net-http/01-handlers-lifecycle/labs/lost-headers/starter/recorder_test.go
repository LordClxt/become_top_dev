package orders

import (
	"net/http/httptest"
	"strings"
	"testing"
)

// Ce test passe. Pourtant, en production, le client ne reçoit pas Location.
// Pourquoi ? Compare rec.Header() et rec.Result().Header.
func TestCreateWithRecorder(t *testing.T) {
	s := NewStore()
	rec := httptest.NewRecorder()
	req := httptest.NewRequest("POST", "/orders", strings.NewReader(`{"item":"café","qty":2}`))
	s.Create(rec, req)
	if rec.Code != 201 {
		t.Fatalf("code = %d", rec.Code)
	}
	if got := rec.Header().Get("Location"); got != "/orders/1" {
		t.Errorf("Location = %q", got)
	}
}
