//go:build unix && !darwin

package lab

// OpenCommand renvoie la commande qui ouvre url dans le navigateur.
func OpenCommand(url string) []string { return []string{"xdg-open", url} }
