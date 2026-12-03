package lab

import (
	"cmp"
	"fmt"
	"io"
	"slices"
)

// Team est une équipe du championnat.
type Team struct {
	Name    string
	Players []string
}

// String décrit l'équipe : "Lions (3 joueurs)".
func (t Team) String() string {
	return fmt.Sprintf("%s (%d joueurs)", t.Name, len(t.Players))
}

type record struct {
	points       int
	goalsFor     int
	goalsAgainst int
}

// League est un championnat.
type League struct {
	teams   []string
	records map[string]*record
}

// NewLeague crée un championnat avec ces équipes.
func NewLeague(teams ...Team) *League {
	l := &League{records: make(map[string]*record, len(teams))}
	for _, t := range teams {
		l.teams = append(l.teams, t.Name)
		l.records[t.Name] = &record{}
	}
	return l
}

// MatchResult enregistre le score d'un match. En cas d'erreur, rien n'est enregistré.
func (l *League) MatchResult(home string, homeScore int, away string, awayScore int) error {
	h, ok := l.records[home]
	if !ok {
		return fmt.Errorf("équipe inconnue %q", home)
	}
	a, ok := l.records[away]
	if !ok {
		return fmt.Errorf("équipe inconnue %q", away)
	}
	if home == away {
		return fmt.Errorf("%q ne peut pas jouer contre elle-même", home)
	}
	if homeScore < 0 || awayScore < 0 {
		return fmt.Errorf("score négatif : %d-%d", homeScore, awayScore)
	}
	h.goalsFor += homeScore
	h.goalsAgainst += awayScore
	a.goalsFor += awayScore
	a.goalsAgainst += homeScore
	switch {
	case homeScore > awayScore:
		h.points += 3
	case homeScore < awayScore:
		a.points += 3
	default:
		h.points++
		a.points++
	}
	return nil
}

// Points renvoie les points d'une équipe (0 si inconnue).
func (l *League) Points(team string) int {
	if r, ok := l.records[team]; ok {
		return r.points
	}
	return 0
}

// Ranking renvoie les équipes de la première à la dernière, dans une nouvelle slice.
func (l *League) Ranking() []string {
	out := slices.Clone(l.teams)
	slices.SortFunc(out, func(x, y string) int {
		rx, ry := l.records[x], l.records[y]
		if c := cmp.Compare(ry.points, rx.points); c != 0 {
			return c
		}
		if c := cmp.Compare(ry.goalsFor-ry.goalsAgainst, rx.goalsFor-rx.goalsAgainst); c != 0 {
			return c
		}
		return cmp.Compare(x, y)
	})
	return out
}

// Ranker est tout ce qui sait classer des équipes.
type Ranker interface {
	Ranking() []string
}

// Alphabetical classe les équipes par nom.
type Alphabetical []Team

// Ranking renvoie les noms par ordre alphabétique.
func (a Alphabetical) Ranking() []string {
	names := make([]string, 0, len(a))
	for _, t := range a {
		names = append(names, t.Name)
	}
	slices.Sort(names)
	return names
}

// RankPrinter écrit un classement, une ligne par équipe.
func RankPrinter(r Ranker, w io.Writer) error {
	for i, name := range r.Ranking() {
		if _, err := fmt.Fprintf(w, "%d. %s\n", i+1, name); err != nil {
			return err
		}
	}
	return nil
}
