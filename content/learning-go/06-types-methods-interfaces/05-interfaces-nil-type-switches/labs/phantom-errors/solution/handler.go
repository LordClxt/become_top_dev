package lab

import "log"

// Result est la réponse renvoyée au client.
type Result struct {
	Status  int
	Retry   bool
	Message string
}

// Handle valide puis met en file un job.
func Handle(q *Queue, j Job) Result {
	if err := Validate(j); err != nil {
		log.Printf("rejected: %v", err)
		return classify(err)
	}
	if err := q.Enqueue(j); err != nil {
		return classify(err)
	}
	return Result{Status: 202, Message: "queued"}
}

func classify(err error) Result {
	if err == ErrQueueFull {
		return Result{Status: 503, Retry: true, Message: "queue full"}
	}
	switch e := err.(type) {
	case *ValidationError: // le cas précis avant le cas général
		return Result{Status: 422, Message: e.Error()}
	case error:
		return Result{Status: 500, Message: "internal error"}
	}
	return Result{Status: 500, Message: "internal error"}
}
