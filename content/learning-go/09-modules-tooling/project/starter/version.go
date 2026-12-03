package lab

import "runtime/debug"

// version est remplie à la construction : go build -ldflags "-X lab.version=v1.4.2".
var version = ""

// Version renvoie la version de Relay.
// TODO (M3)
func Version(bi *debug.BuildInfo) string {
	return "dev"
}

// About renvoie le rapport de `relay version -m`.
// TODO (M3)
func About(bi *debug.BuildInfo) string {
	return ""
}
