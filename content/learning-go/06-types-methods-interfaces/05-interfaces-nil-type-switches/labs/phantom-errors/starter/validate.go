package lab

// Job est une demande d'exécution.
type Job struct {
	ID       string
	Priority int
}

// Validate vérifie un job avant sa mise en file.
func Validate(j Job) error {
	var verr *ValidationError
	switch {
	case j.ID == "":
		verr = &ValidationError{Field: "id", Reason: "required"}
	case j.Priority < 1 || j.Priority > 5:
		verr = &ValidationError{Field: "priority", Reason: "must be between 1 and 5"}
	}
	return verr
}
