package lab

import (
	"go/ast"
	"go/doc"
	"go/parser"
	"go/token"
	"os"
	"runtime/debug"
	"slices"
	"strconv"
	"strings"
	"testing"

	addv1 "example.com/add"
	"example.com/add/v2"
)

type Celsius float32

func TestV1Unchanged(t *testing.T) {
	var f func(int, int) int = addv1.Add // la signature de la v1 ne doit pas changer
	if f(2, 3) != 5 {
		t.Fatal("v1 : Add(2, 3) != 5")
	}
}

func TestV2Generic(t *testing.T) {
	if got := add.Add(1.5, 2.25); got != 3.75 {
		t.Errorf("Add(1.5, 2.25) = %v", got)
	}
	if got := add.Add(Celsius(20), 1.5); got != 21.5 {
		t.Errorf("Add(Celsius(20), 1.5) = %v : Number doit accepter les types définis (~)", got)
	}
	if got := add.Add[uint8](250, 10); got != 4 {
		t.Errorf("Add[uint8](250, 10) = %v ; attendu 4 (débordement)", got)
	}
	if got := add.Add[int64](1<<40, 1); got != 1<<40+1 {
		t.Errorf("Add[int64] = %v", got)
	}
}

func TestTotals(t *testing.T) {
	if JobCount(2, 3) != 5 {
		t.Error("JobCount")
	}
	if Revenue(199, 1) != 200 {
		t.Error("Revenue")
	}
	if got := AvgLatency(1.5, 2.0); got != 1.75 {
		t.Errorf("AvgLatency(1.5, 2.0) = %v ; attendu 1.75 (pas de conversion en int)", got)
	}
}

func TestTotalsUseV2(t *testing.T) {
	f, err := parser.ParseFile(token.NewFileSet(), "totals.go", nil, parser.ImportsOnly)
	if err != nil {
		t.Fatal(err)
	}
	var imps []string
	for _, i := range f.Imports {
		s, _ := strconv.Unquote(i.Path.Value)
		imps = append(imps, s)
	}
	if !slices.Contains(imps, "example.com/add/v2") {
		t.Error("totals.go doit importer example.com/add/v2 pour Revenue et AvgLatency")
	}
}

func TestVersions(t *testing.T) {
	bi, ok := debug.ReadBuildInfo()
	if !ok {
		t.Skip("pas d'informations de build")
	}
	want := map[string]string{"example.com/add": "v1.0.1", "example.com/add/v2": "v2.0.0"}
	for _, d := range bi.Deps {
		if v, ok := want[d.Path]; ok {
			if d.Version != v {
				t.Errorf("%s est requis en %s ; attendu %s", d.Path, d.Version, v)
			}
			delete(want, d.Path)
		}
	}
	for p, v := range want {
		t.Errorf("%s %s absent des dépendances du binaire de test", p, v)
	}
	// Avec un replace vers un répertoire, Go 1.27 ne compare pas le chemin déclaré : on le vérifie ici.
	for dir, path := range map[string]string{"add": "example.com/add", "add/v2": "example.com/add/v2"} {
		data, err := os.ReadFile(dir + "/go.mod")
		if err != nil {
			t.Fatal(err)
		}
		if !slices.Contains(strings.Split(string(data), "\n"), "module "+path) {
			t.Errorf("%s/go.mod doit déclarer \"module %s\"", dir, path)
		}
	}
}

func docs(t *testing.T, dir, importPath string) *doc.Package {
	t.Helper()
	fset := token.NewFileSet()
	pkgs, err := parser.ParseDir(fset, dir, nil, parser.ParseComments)
	if err != nil {
		t.Fatal(err)
	}
	var files []*ast.File
	for _, p := range pkgs {
		for _, f := range p.Files {
			files = append(files, f)
		}
	}
	p, err := doc.NewFromFiles(fset, files, importPath)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func TestDocs(t *testing.T) {
	const url = "https://www.mathsisfun.com/numbers/addition.html"
	for _, c := range []struct{ dir, path string }{{"add", "example.com/add"}, {"add/v2", "example.com/add/v2"}} {
		p := docs(t, c.dir, c.path)
		if !strings.HasPrefix(p.Doc, "Package add ") {
			t.Errorf("%s : commentaire de package = %q ; il doit commencer par \"Package add \"", c.dir, p.Doc)
		}
		var addDoc string
		for _, f := range p.Funcs {
			if f.Name == "Add" {
				addDoc = f.Doc
			}
		}
		if !strings.HasPrefix(addDoc, "Add ") || !strings.Contains(addDoc, url) {
			t.Errorf("%s : le commentaire de Add doit commencer par \"Add \" et contenir un lien vers %s (obtenu %q)", c.dir, url, addDoc)
		}
	}
	for _, ty := range docs(t, "add/v2", "example.com/add/v2").Types {
		if ty.Name == "Number" && !strings.HasPrefix(ty.Doc, "Number ") {
			t.Errorf("add/v2 : Number doit avoir un commentaire qui commence par \"Number \"")
		}
	}
}
