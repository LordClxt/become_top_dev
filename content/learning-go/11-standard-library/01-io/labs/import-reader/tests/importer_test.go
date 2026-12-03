package lab

import (
	"bytes"
	"compress/gzip"
	"errors"
	"io"
	"slices"
	"strings"
	"testing"
	"testing/iotest"
)

func TestCountingReader(t *testing.T) {
	c := &CountingReader{R: iotest.DataErrReader(strings.NewReader("job-1\njob-2\n"))}
	data, err := io.ReadAll(c)
	if err != nil || string(data) != "job-1\njob-2\n" {
		t.Fatalf("ReadAll = %q, %v", data, err)
	}
	if c.N != 12 {
		t.Fatalf("N = %d ; attendu 12 (les octets qui arrivent avec io.EOF comptent aussi)", c.N)
	}
	c = &CountingReader{R: iotest.OneByteReader(strings.NewReader("abc"))}
	io.Copy(io.Discard, c)
	if c.N != 3 {
		t.Fatalf("N = %d ; attendu 3", c.N)
	}
}

func gz(s string) []byte {
	var b bytes.Buffer
	w := gzip.NewWriter(&b)
	w.Write([]byte(s))
	w.Close()
	return b.Bytes()
}

type closeSpy struct {
	io.Reader
	closed bool
}

func (c *closeSpy) Close() error { c.closed = true; return nil }

func TestOpen(t *testing.T) {
	for name, in := range map[string][]byte{"texte": []byte("a\nb\n"), "gzip": gz("a\nb\n")} {
		spy := &closeSpy{Reader: bytes.NewReader(in)}
		rc, err := Open(spy)
		if err != nil {
			t.Fatalf("%s : Open : %v", name, err)
		}
		data, err := io.ReadAll(rc)
		if err != nil || string(data) != "a\nb\n" {
			t.Fatalf("%s : contenu = %q, %v", name, data, err)
		}
		if err := rc.Close(); err != nil {
			t.Fatalf("%s : Close : %v", name, err)
		}
		if spy.closed {
			t.Fatalf("%s : fermer le résultat ne doit pas fermer la source", name)
		}
	}
	for _, in := range []string{"", "x"} {
		rc, err := Open(strings.NewReader(in))
		if err != nil {
			t.Fatalf("Open(%q) : %v", in, err)
		}
		data, _ := io.ReadAll(rc)
		if string(data) != in {
			t.Fatalf("Open(%q) lit %q", in, data)
		}
	}
	if _, err := Open(bytes.NewReader([]byte{0x1f, 0x8b, 0, 0})); err == nil {
		t.Fatal("signature gzip suivie d'un en-tête invalide : une erreur est attendue")
	}
	_, err := Open(iotest.ErrReader(errors.New("disk on fire")))
	if err == nil || !strings.Contains(err.Error(), "disk on fire") {
		t.Fatalf("erreur de lecture : %v", err)
	}
}

func TestReadJobs(t *testing.T) {
	in := "# import du 3 décembre\njob-1\n\n  job-2  \r\n#job-x\njob-3"
	got, err := ReadJobs(strings.NewReader(in), 1000)
	if err != nil || !slices.Equal(got, []string{"job-1", "job-2", "job-3"}) {
		t.Fatalf("ReadJobs = %q, %v", got, err)
	}
	exact := "job-1\njob-2\n" // 12 octets
	if got, err := ReadJobs(strings.NewReader(exact), 12); err != nil || len(got) != 2 {
		t.Fatalf("12 octets avec max 12 : %q, %v", got, err)
	}
	_, err = ReadJobs(strings.NewReader(exact), 11)
	if !errors.Is(err, ErrTooLarge) {
		t.Fatalf("12 octets avec max 11 : err = %v ; attendu ErrTooLarge", err)
	}
	huge := &CountingReader{R: strings.NewReader(strings.Repeat("job\n", 1<<20))}
	if _, err := ReadJobs(huge, 100); !errors.Is(err, ErrTooLarge) {
		t.Fatalf("4 Mo : err = %v", err)
	}
	if huge.N > 64*1024 {
		t.Fatalf("ReadJobs a lu %d octets d'un fichier trop gros : arrête-toi à la limite", huge.N)
	}
	_, err = ReadJobs(iotest.TimeoutReader(strings.NewReader(strings.Repeat("job\n", 5000))), 1<<20)
	if !errors.Is(err, iotest.ErrTimeout) {
		t.Fatalf("erreur de lecture avalée : %v", err)
	}
}

func TestArchive(t *testing.T) {
	var dst, log bytes.Buffer
	n, err := Archive(&dst, &log, strings.NewReader("job-1\njob-2\n"))
	if err != nil || n != 12 || dst.String() != "job-1\njob-2\n" || log.String() != dst.String() {
		t.Fatalf("Archive = %d, %v ; dst %q ; log %q", n, err, dst.String(), log.String())
	}
}
