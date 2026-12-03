---
id: go-ch02-l04
title: "Strings, runes et bytes : parler UTF-8"
source: { chapter: 3, pages: "76-79" }
duration_min: 20
concepts:
  - id: go-string-bytes
    label: "Une string est une suite de bytes"
  - id: go-string-utf8
    label: "UTF-8 : un caractère peut faire 1 à 4 bytes"
  - id: go-string-conversions
    label: "Conversions entre string, []byte et []rune"
glossary:
  - term: "byte"
    definition: "Alias de uint8. Une string est stockée comme une suite de bytes."
  - term: "rune"
    definition: "Alias de int32. Représente un point de code Unicode (un « caractère »)."
  - term: "UTF-8"
    definition: "Encodage d'Unicode qui utilise 1 octet pour les caractères ASCII et jusqu'à 4 pour les autres."
  - term: "point de code"
    definition: "Numéro qu'Unicode attribue à un caractère. Par exemple, é vaut U+00E9."
visuals: [go-ch02-utf8-bytes]
labs: [go-ch02-l04-lab-truncate]
xp: 30
checkpoints:
- id: c1
  type: code-output
  prompt: Indexer et découper une string. Qu'affiche ce programme ?
  code: |
    s := "Hello"
    fmt.Println(s[1], s[1:3], len(s))
  answer: 101 el 5
  explanation: s[1] est un octet (le code de e, 101), pas une lettre. s[1:3] découpe des octets et renvoie une string. len compte les octets.
  concept: go-string-bytes
- id: c2
  type: code-output
  prompt: Un for range sur une string accentuée. Qu'affiche ce programme ?
  code: "for i, r := range \"né!\" {\n\tfmt.Print(i, \":\", string(r), \" \")\n}\n"
  answer: 0:n 1:é 3:!
  explanation: 'range avance rune par rune, mais i est la position en octets : é occupe les octets 1 et 2, le ! est donc à l''octet 3.'
  concept: go-string-utf8
- id: c3
  type: code-output
  prompt: La même string convertie en octets et en runes. Qu'affiche ce programme ?
  code: |
    b := []byte("été")
    r := []rune("été")
    fmt.Println(len(b), len(r))
  answer: 5 3
  explanation: '[]byte donne les 5 octets UTF-8 (2 + 1 + 2), []rune les 3 points de code. Les deux conversions copient les données.'
  concept: go-string-conversions
---

## Pourquoi c'est important

Ton application affichera des prénoms accentués, des emojis, du japonais. Si tu découpes une string au mauvais endroit, tu affiches des caractères cassés (`�`). C'est un bug visible par tous tes utilisateurs, et il n'apparaît jamais dans des tests écrits uniquement en anglais.

## Une string, c'est des bytes

En Go, une string est une **suite de bytes**, immuable. L'index et le découpage travaillent en **bytes** :

```go
s := "Hello"
fmt.Println(s[1], s[1:3]) // 101 el
```

`s[1]` renvoie un `byte` (le nombre 101, code de `e`), pas une lettre.

::checkpoint{id="c1"}


## UTF-8 : tous les caractères n'ont pas la même taille

Go écrit son code source et ses littéraux en UTF-8 :

| Caractère | Bytes en UTF-8 |
|---|---|
| `a` | 1 |
| `é` | 2 |
| `€` | 3 |
| `☀️`, `🙂` | 4 ou plus |

Donc `len` compte des **bytes**, pas des caractères :

```go
fmt.Println(len("café"))  // 5, pas 4
fmt.Println(len("🙂"))    // 4
```

Et découper au milieu d'un caractère le casse :

```go
s := "café"
fmt.Println(s[:4]) // "caf\xc3" : moitié de é, affichée comme �
```

::visual{id="go-ch02-utf8-bytes"}

## Les bons outils

Pour compter les caractères :

```go
utf8.RuneCountInString("café") // 4
```

Pour parcourir les caractères, utilise `for range` : il avance rune par rune (tu le verras en détail au module suivant).

```go
for i, r := range "café" {
    fmt.Println(i, string(r)) // 0 c, 1 a, 2 f, 3 é
}
```

L'index `i` reste une position en **bytes**.

::checkpoint{id="c2"}


## Conversions

```go
s := "café"
b := []byte(s) // [99 97 102 195 169] : les bytes UTF-8
r := []rune(s) // [99 97 102 233] : les points de code
string(r[3])   // "é"
```

- `[]byte` : le plus courant, c'est le format des fichiers et du réseau.
- `[]rune` : quand tu dois accéder aux caractères par position. Chaque conversion copie les données.

::checkpoint{id="c3"}


## Le piège string(int)

```go
x := 65
fmt.Println(string(x)) // "A", pas "65" !
```

`string` sur un entier interprète le nombre comme un point de code. `go vet` le signale. Pour écrire un nombre en texte, utilise `strconv.Itoa(x)`.

## Le package strings

`strings.ToUpper`, `strings.Split`, `strings.Contains`, `strings.Fields`… gèrent correctement l'UTF-8. Préfère-les à tes propres manipulations d'index.

> **Sous le capot :** une string est une struct de deux mots, un pointeur vers les octets et une longueur : `unsafe.Sizeof("")` vaut 16 octets, quelle que soit la longueur du texte. Comme les octets d'une string ne changent jamais, `s[1:3]` ne copie rien : la nouvelle string pointe dans les mêmes octets. À l'inverse, `[]byte(s)` doit **copier**, sinon modifier la slice modifierait la string : après `b := []byte("hello"); b[0] = 'H'`, la string vaut toujours `hello`.


> **Si tu viens de Java/Groovy.** Une `String` Java est en UTF-16 et `charAt` renvoie un `char` de 16 bits. En Go, une string est une suite d'**octets** UTF-8 : `s[i]` renvoie un octet et `len(s)` compte des octets. Le `char` Java correspond plutôt au `rune` de Go, un point de code complet sur 32 bits (un emoji tient dans une rune, alors qu'il faut deux `char` en Java). Dans les deux langages, les strings sont immuables.


## Pièges fréquents

- Utiliser `len(s)` pour vérifier une limite de caractères (pseudo, tweet).
- Couper avec `s[:n]` un texte qui peut contenir des accents ou des emojis.
- Convertir un nombre en texte avec `string(n)`.

## À retenir

- Index, découpage et `len` travaillent en bytes.
- Un caractère UTF-8 fait de 1 à 4 bytes.
- Pour les caractères : `utf8.RuneCountInString`, `for range`, `[]rune`.
- Pour convertir un nombre en texte : `strconv.Itoa`.

## Pour aller plus loin

- [Strings, bytes, runes and characters in Go](https://go.dev/blog/strings) : l'article de Rob Pike, la référence sur le sujet.
- [Le package unicode/utf8](https://pkg.go.dev/unicode/utf8) : `RuneCountInString`, `DecodeRuneInString`, `ValidString`.
