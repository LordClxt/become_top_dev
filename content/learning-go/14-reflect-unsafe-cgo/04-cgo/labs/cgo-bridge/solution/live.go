package clib

/*
#include "textlib.h"
*/
import "C"

// Live renvoie le nombre de blocs alloués par textlib et pas encore libérés.
// Fourni : ne pas modifier.
func Live() int { return int(C.tl_live()) }
