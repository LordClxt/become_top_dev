package version_test

import (
	"bufio"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"testing"

	"lab/internal/buildinfo"
)

// want renvoie la ligne attendue pour une version donnée.
func want(version string) string {
	return "relay " + version + " (" + runtime.Version() + ")"
}

func TestVersionLine(t *testing.T) {
	got := buildinfo.String()
	if got != want("dev") {
		t.Errorf("buildinfo.String() = %q, attendu %q.\n"+
			"Compare caractère par caractère : où sont passés les espaces ? "+
			"go vet n'a rien dit, et pourtant la ligne est fausse.", got, want("dev"))
	}
}

// ldflags lit la variable LDFLAGS du Makefile, comme le ferait make.
func ldflags(t *testing.T, version string) string {
	t.Helper()
	f, err := os.Open("Makefile")
	if err != nil {
		t.Fatalf("Makefile introuvable : %v", err)
	}
	defer f.Close()
	re := regexp.MustCompile(`^LDFLAGS\s*[:?]?=\s*(.*)$`)
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		if m := re.FindStringSubmatch(sc.Text()); m != nil {
			v := strings.NewReplacer("$(VERSION)", version, "${VERSION}", version).Replace(m[1])
			return strings.TrimSpace(v)
		}
	}
	t.Fatal("le Makefile doit garder sa variable LDFLAGS : c'est elle que la CI utilise")
	return ""
}

// build compile ./cmd/relay comme la cible build du Makefile, puis lance `relay version`.
func build(t *testing.T, flags string) string {
	t.Helper()
	bin := filepath.Join(t.TempDir(), "relay")
	args := []string{"build", "-trimpath", "-o", bin}
	if flags != "" {
		args = append(args, "-ldflags", flags)
	}
	cmd := exec.Command("go", append(args, "./cmd/relay")...)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("go build a échoué : %v\n%s", err, out)
	}
	out, err := exec.Command(bin, "version").Output()
	if err != nil {
		t.Fatalf("relay version a échoué : %v", err)
	}
	return strings.TrimSuffix(string(out), "\n")
}

func TestDevBuild(t *testing.T) {
	if got := build(t, ""); got != want("dev") {
		t.Errorf("sans injection, relay version affiche %q, attendu %q", got, want("dev"))
	}
}

func TestReleaseBuild(t *testing.T) {
	for _, version := range []string{"v1.4.2", "v2.0.0-rc.1"} {
		got := build(t, ldflags(t, version))
		if got == want(version) {
			continue
		}
		if strings.Contains(got, "dev") {
			t.Errorf("make build VERSION=%s produit un binaire qui affiche %q : la version injectée n'arrive jamais dans le binaire.\n"+
				"Le build a pourtant réussi. Que fait le linker quand -X ne trouve pas sa cible ?", version, got)
		} else {
			t.Errorf("make build VERSION=%s : relay version affiche %q, attendu %q", version, got, want(version))
		}
	}
}
