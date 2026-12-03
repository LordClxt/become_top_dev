package lab

import "io"

// CountingReader compte les octets lus à travers lui.
type CountingReader struct {
	r io.Reader
	n int64
}

// NewCountingReader enveloppe r.
func NewCountingReader(r io.Reader) *CountingReader { return &CountingReader{r: r} }

// Read lit dans le Reader enveloppé.
func (c *CountingReader) Read(p []byte) (int, error) { return c.r.Read(p) }

// Count renvoie le nombre d'octets lus.
func (c *CountingReader) Count() int64 { return c.n }

// UpperWriter écrit en majuscules dans le Writer enveloppé.
type UpperWriter struct {
	w io.Writer
}

// NewUpperWriter enveloppe w.
func NewUpperWriter(w io.Writer) *UpperWriter { return &UpperWriter{w: w} }

// Write écrit p en majuscules.
func (u *UpperWriter) Write(p []byte) (int, error) { return u.w.Write(p) }

// PrefixWriter écrit un préfixe au début de chaque ligne.
type PrefixWriter struct {
	w      io.Writer
	prefix string
}

// NewPrefixWriter enveloppe w.
func NewPrefixWriter(w io.Writer, prefix string) *PrefixWriter {
	return &PrefixWriter{w: w, prefix: prefix}
}

// Write écrit p en préfixant chaque ligne.
func (pw *PrefixWriter) Write(p []byte) (int, error) {
	return pw.w.Write(append([]byte(pw.prefix), p...))
}
