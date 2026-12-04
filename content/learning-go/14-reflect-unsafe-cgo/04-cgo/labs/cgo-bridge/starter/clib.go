// Package clib enveloppe textlib, la bibliothèque C de Relay, derrière une API Go.
package clib

/*
#include <stdlib.h>
#include "textlib.h"
*/
import "C"

// Checksum renvoie la somme Adler-32 de data, calculée par tl_adler32.
func Checksum(data []byte) uint32 {
	// TODO
	return 0
}

// Upper renvoie s en majuscules ASCII, calculée par tl_upper_dup.
func Upper(s string) string {
	// TODO
	return s
}

// Each appelle f pour chaque valeur, par tl_each, et s'arrête dès que f
// renvoie false. Elle renvoie le nombre d'appels de f.
func Each(values []int32, f func(int32) bool) int {
	// TODO
	return 0
}

// goVisit est appelée par tl_each, en C, pour chaque valeur : elle doit
// retrouver la fonction Go désignée par h et l'appeler. 0 arrête le parcours.
//
//export goVisit
func goVisit(h C.uintptr_t, v C.int32_t) C.int {
	// TODO
	return 0
}
