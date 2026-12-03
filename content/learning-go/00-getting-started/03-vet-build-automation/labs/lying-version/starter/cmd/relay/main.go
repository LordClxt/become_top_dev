// Commande relay : un mini-service de jobs. Ici, seule la sous-commande
// `version` nous intéresse.
package main

import (
	"fmt"
	"os"

	"lab/internal/cli"
)

func main() {
	out, code := cli.Run(os.Args[1:])
	fmt.Print(out)
	os.Exit(code)
}
