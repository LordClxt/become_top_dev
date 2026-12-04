package relay

import "testing"

var impl = []string{"job.go", "api.go", "memqueue.go"}

func TestM1(t *testing.T) {
	checkSuite(t, impl, []string{"job_test.go"}, []mutant{
		{"une sorte de job quelconque est acceptée", "job.go", "if j.Kind == k {", `if j.Kind == k || j.Kind != "" {`},
		{"la sorte webhook disparaît", "job.go", `"email", "resize", "webhook"`, `"email", "resize"`},
		{"un payload de MaxPayload octets est refusé", "job.go", "len(j.Payload) > MaxPayload", "len(j.Payload) >= MaxPayload"},
		{"un payload de MaxPayload+1 octets est accepté", "job.go", "len(j.Payload) > MaxPayload", "len(j.Payload) > MaxPayload+1"},
		{"la priorité -1 est acceptée", "job.go", "j.Priority < 0 ||", "j.Priority < -1 ||"},
		{"la priorité 10 est acceptée", "job.go", "j.Priority > 9", "j.Priority > 10"},
		{"ErrKind n'est plus enveloppée (%v au lieu de %w)", "job.go", `fmt.Errorf("%w: %q", ErrKind, j.Kind)`, `fmt.Errorf("%v: %q", ErrKind, j.Kind)`},
		{"Backoff(0) attend 100 ms", "job.go", "if attempt < 1 {", "if attempt < 0 {"},
		{"Backoff triple au lieu de doubler", "job.go", "d *= 2", "d *= 3"},
		{"Backoff part de 200 ms", "job.go", "d := 100 * time.Millisecond", "d := 200 * time.Millisecond"},
		{"le plafond de Backoff passe à 20 s", "job.go", "if d >= 10*time.Second {\n\t\t\treturn 10 * time.Second", "if d >= 20*time.Second {\n\t\t\treturn 20 * time.Second"},
	})
}

func TestM2(t *testing.T) {
	checkSuite(t, impl, []string{"api_test.go"}, []mutant{
		{"un JSON illisible donne 422", "api.go", `http.Error(w, "invalid JSON", http.StatusBadRequest)`, `http.Error(w, "invalid JSON", http.StatusUnprocessableEntity)`},
		{"les jobs ne sont plus validés", "api.go", "if err := Validate(j); err != nil {", "if err := error(nil); err != nil {"},
		{"une file pleine donne 500", "api.go", "case errors.Is(err, ErrFull):\n\t\thttp.Error(w, err.Error(), http.StatusServiceUnavailable)", "case errors.Is(err, ErrFull):\n\t\thttp.Error(w, err.Error(), http.StatusInternalServerError)"},
		{"une panne de la file donne 502", "api.go", "http.Error(w, \"internal error\", http.StatusInternalServerError)\n\t\treturn\n\t}\n\twriteJSON(w, http.StatusCreated", "http.Error(w, \"internal error\", http.StatusBadGateway)\n\t\treturn\n\t}\n\twriteJSON(w, http.StatusCreated"},
		{"la création répond 200 au lieu de 201", "api.go", "writeJSON(w, http.StatusCreated", "writeJSON(w, http.StatusOK"},
		{"la réponse appelle le champ job_id", "api.go", `map[string]string{"id": id}`, `map[string]string{"job_id": id}`},
		{"le payload et la priorité sont perdus avant la mise en file", "api.go", "a.Queue.Enqueue(r.Context(), j)", "a.Queue.Enqueue(r.Context(), Job{Kind: j.Kind})"},
		{"un job absent donne 400", "api.go", "http.Error(w, err.Error(), http.StatusNotFound)", "http.Error(w, err.Error(), http.StatusBadRequest)"},
		{"GET cherche un autre identifiant", "api.go", `a.Queue.Get(r.Context(), r.PathValue("id"))`, `a.Queue.Get(r.Context(), "job-"+r.PathValue("id"))`},
		{"la lecture d'un job répond 201", "api.go", "writeJSON(w, http.StatusOK, j)", "writeJSON(w, http.StatusCreated, j)"},
		{"le Content-Type devient text/plain", "api.go", `"application/json"`, `"text/plain"`},
	})
}

func TestM3(t *testing.T) {
	checkSuite(t, impl, []string{"memqueue_test.go"}, []mutant{
		{"la file accepte un job de plus que sa capacité", "memqueue.go", "len(q.order) >= q.cap", "len(q.order) > q.cap"},
		{"Take ne libère pas de place dans la file", "memqueue.go", "len(q.order) >= q.cap", "len(q.jobs) >= q.cap"},
		{"les identifiants commencent à job-0", "memqueue.go", `"job-" + strconv.Itoa(q.next)`, `"job-" + strconv.Itoa(q.next-1)`},
		{"à priorité égale, le plus récent passe d'abord", "memqueue.go", "q.jobs[id].Priority > q.jobs[q.order[best]].Priority", "q.jobs[id].Priority >= q.jobs[q.order[best]].Priority"},
		{"la plus basse priorité passe d'abord", "memqueue.go", "q.jobs[id].Priority > q.jobs[q.order[best]].Priority", "q.jobs[id].Priority < q.jobs[q.order[best]].Priority"},
		{"Take ne retire pas le job", "memqueue.go", "q.order = append(q.order[:best], q.order[best+1:]...)", "_ = best"},
		{"Get ne trouve plus rien", "memqueue.go", "j, ok := q.jobs[id]", `j, ok := q.jobs[id+" "]`},
		{"Enqueue ne prend plus le verrou (course)", "memqueue.go", "func (q *MemQueue) Enqueue(ctx context.Context, j Job) (string, error) {\n\tq.mu.Lock()\n\tdefer q.mu.Unlock()", "func (q *MemQueue) Enqueue(ctx context.Context, j Job) (string, error) {"},
		{"Len ne prend plus le verrou (course)", "memqueue.go", "func (q *MemQueue) Len() int {\n\tq.mu.Lock()\n\tdefer q.mu.Unlock()", "func (q *MemQueue) Len() int {"},
	}, "-race")
}
