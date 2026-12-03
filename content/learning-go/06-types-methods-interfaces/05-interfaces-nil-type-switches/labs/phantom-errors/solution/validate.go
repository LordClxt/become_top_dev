package lab

// Job est une demande d'exécution.
type Job struct {
	ID       string
	Priority int
}

// Validate vérifie un job avant sa mise en file.
// Elle renvoie nil littéralement quand le job est valide : jamais un *ValidationError nil.
func Validate(j Job) error {
	switch {
	case j.ID == "":
		return &ValidationError{Field: "id", Reason: "required"}
	case j.Priority < 1 || j.Priority > 5:
		return &ValidationError{Field: "priority", Reason: "must be between 1 and 5"}
	}
	return nil
}
