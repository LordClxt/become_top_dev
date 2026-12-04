## Hint 1
Le stub d'envoi, et un stub qui enregistre ce qu'il reçoit :
```go
type SenderStub struct {
	send func(ctx context.Context, e Event) error
}

func (s SenderStub) Send(ctx context.Context, e Event) error { return s.send(ctx, e) }

var events []Event
sender := SenderStub{send: func(_ context.Context, e Event) error {
	events = append(events, e)
	return errs[e.Subscriber] // nil pour un abonné absent de la map
}}
```

## Hint 2
Un serveur de test par cas :
```go
srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost || r.URL.Path != "/hooks/job-done" {
		t.Errorf("request = %s %s", r.Method, r.URL.Path)
	}
	w.WriteHeader(status)
}))
defer srv.Close()
c := WebhookClient{BaseURL: srv.URL, HTTP: srv.Client()}
```
`t.Errorf` peut être appelé depuis la goroutine du serveur ; `t.Fatal`, non.

## Hint 3
Les mutants de bornes : un 500 doit être `ErrUnavailable` (le mutant le prend pour un refus à partir de 503), un 400 doit être `ErrRejected` (le mutant le prend pour un succès jusqu'à 403). Pour « un abonné refusé compté comme prévenu », vérifie le nombre renvoyé quand un abonné refuse.
