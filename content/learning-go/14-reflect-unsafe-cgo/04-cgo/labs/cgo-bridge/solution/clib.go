// Package clib enveloppe textlib, la bibliothèque C de Relay, derrière une API Go.
package clib

/*
#include <stdlib.h>
#include "textlib.h"
*/
import "C"

import (
	"runtime/cgo"
	"unsafe"
)

// Checksum renvoie la somme Adler-32 de data, calculée par tl_adler32.
func Checksum(data []byte) uint32 {
	p := (*C.uchar)(unsafe.Pointer(unsafe.SliceData(data)))
	return uint32(C.tl_adler32(p, C.size_t(len(data))))
}

// Upper renvoie s en majuscules ASCII, calculée par tl_upper_dup.
func Upper(s string) string {
	cs := C.CString(s)
	defer C.free(unsafe.Pointer(cs))
	out := C.tl_upper_dup(cs)
	if out == nil {
		panic("textlib: out of memory")
	}
	defer C.tl_free(out)
	return C.GoString(out)
}

// Each appelle f pour chaque valeur, par tl_each, et s'arrête dès que f
// renvoie false. Elle renvoie le nombre d'appels de f.
func Each(values []int32, f func(int32) bool) int {
	h := cgo.NewHandle(f)
	defer h.Delete()
	p := (*C.int32_t)(unsafe.Pointer(unsafe.SliceData(values)))
	return int(C.tl_each(p, C.size_t(len(values)), C.uintptr_t(h)))
}

//export goVisit
func goVisit(h C.uintptr_t, v C.int32_t) C.int {
	f := cgo.Handle(h).Value().(func(int32) bool)
	if f(int32(v)) {
		return 1
	}
	return 0
}
