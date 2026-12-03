package lab

import (
	"errors"
	"time"
)

// ErrTooFrequent signale un intervalle inférieur à une seconde.
var ErrTooFrequent = errors.New("interval below 1s")

// ParseEvery lit un intervalle comme "90s", "1h30m" ou "1.5h".
func ParseEvery(s string) (time.Duration, error) {
	return 0, nil // TODO
}

// Backoff renvoie l'attente avant la tentative attempt.
func Backoff(attempt int, base, max time.Duration) time.Duration {
	return base // TODO
}

// NextRun renvoie la première exécution strictement après now.
func NextRun(now, start time.Time, every time.Duration) time.Time {
	return now.Add(every) // TODO
}

// AddMonths ajoute n mois à t.
func AddMonths(t time.Time, n int) time.Time {
	return t.AddDate(0, n, 0) // TODO : 31 janvier + 1 mois ne doit pas donner mars
}

// FormatIn affiche t dans le fuseau tz.
func FormatIn(t time.Time, tz string) (string, error) {
	return t.Format("2006-01-02 15:04 MST"), nil // TODO
}

// ParseLog lit l'horodatage des journaux d'un partenaire : "03/12/2026 14:05:00 +0100".
func ParseLog(s string) (time.Time, error) {
	return time.Parse("2006/01/02 15:04:05 -0700", s) // TODO
}
