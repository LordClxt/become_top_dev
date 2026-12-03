package lab

import (
	"bytes"
	"io"
)

// CountingReader compte les octets lus à travers lui.
type CountingReader struct {
	r io.Reader
	n int64
}

// NewCountingReader enveloppe r.
func NewCountingReader(r io.Reader) *CountingReader { return &CountingReader{r: r} }

// Read lit dans le Reader enveloppé et compte les octets, même avec une erreur.
func (c *CountingReader) Read(p []byte) (int, error) {
	n, err := c.r.Read(p)
	c.n += int64(n)
	return n, err
}

// Count renvoie le nombre d'octets lus.
func (c *CountingReader) Count() int64 { return c.n }

// UpperWriter écrit en majuscules dans le Writer enveloppé.
type UpperWriter struct {
	w io.Writer
}

// NewUpperWriter enveloppe w.
func NewUpperWriter(w io.Writer) *UpperWriter { return &UpperWriter{w: w} }

// Write écrit p en majuscules.
func (u *UpperWriter) Write(p []byte) (int, error) {
	return u.w.Write(bytes.ToUpper(p))
}

// PrefixWriter écrit un préfixe au début de chaque ligne.
type PrefixWriter struct {
	w         io.Writer
	prefix    []byte
	midOfLine bool // false : le prochain octet commence une ligne
}

// NewPrefixWriter enveloppe w.
func NewPrefixWriter(w io.Writer, prefix string) *PrefixWriter {
	return &PrefixWriter{w: w, prefix: []byte(prefix)}
}

// Write écrit p en préfixant chaque ligne. Il renvoie le nombre d'octets de p traités.
func (pw *PrefixWriter) Write(p []byte) (int, error) {
	var buf bytes.Buffer
	for _, b := range p {
		if !pw.midOfLine {
			buf.Write(pw.prefix)
			pw.midOfLine = true
		}
		buf.WriteByte(b)
		if b == '\n' {
			pw.midOfLine = false
		}
	}
	if _, err := pw.w.Write(buf.Bytes()); err != nil {
		return 0, err
	}
	return len(p), nil
}
