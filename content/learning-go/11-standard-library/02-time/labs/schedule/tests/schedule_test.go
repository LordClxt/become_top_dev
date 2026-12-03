package lab

import (
	"errors"
	"strings"
	"testing"
	"time"
)

func TestParseEvery(t *testing.T) {
	for in, want := range map[string]time.Duration{"90s": 90 * time.Second, "1h30m": 90 * time.Minute, "1.5h": 90 * time.Minute, "1s": time.Second} {
		if got, err := ParseEvery(in); err != nil || got != want {
			t.Errorf("ParseEvery(%q) = %v, %v ; attendu %v", in, got, err, want)
		}
	}
	_, err := ParseEvery("500ms")
	if !errors.Is(err, ErrTooFrequent) || !strings.Contains(err.Error(), `"500ms"`) {
		t.Errorf("ParseEvery(500ms) : err = %v ; attendu ErrTooFrequent avec la valeur citée", err)
	}
	if _, err := ParseEvery("-5m"); !errors.Is(err, ErrTooFrequent) {
		t.Errorf("ParseEvery(-5m) : err = %v", err)
	}
	if _, err := ParseEvery("5 minutes"); err == nil || errors.Is(err, ErrTooFrequent) {
		t.Errorf("ParseEvery(\"5 minutes\") : err = %v ; attendu l'erreur de time.ParseDuration", err)
	}
}

func TestBackoff(t *testing.T) {
	base, max := 100*time.Millisecond, 5*time.Second
	want := []time.Duration{100 * time.Millisecond, 200 * time.Millisecond, 400 * time.Millisecond, 800 * time.Millisecond, 1600 * time.Millisecond, 3200 * time.Millisecond, 5 * time.Second, 5 * time.Second}
	for i, w := range want {
		if got := Backoff(i+1, base, max); got != w {
			t.Errorf("Backoff(%d) = %v ; attendu %v", i+1, got, w)
		}
	}
	if got := Backoff(200, time.Second, time.Hour); got != time.Hour {
		t.Errorf("Backoff(200) = %v ; attendu 1h (2^199 secondes déborde un int64)", got)
	}
	if got := Backoff(0, time.Second, time.Hour); got != time.Second {
		t.Errorf("Backoff(0) = %v ; attendu base", got)
	}
}

func TestNextRun(t *testing.T) {
	start := time.Date(2026, 12, 3, 9, 0, 0, 0, time.UTC)
	every := 15 * time.Minute
	cases := map[time.Time]time.Time{
		start.Add(-time.Hour):                 start,
		start:                                 start.Add(15 * time.Minute),
		start.Add(14 * time.Minute):           start.Add(15 * time.Minute),
		start.Add(15 * time.Minute):           start.Add(30 * time.Minute),
		start.Add(26*time.Hour + time.Second): start.Add(26*time.Hour + 15*time.Minute),
	}
	for now, want := range cases {
		if got := NextRun(now, start, every); !got.Equal(want) {
			t.Errorf("NextRun(%v) = %v ; attendu %v", now.Format(time.TimeOnly), got, want)
		}
	}
}

func TestAddMonths(t *testing.T) {
	paris, _ := time.LoadLocation("Europe/Paris")
	cases := []struct {
		in   time.Time
		n    int
		want string
	}{
		{time.Date(2026, 1, 31, 10, 30, 0, 0, time.UTC), 1, "2026-02-28 10:30"},
		{time.Date(2028, 1, 31, 10, 30, 0, 0, time.UTC), 1, "2028-02-29 10:30"},
		{time.Date(2026, 3, 31, 8, 0, 0, 0, time.UTC), -1, "2026-02-28 08:00"},
		{time.Date(2026, 10, 15, 8, 0, 0, 0, time.UTC), 3, "2027-01-15 08:00"},
		{time.Date(2026, 8, 31, 23, 0, 0, 0, paris), 1, "2026-09-30 23:00"},
	}
	for _, c := range cases {
		got := AddMonths(c.in, c.n)
		if got.Format("2006-01-02 15:04") != c.want || got.Location() != c.in.Location() {
			t.Errorf("AddMonths(%v, %d) = %v ; attendu %s dans le même fuseau", c.in, c.n, got, c.want)
		}
	}
}

func TestFormatIn(t *testing.T) {
	ts := time.Date(2026, 12, 3, 13, 0, 0, 0, time.UTC)
	for tz, want := range map[string]string{"Europe/Paris": "2026-12-03 14:00 CET", "America/New_York": "2026-12-03 08:00 EST", "Asia/Tokyo": "2026-12-03 22:00 JST"} {
		if got, err := FormatIn(ts, tz); err != nil || got != want {
			t.Errorf("FormatIn(%s) = %q, %v ; attendu %q", tz, got, err, want)
		}
	}
	if _, err := FormatIn(ts, "Mars/Olympus"); err == nil {
		t.Error("fuseau inconnu : une erreur est attendue")
	}
}

func TestParseLog(t *testing.T) {
	got, err := ParseLog("03/12/2026 14:05:00 +0100")
	want := time.Date(2026, 12, 3, 13, 5, 0, 0, time.UTC)
	if err != nil || !got.Equal(want) {
		t.Fatalf("ParseLog = %v, %v ; attendu le même instant que %v", got, err, want)
	}
	if got == want {
		t.Log("(== compare aussi le fuseau : utilise Equal)")
	}
	if _, err := ParseLog("12/31/2026 14:05:00 +0100"); err == nil {
		t.Error("31e mois : une erreur est attendue (format jour/mois)")
	}
}
