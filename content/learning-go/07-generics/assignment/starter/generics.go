package lab

import (
	"fmt"
	"iter"
)

// Number regroupe les entiers et les flottants, y compris les types définis à partir d'eux.
type Number interface {
	// TODO
}

// Double renvoie v * 2, dans le type de v.
// TODO : remplace any par la bonne contrainte.
func Double[T any](v T) T {
	return v
}

// Printable : un type qui sait s'afficher et dont le type sous-jacent est int ou float64.
type Printable interface {
	fmt.Stringer
	// TODO
}

// Celsius est une température.
type Celsius float64

// String renvoie par exemple "21.5°C". TODO
func (c Celsius) String() string { return "" }

// Priority est la priorité d'un job, de 1 à 5.
type Priority int

// String renvoie par exemple "P3". TODO
func (p Priority) String() string { return "" }

// Describe renvoie « affichage (valeur brute) », par exemple « 21.5°C (21.5) ».
func Describe[T Printable](v T) string {
	// TODO
	return ""
}

// List est une liste simplement chaînée. Sa valeur zéro est une liste vide utilisable.
// TODO : les champs, et un type de nœud générique.
type List[T comparable] struct{}

// Add ajoute v à la fin, en temps constant.
func (l *List[T]) Add(v T) {}

// Insert insère v à la position pos : pos <= 0 en tête, pos >= Len() à la fin.
func (l *List[T]) Insert(v T, pos int) {}

// Index renvoie la position de la première occurrence de v, -1 si v est absent.
func (l *List[T]) Index(v T) int { return -1 }

// Len renvoie le nombre d'éléments.
func (l *List[T]) Len() int { return 0 }

// All parcourt les valeurs de la tête à la queue.
func (l *List[T]) All() iter.Seq[T] {
	return func(yield func(T) bool) {}
}
