package lab

// Level est le niveau d'un message de log.
type Level int

const (
	LevelDebug Level = iota
	LevelInfo
	LevelWarn
	LevelError
	LevelUnknown
)

// String renvoie le nom du niveau.
func (l Level) String() string {
	return ""
}

// ParseLevel lit un niveau écrit en toutes lettres.
func ParseLevel(s string) (Level, error) {
	return LevelDebug, nil
}

// Enabled dit si un message de niveau l passe le seuil min.
func (l Level) Enabled(min Level) bool {
	return l >= min
}

// Perm est un ensemble de permissions combinables.
type Perm uint8

const (
	PermRead Perm = iota
	PermWrite
	PermAdmin
)

// Has dit si p contient toutes les permissions de q.
func (p Perm) Has(q Perm) bool {
	return false
}

// String liste les permissions de p.
func (p Perm) String() string {
	return ""
}
