package lab

import (
	"bytes"
	"errors"
	"io"
	"strings"
	"testing"
	"testing/iotest"
	"time"
)

// Vérifications à la compilation : les décorateurs satisfont les interfaces de io.
var (
	_ io.Reader = (*CountingReader)(nil)
	_ io.Writer = (*UpperWriter)(nil)
	_ io.Writer = (*PrefixWriter)(nil)
)

func TestCountingReader(t *testing.T) {
	src := strings.Repeat("relay;", 1000)
	cr := NewCountingReader(iotest.OneByteReader(strings.NewReader(src)))
	got, err := io.ReadAll(cr)
	if err != nil || string(got) != src {
		t.Fatalf("le contenu lu doit être inchangé (err=%v)", err)
	}
	if cr.Count() != int64(len(src)) {
		t.Fatalf("Count() = %d, attendu %d", cr.Count(), len(src))
	}
}

func TestCountingReaderCountsDataWithEOF(t *testing.T) {
	cr := NewCountingReader(iotest.DataErrReader(strings.NewReader("abc")))
	if _, err := io.ReadAll(cr); err != nil {
		t.Fatal(err)
	}
	if cr.Count() != 3 {
		t.Fatalf("Count() = %d, attendu 3 : les octets renvoyés avec io.EOF comptent aussi", cr.Count())
	}
}

func TestUpperWriter(t *testing.T) {
	var buf bytes.Buffer
	uw := NewUpperWriter(&buf)
	n, err := io.WriteString(uw, "deploy ok")
	if err != nil || n != 9 {
		t.Fatalf("Write a renvoyé %d, %v", n, err)
	}
	if buf.String() != "DEPLOY OK" {
		t.Fatalf("écrit %q", buf.String())
	}
}

func TestPrefixWriterSplitsLines(t *testing.T) {
	var buf bytes.Buffer
	pw := NewPrefixWriter(&buf, "[w1] ")
	for _, chunk := range []string{"start", "ed\nproc", "essing j1\n", "\ndone\n"} {
		n, err := io.WriteString(pw, chunk)
		if err != nil || n != len(chunk) {
			t.Fatalf("Write(%q) = %d, %v ; attendu %d, nil", chunk, n, err, len(chunk))
		}
	}
	want := "[w1] started\n[w1] processing j1\n[w1] \n[w1] done\n"
	if buf.String() != want {
		t.Fatalf("écrit %q\nattendu %q", buf.String(), want)
	}
}

func TestPrefixWriterNoTrailingPrefix(t *testing.T) {
	var buf bytes.Buffer
	pw := NewPrefixWriter(&buf, "> ")
	io.WriteString(pw, "a\nb\n")
	if buf.String() != "> a\n> b\n" {
		t.Fatalf("écrit %q", buf.String())
	}
	io.WriteString(pw, "c")
	if buf.String() != "> a\n> b\n> c" {
		t.Fatalf("écrit %q", buf.String())
	}
}

type failingWriter struct{}

func (failingWriter) Write(p []byte) (int, error) { return 0, errors.New("disk full") }

func TestPrefixWriterReportsErrors(t *testing.T) {
	pw := NewPrefixWriter(failingWriter{}, "> ")
	if n, err := pw.Write([]byte("x\n")); err == nil || n == 2 {
		t.Fatalf("Write sur un Writer en échec = %d, %v ; attendu une erreur", n, err)
	}
}

func TestDecoratorsCompose(t *testing.T) {
	var buf bytes.Buffer
	w := NewPrefixWriter(NewUpperWriter(&buf), "job: ")
	io.WriteString(w, "a\nb\n")
	if buf.String() != "JOB: A\nJOB: B\n" {
		t.Fatalf("écrit %q", buf.String())
	}
}

func TestWriteReport(t *testing.T) {
	var buf bytes.Buffer
	err := WriteReport(&buf, []Job{{"j1", "done", 120 * time.Millisecond}, {"j2", "failed", 2 * time.Second}})
	if err != nil {
		t.Fatal(err)
	}
	if buf.String() != "j1 done 120ms\nj2 failed 2s\n" {
		t.Fatalf("rapport %q", buf.String())
	}
	if err := WriteReport(failingWriter{}, []Job{{"j1", "done", time.Second}}); err == nil {
		t.Fatal("WriteReport doit renvoyer l'erreur d'écriture")
	}
}
