// Package batch lit et écrit les lots de jobs que Relay reçoit en fichier.
//
// Format : une première ligne avec le nombre n de jobs, puis n lignes
// « priorité|nom ». La priorité va de 0 à 9. Le nom est le reste de la ligne :
// il peut contenir des espaces et des |, mais ni \r ni \n.
//
//	2
//	3|send-email
//	0|resize image
package batch

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// Job est une tâche du lot.
type Job struct {
	Priority int
	Name     string
}

// MaxJobs est le nombre maximal de jobs dans un lot.
const MaxJobs = 1000

var (
	ErrEmpty   = errors.New("batch: empty input")
	ErrCount   = errors.New("batch: bad job count")
	ErrTooFew  = errors.New("batch: too few lines")
	ErrBadLine = errors.New("batch: bad job line")
	ErrBadName = errors.New("batch: bad job name")
)

// Decode lit un lot.
func Decode(data []byte) ([]Job, error) {
	s := bufio.NewScanner(bytes.NewReader(data))
	if !s.Scan() {
		return nil, ErrEmpty
	}
	count, err := strconv.Atoi(s.Text())
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrCount, err)
	}
	if count < 0 || count > MaxJobs {
		return nil, fmt.Errorf("%w: %d", ErrCount, count)
	}
	jobs := make([]Job, 0, count)
	for i := 0; i < count; i++ {
		if !s.Scan() {
			return nil, ErrTooFew
		}
		p, name, ok := strings.Cut(s.Text(), "|")
		if !ok {
			return nil, fmt.Errorf("%w: line %d", ErrBadLine, i+2)
		}
		prio, err := strconv.Atoi(p)
		if err != nil || prio < 0 || prio > 9 {
			return nil, fmt.Errorf("%w: line %d: priority %q", ErrBadLine, i+2, p)
		}
		if !validName(name) {
			return nil, fmt.Errorf("%w: line %d", ErrBadName, i+2)
		}
		jobs = append(jobs, Job{Priority: prio, Name: name})
	}
	return jobs, nil
}

func validName(name string) bool {
	return !strings.ContainsAny(name, "\r\n")
}

// Encode écrit un lot que Decode relit à l'identique.
func Encode(jobs []Job) ([]byte, error) {
	if len(jobs) > MaxJobs {
		return nil, fmt.Errorf("%w: %d", ErrCount, len(jobs))
	}
	var b bytes.Buffer
	fmt.Fprintf(&b, "%d\n", len(jobs))
	for i, j := range jobs {
		if j.Priority < 0 || j.Priority > 9 {
			return nil, fmt.Errorf("%w: job %d: priority %d", ErrBadLine, i, j.Priority)
		}
		if !validName(j.Name) {
			return nil, fmt.Errorf("%w: job %d", ErrBadName, i)
		}
		fmt.Fprintf(&b, "%d|%s\n", j.Priority, j.Name)
	}
	return b.Bytes(), nil
}
