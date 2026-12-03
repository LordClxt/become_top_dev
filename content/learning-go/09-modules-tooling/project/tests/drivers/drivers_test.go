package drivers

import (
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"

	"lab/config"
)

func TestM2Registry(t *testing.T) {
	var r Registry // la valeur zéro doit être utilisable
	f := func(config.Config) (Driver, error) { return &Memory{}, nil }
	if err := r.Register("b", f); err != nil {
		t.Fatal(err)
	}
	if err := r.Register("a", f); err != nil {
		t.Fatal(err)
	}
	err := r.Register("a", f)
	if !errors.Is(err, ErrDuplicate) || err.Error() != "a: driver already registered" {
		t.Fatalf("doublon : err = %v ; attendu \"a: driver already registered\" qui enveloppe ErrDuplicate", err)
	}
	if got := r.Names(); !slices.Equal(got, []string{"a", "b"}) {
		t.Fatalf("Names() = %v", got)
	}
}

func TestM2Open(t *testing.T) {
	r := Builtin()
	d, err := r.Open("memory", config.Config{})
	if err != nil || d.Name() != "memory" {
		t.Fatalf("Open(memory) = %v, %v", d, err)
	}
	_, err = r.Open("redis", config.Config{})
	if !errors.Is(err, ErrUnknown) || !strings.Contains(err.Error(), `"redis" (available: log, memory)`) {
		t.Fatalf("Open(redis) : err = %v ; attendu ErrUnknown et la liste des drivers", err)
	}
}

func TestM2Independent(t *testing.T) {
	a, b := Builtin(), Builtin()
	if err := a.Register("redis", func(config.Config) (Driver, error) { return nil, nil }); err != nil {
		t.Fatal(err)
	}
	if slices.Contains(b.Names(), "redis") {
		t.Fatal("deux registres partagent leurs drivers : pas d'état global")
	}
}

func TestM2Concurrent(t *testing.T) {
	r := Builtin()
	var wg sync.WaitGroup
	for i := range 50 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			r.Register(fmt.Sprint("d", i), func(config.Config) (Driver, error) { return &Memory{}, nil })
			r.Names()
		}()
	}
	wg.Wait()
	if n := len(r.Names()); n != 52 {
		t.Fatalf("%d drivers après 50 Register concurrents ; attendu 52", n)
	}
}

func TestM2NoInit(t *testing.T) {
	err := filepath.WalkDir("..", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(p, ".go") || strings.HasSuffix(p, "_test.go") {
			return err
		}
		f, err := parser.ParseFile(token.NewFileSet(), p, nil, 0)
		if err != nil {
			return err
		}
		for _, decl := range f.Decls {
			if fd, ok := decl.(*ast.FuncDecl); ok && fd.Recv == nil && fd.Name.Name == "init" {
				t.Errorf("%s déclare une fonction init : construis le registre explicitement", p)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
