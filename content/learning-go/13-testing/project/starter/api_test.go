package relay

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// Étape 2 : protège l'API, avec un stub de Queue.
func TestCreateInvalidJSON(t *testing.T) {
	rec := httptest.NewRecorder()
	API{}.Handler().ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/jobs", strings.NewReader("{")))
	if rec.Code != http.StatusBadRequest {
		t.Errorf("code = %d, want 400", rec.Code)
	}
}
