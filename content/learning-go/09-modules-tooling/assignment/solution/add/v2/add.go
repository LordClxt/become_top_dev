// Package add additionne des nombres de n'importe quel type numérique.
// Cette v2 remplace la fonction de la v1, limitée aux int.
package add

// Number regroupe les types entiers et flottants, y compris les types définis à partir d'eux.
type Number interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64 |
		~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64 | ~uintptr |
		~float32 | ~float64
}

// Add renvoie la somme de a et b. Voir [l'addition] pour un rappel.
//
// [l'addition]: https://www.mathsisfun.com/numbers/addition.html
func Add[T Number](a, b T) T {
	return a + b
}
