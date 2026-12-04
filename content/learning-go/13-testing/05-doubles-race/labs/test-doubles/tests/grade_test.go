package notify

import (
	"os"
	"strings"
	"testing"
)

var mutants = []mutant{
	{"le client envoie en PUT au lieu de POST", "webhook.go", "http.MethodPost", "http.MethodPut"},
	{"le client appelle /hooks/done", "webhook.go", `c.BaseURL+"/hooks/job-done"`, `c.BaseURL+"/hooks/done"`},
	{"le Content-Type devient text/plain", "webhook.go", `"Content-Type", "application/json"`, `"Content-Type", "text/plain"`},
	{"l'en-tête X-Relay-Job contient l'abonné", "webhook.go", `"X-Relay-Job", e.JobID`, `"X-Relay-Job", e.Subscriber`},
	{"le champ JSON job_id devient jobId", "webhook.go", "`json:\"job_id\"`", "`json:\"jobId\"`"},
	{"un 500 est pris pour un refus", "webhook.go", "resp.StatusCode >= 500", "resp.StatusCode >= 503"},
	{"un 400 est pris pour un succès", "webhook.go", "resp.StatusCode >= 400", "resp.StatusCode >= 404"},
	{"une erreur réseau n'est plus ErrUnavailable", "webhook.go", `return fmt.Errorf("%w: %v", ErrUnavailable, err)`, `return err`},
	{"un refus arrête tout", "service.go", "case errors.Is(err, ErrRejected):\n\t\t\tcontinue", "case errors.Is(err, ErrRejected):\n\t\t\treturn sent, err"},
	{"un webhook indisponible n'arrête rien, et le job est marqué", "service.go", "return sent, err\n\t\t}\n\t\tsent++", "continue\n\t\t}\n\t\tsent++"},
	{"le job n'est jamais marqué comme notifié", "service.go", "if err := s.Store.MarkNotified(ctx, jobID); err != nil {", "if err := error(nil); err != nil {"},
	{"l'erreur de MarkNotified est ignorée", "service.go", `return sent, fmt.Errorf("notify: mark: %w", err)`, `return sent, nil`},
	{"le statut envoyé devient finished", "service.go", `Status: "done"`, `Status: "finished"`},
	{"l'erreur du stockage est ignorée", "service.go", `return 0, fmt.Errorf("notify: subscribers: %w", err)`, `return 0, nil`},
	{"l'événement porte l'identifiant du job à la place de l'abonné", "service.go", "Subscriber: sub}", "Subscriber: jobID + sub[:0]}"},
	{"un abonné refusé est compté comme prévenu", "service.go", "case errors.Is(err, ErrRejected):\n\t\t\tcontinue", "case errors.Is(err, ErrRejected):\n\t\t\tsent++\n\t\t\tcontinue"},
}

func TestUsesHTTPTest(t *testing.T) {
	b, err := os.ReadFile("notify_test.go")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(b), "httptest.NewServer") {
		t.Error("teste WebhookClient contre un vrai serveur HTTP de test : httptest.NewServer")
	}
}

func TestMutants(t *testing.T) {
	checkSuite(t, []string{"webhook.go", "service.go"}, []string{"notify_test.go"}, mutants)
}
