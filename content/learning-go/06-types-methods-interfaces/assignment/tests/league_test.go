package lab

import (
	"bytes"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"
)

var (
	_ Ranker       = (*League)(nil)
	_ Ranker       = Alphabetical(nil)
	_ fmt.Stringer = Team{}
)

func league() *League {
	return NewLeague(
		Team{Name: "Lions", Players: []string{"a", "b", "c"}},
		Team{Name: "Tigres", Players: []string{"d"}},
		Team{Name: "Aigles"},
		Team{Name: "Ours"},
	)
}

func TestTeamString(t *testing.T) {
	if got := fmt.Sprint(Team{Name: "Lions", Players: []string{"a", "b", "c"}}); got != "Lions (3 joueurs)" {
		t.Fatalf("Team affichée %q", got)
	}
}

func TestPoints(t *testing.T) {
	l := league()
	must(t, l.MatchResult("Lions", 2, "Tigres", 0))
	must(t, l.MatchResult("Aigles", 1, "Ours", 1))
	must(t, l.MatchResult("Ours", 0, "Lions", 3))
	want := map[string]int{"Lions": 6, "Tigres": 0, "Aigles": 1, "Ours": 1}
	for team, p := range want {
		if got := l.Points(team); got != p {
			t.Errorf("Points(%s) = %d, attendu %d", team, got, p)
		}
	}
}

func TestRankingTieBreakers(t *testing.T) {
	l := league()
	must(t, l.MatchResult("Lions", 1, "Tigres", 0))  // Lions +1
	must(t, l.MatchResult("Aigles", 4, "Ours", 0))   // Aigles +4
	must(t, l.MatchResult("Tigres", 2, "Ours", 2))   // nul
	// Aigles 3 pts (+4), Lions 3 pts (+1), Tigres 1 pt (-1), Ours 1 pt (-4)
	want := []string{"Aigles", "Lions", "Tigres", "Ours"}
	if got := l.Ranking(); !slices.Equal(got, want) {
		t.Fatalf("Ranking = %v, attendu %v", got, want)
	}
}

func TestRankingByNameWhenEqual(t *testing.T) {
	l := league()
	want := []string{"Aigles", "Lions", "Ours", "Tigres"}
	if got := l.Ranking(); !slices.Equal(got, want) {
		t.Fatalf("sans match : Ranking = %v, attendu %v (ordre alphabétique)", got, want)
	}
}

func TestRankingIsACopy(t *testing.T) {
	l := league()
	r := l.Ranking()
	r[0] = "Pirates"
	if l.Ranking()[0] == "Pirates" {
		t.Fatal("modifier la slice renvoyée ne doit pas changer le championnat")
	}
}

func TestInvalidMatches(t *testing.T) {
	l := league()
	cases := []struct {
		home, away string
		hs, as     int
		mention    string
	}{
		{"Lions", "Pirates", 1, 0, "Pirates"},
		{"Requins", "Lions", 1, 0, "Requins"},
		{"Lions", "Lions", 1, 0, "Lions"},
		{"Lions", "Tigres", -1, 0, "-1"},
	}
	for _, c := range cases {
		err := l.MatchResult(c.home, c.hs, c.away, c.as)
		if err == nil {
			t.Errorf("MatchResult(%s %d-%d %s) : erreur attendue", c.home, c.hs, c.as, c.away)
			continue
		}
		if !strings.Contains(err.Error(), c.mention) {
			t.Errorf("l'erreur %q doit citer %q", err, c.mention)
		}
	}
	for _, team := range []string{"Lions", "Tigres"} {
		if l.Points(team) != 0 {
			t.Errorf("un match refusé ne doit rien enregistrer (%s a %d points)", team, l.Points(team))
		}
	}
	if got := l.Ranking(); !slices.Equal(got, []string{"Aigles", "Lions", "Ours", "Tigres"}) {
		t.Errorf("classement modifié par un match refusé : %v", got)
	}
}

func TestAlphabetical(t *testing.T) {
	a := Alphabetical{{Name: "Ours"}, {Name: "Aigles"}, {Name: "Lions"}}
	if got := a.Ranking(); !slices.Equal(got, []string{"Aigles", "Lions", "Ours"}) {
		t.Fatalf("Alphabetical.Ranking = %v", got)
	}
	if a[0].Name != "Ours" {
		t.Fatal("Ranking ne doit pas réordonner les équipes de l'appelant")
	}
}

type fixedRanker []string

func (f fixedRanker) Ranking() []string { return f }

func TestRankPrinterAnyRanker(t *testing.T) {
	var buf bytes.Buffer
	if err := RankPrinter(fixedRanker{"Zèbres", "Ânes"}, &buf); err != nil {
		t.Fatal(err)
	}
	if buf.String() != "1. Zèbres\n2. Ânes\n" {
		t.Fatalf("écrit %q", buf.String())
	}
	buf.Reset()
	l := league()
	must(t, l.MatchResult("Ours", 2, "Lions", 0))
	if err := RankPrinter(l, &buf); err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(buf.String(), "1. Ours\n2. Aigles\n") {
		t.Fatalf("écrit %q", buf.String())
	}
}

type brokenWriter struct{}

func (brokenWriter) Write([]byte) (int, error) { return 0, errors.New("pipe cassé") }

func TestRankPrinterPropagatesErrors(t *testing.T) {
	if err := RankPrinter(fixedRanker{"A"}, brokenWriter{}); err == nil {
		t.Fatal("RankPrinter doit renvoyer l'erreur d'écriture")
	}
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}
