package lab

import (
	"cmp"
	"fmt"
	"runtime/debug"
	"slices"
	"strings"
)

// version est remplie à la construction : go build -ldflags "-X lab.version=v1.4.2".
var version = ""

// Version renvoie la version de Relay : celle passée par -ldflags si elle existe, sinon celle du
// module principal, sinon "dev", suivie de la révision Git abrégée et de "-dirty" si l'arbre était modifié.
func Version(bi *debug.BuildInfo) string {
	if version != "" {
		return version
	}
	if bi == nil {
		return "dev"
	}
	if v := bi.Main.Version; v != "" && v != "(devel)" {
		return v
	}
	v := "dev"
	var rev string
	var dirty bool
	for _, s := range bi.Settings {
		switch s.Key {
		case "vcs.revision":
			rev = s.Value
		case "vcs.modified":
			dirty = s.Value == "true"
		}
	}
	if rev != "" {
		v += "+" + rev[:min(7, len(rev))]
	}
	if dirty {
		v += "-dirty"
	}
	return v
}

// About renvoie le rapport de `relay version -m` : la version, la version de Go,
// puis une ligne par dépendance, triée par chemin, avec son remplacement éventuel.
func About(bi *debug.BuildInfo) string {
	var b strings.Builder
	fmt.Fprintf(&b, "relay %s\n", Version(bi))
	if bi == nil {
		return b.String()
	}
	fmt.Fprintf(&b, "go %s\n", strings.TrimPrefix(bi.GoVersion, "go"))
	deps := slices.Clone(bi.Deps)
	slices.SortFunc(deps, func(a, b *debug.Module) int { return cmp.Compare(a.Path, b.Path) })
	for _, d := range deps {
		fmt.Fprintf(&b, "dep %s %s", d.Path, d.Version)
		if r := d.Replace; r != nil {
			fmt.Fprintf(&b, " => %s", r.Path)
			if r.Version != "" {
				fmt.Fprintf(&b, " %s", r.Version)
			}
		}
		b.WriteByte('\n')
	}
	return b.String()
}
