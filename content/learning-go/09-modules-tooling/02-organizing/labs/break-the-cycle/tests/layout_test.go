package lab_test

import (
	"errors"
	"go/ast"
	"go/doc"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"

	"lab/jobs"
	"lab/queue"
)

func TestQueueWorks(t *testing.T) {
	q := queue.New()
	if err := q.Push(jobs.Job{ID: "j1", Priority: 2}); err != nil {
		t.Fatal(err)
	}
	if err := q.Push(jobs.Job{ID: "j2", Priority: 9}); !errors.Is(err, jobs.ErrInvalid) {
		t.Fatalf("Push d'un job invalide : %v ; attendu jobs.ErrInvalid", err)
	}
	q.Push(jobs.Job{ID: "j3", Priority: 5})
	if got := q.Snapshot(); !slices.Equal(got, []string{"j1|2", "j3|5"}) {
		t.Fatalf("Snapshot = %v", got)
	}
	if j, ok := q.Pop(); !ok || j.ID != "j1" || q.Len() != 1 {
		t.Fatalf("Pop = %+v, %v (Len %d)", j, ok, q.Len())
	}
}

func imports(t *testing.T, dir string) []string {
	t.Helper()
	pkgs, err := parser.ParseDir(token.NewFileSet(), dir, nil, parser.ImportsOnly)
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, p := range pkgs {
		for _, f := range p.Files {
			for _, imp := range f.Imports {
				s, _ := strconv.Unquote(imp.Path.Value)
				out = append(out, s)
			}
		}
	}
	return out
}

func TestNoCycle(t *testing.T) {
	if slices.Contains(imports(t, "jobs"), "lab/queue") {
		t.Fatal("jobs importe encore lab/queue : c'est ce qui crée le cycle")
	}
}

func TestCodecStaysInternal(t *testing.T) {
	for _, imp := range imports(t, "jobs") {
		if strings.HasPrefix(imp, "lab/queue") {
			t.Errorf("jobs importe %s : jobs ne doit dépendre de rien dans queue", imp)
		}
	}
	if !slices.Contains(imports(t, "queue"), "lab/queue/internal/codec") {
		t.Error("queue doit continuer à utiliser lab/queue/internal/codec pour Snapshot")
	}
	if _, err := os.Stat("queue/internal/codec/codec.go"); err != nil {
		t.Error("le codec doit rester dans queue/internal/codec")
	}
	if got := (jobs.Job{ID: "j1", Priority: 2}).String(); got != "j1 (P2)" {
		t.Errorf("Job.String() = %q ; attendu \"j1 (P2)\"", got)
	}
	var methods []string
	pkgs, _ := parser.ParseDir(token.NewFileSet(), "jobs", nil, 0)
	for _, p := range pkgs {
		for _, f := range p.Files {
			for _, d := range f.Decls {
				if fd, ok := d.(*ast.FuncDecl); ok && fd.Recv != nil && fd.Name.IsExported() {
					methods = append(methods, fd.Name.Name)
				}
			}
		}
	}
	slices.Sort(methods)
	if !slices.Equal(methods, []string{"String", "Validate"}) {
		t.Errorf("méthodes exportées de Job : %v ; attendu [String Validate] (Submit déménage côté queue)", methods)
	}
}

func checkDocs(t *testing.T, dir, name string) {
	t.Helper()
	fset := token.NewFileSet()
	pkgs, err := parser.ParseDir(fset, dir, func(fi fs.FileInfo) bool { return !strings.HasSuffix(fi.Name(), "_test.go") }, parser.ParseComments)
	if err != nil {
		t.Fatal(err)
	}
	var files []*ast.File
	for _, p := range pkgs {
		for _, f := range p.Files {
			files = append(files, f)
		}
	}
	p, err := doc.NewFromFiles(fset, files, "lab/"+dir)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(p.Doc, "Package "+name+" ") {
		t.Errorf("%s : le commentaire du package doit commencer par \"Package %s \" (obtenu %q)", dir, name, p.Doc)
	}
	check := func(what, ident, text string) {
		if !strings.HasPrefix(text, ident+" ") {
			t.Errorf("%s : %s %s n'a pas de commentaire qui commence par son nom (obtenu %q)", dir, what, ident, text)
		}
	}
	for _, v := range p.Vars {
		for _, n := range v.Names {
			check("la variable", n, v.Doc)
		}
	}
	for _, f := range p.Funcs {
		check("la fonction", f.Name, f.Doc)
	}
	for _, ty := range p.Types {
		check("le type", ty.Name, ty.Doc)
		for _, f := range ty.Funcs {
			check("la fonction", f.Name, f.Doc)
		}
		for _, m := range ty.Methods {
			check("la méthode", m.Name, m.Doc)
		}
	}
}

func TestDocComments(t *testing.T) {
	checkDocs(t, "jobs", "jobs")
	checkDocs(t, "queue", "queue")
}
