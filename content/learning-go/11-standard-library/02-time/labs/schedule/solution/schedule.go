package lab

import (
	"errors"
	"fmt"
	"time"
	_ "time/tzdata" // la base des fuseaux horaires, embarquée : le binaire ne dépend pas du système
)

// ErrTooFrequent signale un intervalle inférieur à une seconde.
var ErrTooFrequent = errors.New("interval below 1s")

// ParseEvery lit un intervalle comme "90s", "1h30m" ou "1.5h". En dessous d'une seconde, elle
// renvoie une erreur qui enveloppe ErrTooFrequent.
func ParseEvery(s string) (time.Duration, error) {
	d, err := time.ParseDuration(s)
	if err != nil {
		return 0, err
	}
	if d < time.Second {
		return 0, fmt.Errorf("every %q: %w", s, ErrTooFrequent)
	}
	return d, nil
}

// Backoff renvoie l'attente avant la tentative attempt (à partir de 1) : base, puis 2×base,
// 4×base…, sans jamais dépasser max ni déborder.
func Backoff(attempt int, base, max time.Duration) time.Duration {
	d := base
	for i := 1; i < attempt; i++ {
		if d >= max/2 {
			return max
		}
		d *= 2
	}
	return min(d, max)
}

// NextRun renvoie la première exécution strictement après now, pour une tâche qui démarre à start
// et se répète toutes les every.
func NextRun(now, start time.Time, every time.Duration) time.Time {
	if now.Before(start) {
		return start
	}
	k := now.Sub(start)/every + 1
	return start.Add(k * every)
}

// AddMonths ajoute n mois à t, en ramenant le jour au dernier jour du mois s'il n'existe pas
// (31 janvier + 1 mois = 28 ou 29 février). L'heure et le fuseau sont conservés.
func AddMonths(t time.Time, n int) time.Time {
	y, m, d := t.Date()
	first := time.Date(y, m+time.Month(n), 1, t.Hour(), t.Minute(), t.Second(), t.Nanosecond(), t.Location())
	last := first.AddDate(0, 1, -1).Day()
	return first.AddDate(0, 0, min(d, last)-1)
}

// FormatIn affiche t dans le fuseau tz, au format "2006-01-02 15:04 MST".
func FormatIn(t time.Time, tz string) (string, error) {
	loc, err := time.LoadLocation(tz)
	if err != nil {
		return "", err
	}
	return t.In(loc).Format("2006-01-02 15:04 MST"), nil
}

// ParseLog lit l'horodatage des journaux d'un partenaire : "03/12/2026 14:05:00 +0100"
// (jour/mois/année).
func ParseLog(s string) (time.Time, error) {
	return time.Parse("02/01/2006 15:04:05 -0700", s)
}
