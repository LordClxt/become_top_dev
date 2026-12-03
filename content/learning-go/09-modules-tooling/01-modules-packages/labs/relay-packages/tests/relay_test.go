package lab_test

import (
	"errors"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"lab"
	"lab/jobs"
	textfmt "lab/text-format"
)

// exported renvoie les identifiants exportés de niveau package (hors méthodes) d'un répertoire.
func exported(t *testing.T, dir string) (string, []string) {
	t.Helper()
	pkgs, err := parser.ParseDir(token.NewFileSet(), dir, func(fi fs.FileInfo) bool {
		return !strings.HasSuffix(fi.Name(), "_test.go")
	}, 0)
	if err != nil {
		t.Fatal(err)
	}
	var name string
	var out []string
	for n, p := range pkgs {
		name = n
		for _, f := range p.Files {
			for _, d := range f.Decls {
				switch d := d.(type) {
				case *ast.FuncDecl:
					if d.Recv == nil && d.Name.IsExported() {
						out = append(out, d.Name.Name)
					}
				case *ast.GenDecl:
					for _, s := range d.Specs {
						switch s := s.(type) {
						case *ast.TypeSpec:
							if s.Name.IsExported() {
								out = append(out, s.Name.Name)
							}
						case *ast.ValueSpec:
							for _, n := range s.Names {
								if n.IsExported() {
									out = append(out, n.Name)
								}
							}
						}
					}
				}
			}
		}
	}
	slices.Sort(out)
	return name, out
}

func TestJobsPackage(t *testing.T) {
	j, err := jobs.New("j1", 2)
	if err != nil || j != (jobs.Job{ID: "j1", Priority: 2}) {
		t.Fatalf("jobs.New(j1, 2) = %+v, %v", j, err)
	}
	for _, c := range []struct {
		id string
		p  int
	}{{"", 2}, {"j2", 0}, {"j3", 6}} {
		if _, err := jobs.New(c.id, c.p); !errors.Is(err, jobs.ErrInvalid) {
			t.Errorf("jobs.New(%q, %d) : %v ; attendu une erreur qui enveloppe jobs.ErrInvalid", c.id, c.p, err)
		}
	}
	name, api := exported(t, "jobs")
	if name != "jobs" {
		t.Errorf("le répertoire jobs doit contenir le package jobs, pas %q", name)
	}
	if want := []string{"ErrInvalid", "Job", "New"}; !slices.Equal(api, want) {
		t.Errorf("API exportée de jobs : %v ; attendu exactement %v (les aides restent non exportées, sans bégaiement)", api, want)
	}
}

func TestTextFormatPackage(t *testing.T) {
	if got := textfmt.Job(jobs.Job{ID: "j1", Priority: 2}); got != "j1 [P2]" {
		t.Fatalf("textfmt.Job = %q ; attendu \"j1 [P2]\"", got)
	}
	name, api := exported(t, "text-format")
	if name != "textfmt" || !slices.Equal(api, []string{"Job"}) {
		t.Errorf("text-format : package %q, API %v ; attendu package textfmt, API [Job]", name, api)
	}
}

func TestRootUsesPackages(t *testing.T) {
	a, _ := jobs.New("j1", 2)
	b, _ := jobs.New("j2", 5)
	if got := lab.Summary([]jobs.Job{a, b}); got != "2 jobs: j1 [P2], j2 [P5]" {
		t.Fatalf("Summary = %q", got)
	}
	if _, api := exported(t, "."); !slices.Equal(api, []string{"Summary"}) {
		t.Errorf("le package racine exporte %v ; attendu seulement [Summary] (le reste a déménagé)", api)
	}
}

func TestNoGrabBagPackages(t *testing.T) {
	filepath.WalkDir(".", func(path string, d fs.DirEntry, err error) error {
		if d != nil && d.IsDir() {
			switch strings.ToLower(d.Name()) {
			case "util", "utils", "common", "helpers", "misc":
				t.Errorf("répertoire %s : un package doit dire ce qu'il fournit", path)
			}
		}
		return nil
	})
	if _, err := os.Stat("go.mod"); err != nil {
		t.Fatal("go.mod manquant")
	}
}
