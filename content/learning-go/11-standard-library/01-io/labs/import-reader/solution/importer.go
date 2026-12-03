package lab

import (
	"bufio"
	"compress/gzip"
	"errors"
	"fmt"
	"io"
	"strings"
)

// ErrTooLarge signale un fichier d'import qui dépasse la taille autorisée.
var ErrTooLarge = errors.New("import too large")

// CountingReader compte les octets lus à travers lui.
type CountingReader struct {
	R io.Reader
	N int64
}

// Read lit depuis R et ajoute à N le nombre d'octets lus, même quand une erreur accompagne les données.
func (c *CountingReader) Read(p []byte) (int, error) {
	n, err := c.R.Read(p)
	c.N += int64(n)
	return n, err
}

// Open renvoie un lecteur sur le contenu de r, décompressé s'il commence par la signature gzip
// (0x1f 0x8b). Fermer le résultat ne ferme pas r.
func Open(r io.Reader) (io.ReadCloser, error) {
	br := bufio.NewReader(r)
	magic, err := br.Peek(2)
	if err == nil && magic[0] == 0x1f && magic[1] == 0x8b {
		return gzip.NewReader(br)
	}
	if err != nil && err != io.EOF {
		return nil, err
	}
	return io.NopCloser(br), nil
}

// ReadJobs lit un identifiant de job par ligne, sans les espaces autour, en ignorant les lignes
// vides et celles qui commencent par #. Au-delà de max octets lus, elle renvoie une erreur qui
// enveloppe ErrTooLarge.
func ReadJobs(r io.Reader, max int64) ([]string, error) {
	lr := &io.LimitedReader{R: r, N: max + 1}
	sc := bufio.NewScanner(lr)
	var jobs []string
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		jobs = append(jobs, line)
	}
	if err := sc.Err(); err != nil {
		return nil, err
	}
	if lr.N == 0 {
		return nil, fmt.Errorf("more than %d bytes: %w", max, ErrTooLarge)
	}
	return jobs, nil
}

// Archive écrit chaque ligne de r à la fois dans dst et dans un journal log, et renvoie le
// nombre d'octets copiés.
func Archive(dst, log io.Writer, r io.Reader) (int64, error) {
	return io.Copy(io.MultiWriter(dst, log), r)
}
