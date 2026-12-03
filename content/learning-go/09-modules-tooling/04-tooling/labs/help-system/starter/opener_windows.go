package lab

// OpenCommand renvoie la commande qui ouvre url dans le navigateur.
func OpenCommand(url string) []string { return []string{"rundll32", "url.dll,FileProtocolHandler", url} }
