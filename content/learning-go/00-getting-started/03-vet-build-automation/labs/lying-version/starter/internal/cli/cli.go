// Package cli interprète les arguments de la ligne de commande.
package cli

import (
	"fmt"

	"lab/internal/buildinfo"
)

const usage = "usage : relay <version|serve>\n"

// Run exécute une sous-commande et renvoie ce qu'il faut afficher
// et le code de sortie du programme.
func Run(args []string) (string, int) {
	if len(args) == 0 {
		return usage, 2
	}
	switch args[0] {
	case "version":
		return fmt.Sprintln(buildinfo.String()), 0
	case "serve":
		return "serveur démarré\n", 0
	default:
		return usage, 2
	}
}
