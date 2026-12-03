package lab

// Sum additionne des float64.
func Sum(xs []float64) float64 {
	var s float64
	for _, x := range xs {
		s += x
	}
	return s
}

// Max renvoie le plus grand float64.
func Max(xs []float64) (float64, bool) {
	var best float64
	for _, x := range xs {
		if x > best {
			best = x
		}
	}
	return best, len(xs) > 0
}
