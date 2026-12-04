package batch

import (
	"bytes"
	"errors"
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// --- 1. Le code corrigé ---------------------------------------------------

func safeDecode(data []byte) (jobs []Job, err error, panicked any) {
	defer func() { panicked = recover() }()
	jobs, err = Decode(data)
	return
}

func TestFixedRegressions(t *testing.T) {
	for _, in := range []string{"1001\n", "-1\n", "-300000000000\n"} {
		_, err, p := safeDecode([]byte(in))
		if p != nil {
			t.Errorf("Decode(%q) panique : %v", in, p)
			continue
		}
		if !errors.Is(err, ErrCount) {
			t.Errorf("Decode(%q) : err = %v, want ErrCount", in, err)
		}
	}
	if _, err, p := safeDecode([]byte("1\n3|x\r\r\n")); p != nil || !errors.Is(err, ErrBadName) {
		t.Errorf("Decode d'un nom terminé par \\r : err = %v (panique : %v), want ErrBadName", err, p)
	}
	jobs := []Job{{1, " padded name "}, {2, "a|b"}}
	enc, err := Encode(jobs)
	if err != nil {
		t.Fatalf("Encode(%#v) : %v", jobs, err)
	}
	if got, err := Decode(enc); err != nil || !slices.Equal(got, jobs) {
		t.Errorf("aller-retour de %#v : %#v, %v", jobs, got, err)
	}
	if _, err := Encode([]Job{{1, "a\nb"}}); !errors.Is(err, ErrBadName) {
		t.Errorf("Encode d'un nom avec \\n : err = %v, want ErrBadName", err)
	}
	got, err := Decode([]byte("2\n3|send-email\n0|resize image\n"))
	if want := []Job{{3, "send-email"}, {0, "resize image"}}; err != nil || !slices.Equal(got, want) {
		t.Errorf("Decode de l'exemple : %#v, %v ; want %#v", got, err, want)
	}
}

// Un petit fuzzer déterministe : des mutations aléatoires, mais toujours les mêmes.
func TestFixedProperty(t *testing.T) {
	seeds := []string{"2\n3|send-email\n0|resize image\n", "0\n", "1\n9|a|b c\n", "3\n1|x\n2|y\n3|z\n"}
	alphabet := []byte("0123456789|-+ \r\n\tab")
	r := rand.New(rand.NewPCG(1, 2))
	for i := 0; i < 30000; i++ {
		b := []byte(seeds[r.IntN(len(seeds))])
		for n := r.IntN(4); n >= 0; n-- {
			pos := r.IntN(len(b) + 1)
			c := alphabet[r.IntN(len(alphabet))]
			switch r.IntN(3) {
			case 0:
				b = slices.Insert(b, pos, c)
			case 1:
				if pos < len(b) {
					b = slices.Delete(b, pos, pos+1)
				}
			default:
				if pos < len(b) {
					b[pos] = c
				}
			}
		}
		jobs, err, p := safeDecode(b)
		if p != nil {
			t.Fatalf("Decode(%q) panique : %v", b, p)
		}
		if err != nil {
			continue
		}
		enc, err := Encode(jobs)
		if err != nil {
			t.Fatalf("Decode(%q) accepte %#v, mais Encode le refuse : %v", b, jobs, err)
		}
		again, err := Decode(enc)
		if err != nil || !slices.Equal(jobs, again) {
			t.Fatalf("entrée %q : aller-retour %#v devient %#v (%v)", b, jobs, again, err)
		}
	}
}

// --- 2. La cible de fuzz -------------------------------------------------

var corpus = []string{"2\n3|send-email\n0|resize image\n", "-1\n", "1\n3|x\r\r\n", "1\n3| a\n", "1\n12|x\n"}

var fuzzMutants = []mutant{
	{"Decode accepte un nombre négatif (panique de make)", "batch.go", "if count < 0 || count > MaxJobs {", "if count > MaxJobs {"},
	{"un nom peut contenir \\r, que l'aller-retour perd", "batch.go", `return !strings.ContainsAny(name, "\r\n")`, `return !strings.ContainsAny(name, "\n")`},
	{"Encode « nettoie » les noms avec TrimSpace", "batch.go", "j.Priority, j.Name)", "j.Priority, strings.TrimSpace(j.Name))"},
	{"Encode écrit un nombre de jobs faux", "batch.go", `fmt.Fprintf(&b, "%d\n", len(jobs))`, `fmt.Fprintf(&b, "%d\n", len(jobs)+1)`},
	{"Decode accepte des priorités que Encode refuse", "batch.go", "prio < 0 || prio > 9", "prio < 0 || prio > 99"},
}

func writeCorpus(t *testing.T, dir string) {
	t.Helper()
	cdir := filepath.Join(dir, "testdata", "fuzz", "FuzzRoundTrip")
	if err := os.MkdirAll(cdir, 0o755); err != nil {
		t.Fatal(err)
	}
	for i, c := range corpus {
		content := "go test fuzz v1\n[]byte(" + strconv.Quote(c) + ")\n"
		if err := os.WriteFile(filepath.Join(cdir, fmt.Sprintf("seed%d", i)), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

func referenceDir(t *testing.T, mutate func(string) string) string {
	t.Helper()
	ref, err := os.ReadFile("testdata/reference_batch.go.txt")
	if err != nil {
		t.Fatal(err)
	}
	dir := copyModule(t, []string{"batch_fuzz_test.go"})
	if err := os.WriteFile(filepath.Join(dir, "batch.go"), []byte(mutate(string(ref))), 0o644); err != nil {
		t.Fatal(err)
	}
	writeCorpus(t, dir)
	return dir
}

func TestFuzzTarget(t *testing.T) {
	src, err := os.ReadFile("batch_fuzz_test.go")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(src, []byte("func(t *testing.T, data []byte)")) {
		t.Fatal("la cible doit garder la forme f.Fuzz(func(t *testing.T, data []byte) { … })")
	}
	dir := referenceDir(t, func(s string) string { return s })
	if ok, out := goTest(t, dir, "-run=^FuzzRoundTrip$"); !ok {
		t.Fatalf("ta cible échoue sur un code correct ; une entrée refusée par Decode doit être ignorée avec t.Skip :\n%s", out)
	}
	for _, m := range fuzzMutants {
		dir := referenceDir(t, func(s string) string {
			if !strings.Contains(s, m.old) {
				t.Fatalf("mutant %q introuvable", m.name)
			}
			return strings.Replace(s, m.old, m.new, 1)
		})
		ok, out := goTest(t, dir, "-run=^FuzzRoundTrip$")
		switch {
		case buildFailed(out):
			t.Errorf("mutant %q : la compilation échoue\n%s", m.name, out)
		case ok:
			t.Errorf("bug non détecté par ta cible, même avec l'entrée qui le révèle : %s", m.name)
		}
	}
}

// --- 3. Une vraie session de fuzzing ------------------------------------

func TestFuzzSession(t *testing.T) {
	if testing.Short() {
		t.Skip("-short")
	}
	dir := copyModule(t, []string{"batch.go", "batch_fuzz_test.go"})
	ok, out := goTest(t, dir, "-run=^$", "-fuzz=^FuzzRoundTrip$", "-fuzztime=8s")
	if ok {
		return
	}
	found, _ := filepath.Glob(filepath.Join(dir, "testdata", "fuzz", "FuzzRoundTrip", "*"))
	for _, f := range found {
		b, _ := os.ReadFile(f)
		t.Logf("entrée trouvée par le fuzzer :\n%s", b)
	}
	if len(out) > 3000 {
		out = out[:3000]
	}
	t.Errorf("le fuzzer a trouvé une entrée qui casse ton code ou ta cible en 8 secondes :\n%s", out)
}
