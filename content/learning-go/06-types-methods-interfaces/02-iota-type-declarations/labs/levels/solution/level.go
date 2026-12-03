package lab

import (
	"fmt"
	"strings"
)

// Level est le niveau d'un message de log.
type Level int

const (
	LevelUnknown Level = iota // valeur zéro : niveau non renseigné
	LevelDebug
	LevelInfo
	LevelWarn
	LevelError
)

// String renvoie le nom du niveau.
func (l Level) String() string {
	switch l {
	case LevelUnknown:
		return "unknown"
	case LevelDebug:
		return "debug"
	case LevelInfo:
		return "info"
	case LevelWarn:
		return "warn"
	case LevelError:
		return "error"
	}
	return fmt.Sprintf("Level(%d)", int(l))
}

// ParseLevel lit un niveau écrit en toutes lettres.
func ParseLevel(s string) (Level, error) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "debug":
		return LevelDebug, nil
	case "info":
		return LevelInfo, nil
	case "warn":
		return LevelWarn, nil
	case "error":
		return LevelError, nil
	}
	return LevelUnknown, fmt.Errorf("unknown log level %q", s)
}

// Enabled dit si un message de niveau l passe le seuil min.
func (l Level) Enabled(min Level) bool {
	return l != LevelUnknown && min != LevelUnknown && l >= min
}

// Perm est un ensemble de permissions combinables.
type Perm uint8

const (
	PermRead Perm = 1 << iota
	PermWrite
	PermAdmin
)

var permNames = []struct {
	perm Perm
	name string
}{{PermRead, "read"}, {PermWrite, "write"}, {PermAdmin, "admin"}}

// Has dit si p contient toutes les permissions de q.
func (p Perm) Has(q Perm) bool {
	return p&q == q
}

// String liste les permissions de p.
func (p Perm) String() string {
	var names []string
	for _, pn := range permNames {
		if p.Has(pn.perm) {
			names = append(names, pn.name)
		}
	}
	if len(names) == 0 {
		return "none"
	}
	return strings.Join(names, "|")
}
