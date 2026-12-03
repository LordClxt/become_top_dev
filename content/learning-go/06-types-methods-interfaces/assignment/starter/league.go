package lab

import "io"

// Team est une équipe du championnat.
type Team struct {
	Name    string
	Players []string
}

// String décrit l'équipe : "Lions (3 joueurs)".
func (t Team) String() string {
	return ""
}

// League est un championnat.
type League struct {
	// TODO : les champs dont tu as besoin
}

// NewLeague crée un championnat avec ces équipes.
func NewLeague(teams ...Team) *League {
	return &League{}
}

// MatchResult enregistre le score d'un match.
func (l *League) MatchResult(home string, homeScore int, away string, awayScore int) error {
	return nil
}

// Points renvoie les points d'une équipe.
func (l *League) Points(team string) int {
	return 0
}

// Ranking renvoie les équipes de la première à la dernière.
func (l *League) Ranking() []string {
	return nil
}

// Ranker est tout ce qui sait classer des équipes.
type Ranker interface {
	Ranking() []string
}

// Alphabetical classe les équipes par nom.
type Alphabetical []Team

// Ranking renvoie les noms par ordre alphabétique.
func (a Alphabetical) Ranking() []string {
	return nil
}

// RankPrinter écrit un classement, une ligne par équipe.
func RankPrinter(r Ranker, w io.Writer) error {
	return nil
}
