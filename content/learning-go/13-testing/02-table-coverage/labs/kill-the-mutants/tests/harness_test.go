package pricing

// Correcteur : lance les tests de l'apprenant sur le code correct, puis sur des mutants.

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"testing"
)

type mutant struct {
	name string // ce que le mutant casse, en une phrase
	file string
	old  string
	new  string
}

func goBin() string {
	if p, err := exec.LookPath("go"); err == nil {
		return p
	}
	return filepath.Join(runtime.GOROOT(), "bin", "go")
}

// copyModule copie go.mod et les fichiers donnés dans un répertoire temporaire.
func copyModule(t *testing.T, files []string) string {
	t.Helper()
	dir := t.TempDir()
	for _, f := range append([]string{"go.mod"}, files...) {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatalf("lecture de %s : %v", f, err)
		}
		if err := os.MkdirAll(filepath.Dir(filepath.Join(dir, f)), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, f), b, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

// goTest lance go test dans dir et renvoie la réussite et la sortie.
func goTest(t *testing.T, dir string, args ...string) (bool, string) {
	t.Helper()
	cmd := exec.Command(goBin(), append([]string{"test", "-count=1"}, args...)...)
	cmd.Dir = dir
	var out bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &out
	err := cmd.Run()
	return err == nil, out.String()
}

func buildFailed(out string) bool {
	return strings.Contains(out, "[build failed]") || strings.Contains(out, "[setup failed]") || strings.Contains(out, "build failed")
}

var testFuncRe = regexp.MustCompile(`(?m)^func (Test\w*)\(t \*testing\.T\)`)

// checkSuite vérifie que les tests de l'apprenant passent sur le code correct et échouent sur chaque mutant.
func checkSuite(t *testing.T, impl, learner []string, mutants []mutant, extra ...string) {
	t.Helper()
	n := 0
	for _, f := range learner {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatalf("lecture de %s : %v", f, err)
		}
		n += len(testFuncRe.FindAll(b, -1))
	}
	if n == 0 {
		t.Fatalf("aucune fonction de test (func TestXxx(t *testing.T)) dans %v", learner)
	}
	files := append(append([]string{}, impl...), learner...)
	dir := copyModule(t, files)
	if ok, out := goTest(t, dir, extra...); !ok {
		t.Fatalf("tes tests échouent sur le code correct : un test doit décrire le comportement attendu, pas le contredire.\n%s", out)
	}
	survivors := 0
	for _, m := range mutants {
		mdir := copyModule(t, files)
		path := filepath.Join(mdir, m.file)
		b, _ := os.ReadFile(path)
		if !bytes.Contains(b, []byte(m.old)) {
			t.Fatalf("mutant %q introuvable dans %s (le fichier d'implémentation ne doit pas être modifié)", m.name, m.file)
		}
		os.WriteFile(path, bytes.Replace(b, []byte(m.old), []byte(m.new), 1), 0o644)
		ok, out := goTest(t, mdir, extra...)
		switch {
		case buildFailed(out):
			t.Errorf("mutant %q : la compilation échoue\n%s", m.name, out)
		case ok:
			survivors++
			t.Errorf("mutant survivant : %s. Aucun de tes tests ne le remarque.", m.name)
		}
	}
	if survivors == 0 {
		t.Logf("%d mutants, tous éliminés par %d fonctions de test", len(mutants), n)
	}
	_ = fmt.Sprint
}
