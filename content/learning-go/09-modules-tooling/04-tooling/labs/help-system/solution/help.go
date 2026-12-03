package lab

import (
	"embed"
	"strings"
)

//go:embed banner.txt
var banner string

//go:embed all:help
var helpFS embed.FS

// Banner renvoie le titre affiché en haut de l'aide.
func Banner() string { return strings.TrimSpace(banner) }

// Topics renvoie les sujets dans l'ordre de help/_order.txt (un nom par ligne).
func Topics() ([]string, error) {
	data, err := helpFS.ReadFile("help/_order.txt")
	if err != nil {
		return nil, err
	}
	return strings.Fields(string(data)), nil
}

// Show renvoie le texte du sujet topic, lu dans help/<topic>.txt.
func Show(topic string) (string, error) {
	data, err := helpFS.ReadFile("help/" + topic + ".txt")
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(data)), nil
}
