package lab

import (
	"errors"
	"go/build"
	"io/fs"
	"slices"
	"strings"
	"testing"
)

func TestBanner(t *testing.T) {
	if got := Banner(); got != "Relay — aide" {
		t.Fatalf("Banner() = %q ; attendu \"Relay — aide\" (le contenu de banner.txt)", got)
	}
}

func TestTopics(t *testing.T) {
	got, err := Topics()
	if err != nil {
		t.Fatalf("Topics() : %v", err)
	}
	if want := []string{"intro", "jobs", "queues"}; !slices.Equal(got, want) {
		t.Fatalf("Topics() = %v ; attendu %v", got, want)
	}
}

func TestShow(t *testing.T) {
	got, err := Show("jobs")
	if err != nil {
		t.Fatalf("Show(\"jobs\") : %v", err)
	}
	if !strings.HasPrefix(got, "Un job a un identifiant") {
		t.Fatalf("Show(\"jobs\") = %q", got)
	}
	if _, err := Show("billing"); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("Show(\"billing\") : err = %v ; attendu une erreur fs.ErrNotExist", err)
	}
}

func TestOpenerPerPlatform(t *testing.T) {
	want := map[string]string{
		"linux":   "opener_unix.go",
		"freebsd": "opener_unix.go",
		"darwin":  "opener_darwin.go",
		"windows": "opener_windows.go",
	}
	for goos, file := range want {
		ctx := build.Default
		ctx.GOOS, ctx.GOARCH, ctx.CgoEnabled = goos, "amd64", false
		p, err := ctx.ImportDir(".", 0)
		if err != nil {
			t.Fatalf("GOOS=%s : %v", goos, err)
		}
		var openers []string
		for _, f := range p.GoFiles {
			if strings.HasPrefix(f, "opener_") {
				openers = append(openers, f)
			}
		}
		if !slices.Equal(openers, []string{file}) {
			t.Errorf("GOOS=%s compile %v ; attendu seulement %s (sinon OpenCommand est déclarée deux fois)", goos, openers, file)
		}
	}
}
