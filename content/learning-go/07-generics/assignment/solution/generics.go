package lab

import (
	"fmt"
	"iter"
)

// Number regroupe les entiers et les flottants, y compris les types définis à partir d'eux.
type Number interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64 |
		~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64 | ~uintptr |
		~float32 | ~float64
}

// Double renvoie v * 2, dans le type de v.
func Double[T Number](v T) T {
	return v * 2
}

// Printable : un type qui sait s'afficher et dont le type sous-jacent est int ou float64.
type Printable interface {
	fmt.Stringer
	~int | ~float64
}

// Celsius est une température.
type Celsius float64

func (c Celsius) String() string { return fmt.Sprintf("%g°C", float64(c)) }

// Priority est la priorité d'un job, de 1 à 5.
type Priority int

func (p Priority) String() string { return fmt.Sprintf("P%d", int(p)) }

// Describe renvoie « affichage (valeur brute) », par exemple « 21.5°C (21.5) ».
func Describe[T Printable](v T) string {
	return fmt.Sprintf("%s (%g)", v.String(), float64(v))
}

type node[T comparable] struct {
	val  T
	next *node[T]
}

// List est une liste simplement chaînée. Sa valeur zéro est une liste vide utilisable.
type List[T comparable] struct {
	head, tail *node[T]
	n          int
}

// Add ajoute v à la fin, en temps constant.
func (l *List[T]) Add(v T) {
	nd := &node[T]{val: v}
	if l.tail == nil {
		l.head, l.tail = nd, nd
	} else {
		l.tail.next = nd
		l.tail = nd
	}
	l.n++
}

// Insert insère v à la position pos : pos <= 0 en tête, pos >= Len() à la fin.
func (l *List[T]) Insert(v T, pos int) {
	if pos >= l.n {
		l.Add(v)
		return
	}
	if pos <= 0 {
		l.head = &node[T]{val: v, next: l.head}
		l.n++
		return
	}
	prev := l.head
	for range pos - 1 {
		prev = prev.next
	}
	prev.next = &node[T]{val: v, next: prev.next}
	l.n++
}

// Index renvoie la position de la première occurrence de v, -1 si v est absent.
func (l *List[T]) Index(v T) int {
	i := 0
	for cur := l.head; cur != nil; cur = cur.next {
		if cur.val == v {
			return i
		}
		i++
	}
	return -1
}

// Len renvoie le nombre d'éléments.
func (l *List[T]) Len() int { return l.n }

// All parcourt les valeurs de la tête à la queue.
func (l *List[T]) All() iter.Seq[T] {
	return func(yield func(T) bool) {
		for cur := l.head; cur != nil; cur = cur.next {
			if !yield(cur.val) {
				return
			}
		}
	}
}
