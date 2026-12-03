package lab

import (
	"errors"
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

// Read lit depuis R et ajoute à N le nombre d'octets lus.
func (c *CountingReader) Read(p []byte) (int, error) {
	n, err := c.R.Read(p)
	if err != nil {
		return 0, err
	}
	c.N += int64(n)
	return n, nil
}

// Open renvoie un lecteur sur le contenu de r, décompressé s'il est au format gzip.
// TODO
func Open(r io.Reader) (io.ReadCloser, error) {
	return nil, errors.New("TODO")
}

// ReadJobs lit un identifiant de job par ligne.
// TODO : la limite de taille, les lignes vides et les commentaires.
func ReadJobs(r io.Reader, max int64) ([]string, error) {
	data, err := io.ReadAll(r)
	if err != nil {
		return nil, err
	}
	return strings.Split(string(data), "\n"), nil
}

// Archive écrit le contenu de r dans dst et dans log.
// TODO
func Archive(dst, log io.Writer, r io.Reader) (int64, error) {
	return 0, nil
}
