// Package buildinfo décrit la version du binaire.
//
// La version publiée est injectée par le Makefile au moment du build
// (voir LDFLAGS). Sans injection, elle vaut "dev".
package buildinfo

import (
	"fmt"
	"runtime"
)

// Version du binaire, remplacée au build. C'est une variable : le linker
// ne peut pas modifier une constante, qui n'existe plus après la compilation.
var Version = "dev"

// String renvoie la ligne affichée par `relay version`,
// par exemple : relay v1.4.2 (go1.27.2)
func String() string {
	return fmt.Sprintf("relay %s (%s)", Version, runtime.Version())
}
