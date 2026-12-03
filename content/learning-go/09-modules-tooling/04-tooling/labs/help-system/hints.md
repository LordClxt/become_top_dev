## Hint 1
Une directive n'est reconnue que si elle s'écrit exactement `//go:embed`, sans espace après `//`. Avec un espace, c'est un commentaire ordinaire : la variable garde sa valeur zéro, et ni le compilateur ni `go vet` ne le signalent.

## Hint 2
Quand on embarque un répertoire, Go ignore les fichiers dont le nom commence par `.` ou `_`. Le préfixe `all:` les inclut. Et le nom du répertoire fait partie des chemins du système de fichiers embarqué : on lit `help/jobs.txt`, pas `jobs.txt`.

## Hint 3
Les suffixes reconnus dans un nom de fichier sont des valeurs de `GOOS` et `GOARCH` (`_linux`, `_darwin`, `_windows`, `_arm64`…). `unix` n'en fait pas partie : `opener_unix.go` est donc compilé partout. Ajoute une contrainte avant la clause `package`, suivie d'une ligne vide :
```go
//go:build unix && !darwin
```
`unix` couvre Linux, FreeBSD, macOS… d'où le `!darwin`, puisque macOS a son propre fichier.
