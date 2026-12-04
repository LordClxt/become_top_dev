---
id: go-ch14-l03
title: "unsafe : la mémoire telle qu'elle est"
source: { chapter: 16, pages: "449-457" }
duration_min: 55
concepts:
  - id: go-unsafe-layout
    label: "unsafe.Sizeof, Offsetof et Alignof donnent la disposition d'un type en mémoire ; l'alignement crée du remplissage, et ranger les champs du plus grand alignement au plus petit le réduit"
  - id: go-unsafe-binary
    label: "Un format binaire fixe peut se lire en convertissant les octets en structure par unsafe.Pointer, à condition de vérifier la longueur et de corriger l'ordre des octets ; encoding/binary fait souvent aussi bien sans risque"
  - id: go-unsafe-rules
    label: "unsafe.Pointer se convertit vers et depuis tout pointeur et uintptr ; un uintptr n'est qu'un nombre, jamais un pointeur gardé en variable. unsafe.Add, Slice, SliceData, String et StringData remplacent l'arithmétique manuelle"
  - id: go-unsafe-checkptr
    label: "-gcflags=-d=checkptr, activé automatiquement par -race, vérifie certaines conversions unsafe pendant l'exécution, sans garantie de tout trouver"
glossary:
  - term: "alignement"
    definition: "Contrainte selon laquelle une valeur commence à une adresse multiple d'un certain nombre d'octets : 8 pour un int64 sur une machine 64 bits, 4 pour un uint32, 1 pour un bool."
  - term: "remplissage (padding)"
    definition: "Octets inutilisés que le compilateur insère entre les champs d'une structure, ou à sa fin, pour respecter l'alignement."
  - term: "boutisme (endianness)"
    definition: "Ordre des octets d'un entier en mémoire. Big-endian : poids fort en premier, l'ordre du réseau. Little-endian : poids faible en premier, celui d'amd64 et d'arm64 en pratique."
  - term: "uintptr"
    definition: "Type entier assez grand pour contenir une adresse. Pour le ramasse-miettes, ce n'est qu'un nombre : il ne garde pas en vie ce qu'il désigne."
visuals: [go-ch14-struct-layout]
labs: [go-ch14-l03-lab-wire-header]
xp: 80
checkpoints:
  - id: c1
    type: code-output
    prompt: "Qu'affiche ce programme, sur une machine 64 bits ?"
    code: |
      package main

      import (
      	"fmt"
      	"unsafe"
      )

      type BoolIntBool struct {
      	b  bool
      	i  int64
      	b2 bool
      }

      type BoolBoolInt struct {
      	b  bool
      	b2 bool
      	i  int64
      }

      func main() {
      	x, y := BoolIntBool{}, BoolBoolInt{}
      	fmt.Println(unsafe.Sizeof(x), unsafe.Offsetof(x.i), unsafe.Offsetof(x.b2))
      	fmt.Println(unsafe.Sizeof(y), unsafe.Offsetof(y.b2), unsafe.Offsetof(y.i))
      }
    answer: "24 8 16\n16 1 8"
    explanation: "Dans BoolIntBool, i doit commencer à un multiple de 8 : 7 octets de remplissage après b, puis b2 à 16, et la taille arrondie à 24. En groupant les deux bool, ils tiennent dans le premier mot : 16 octets. Ce sont les chiffres du livre, vérifiés avec Go 1.27."
    concept: go-unsafe-layout
  - id: c2
    type: single
    prompt: "Que renvoie `unsafe.Sizeof(s)` si `s` est une slice de 1 000 000 d'`int64`, sur une machine 64 bits ?"
    choices:
      - "8 000 000"
      - "8 000 024"
      - "24"
      - "8"
    answer: 2
    explanation: "Sizeof mesure la valeur elle-même, pas ce qu'elle désigne. Une slice est un en-tête de trois mots : pointeur, longueur, capacité. Une chaîne fait 16 octets, une map 8 (un pointeur), un any 16."
    concept: go-unsafe-layout
  - id: c3
    type: code-output
    prompt: "Qu'affiche ce programme sur une machine little-endian (amd64 ou arm64) ?"
    code: |
      package main

      import (
      	"encoding/binary"
      	"fmt"
      	"unsafe"
      )

      func main() {
      	var x uint32 = 0x01020304
      	fmt.Println(*(*[4]byte)(unsafe.Pointer(&x)))
      	fmt.Println(binary.BigEndian.AppendUint32(nil, x))
      }
    answer: "[4 3 2 1]\n[1 2 3 4]"
    explanation: "En mémoire, une machine little-endian range l'octet de poids faible en premier : 04 03 02 01. Le réseau attend l'ordre big-endian, 01 02 03 04 : c'est pourquoi la version unsafe du livre doit inverser les octets avec bits.ReverseBytes32. Vérifié avec Go 1.27 sur arm64."
    concept: go-unsafe-binary
  - id: c4
    type: multiple
    prompt: "Lesquels de ces usages respectent les règles de `unsafe.Pointer` ?"
    choices:
      - "h := *(*Header)(unsafe.Pointer(unsafe.SliceData(b))) après avoir vérifié len(b) >= 16"
      - "u := uintptr(unsafe.Pointer(&buf[0])) ; puis plus loin p := unsafe.Pointer(u + 4)"
      - "p := unsafe.Add(unsafe.Pointer(&buf[0]), 4)"
      - "bs := unsafe.Slice((*byte)(unsafe.Pointer(&d)), unsafe.Sizeof(d))"
    answer: [0, 2, 3]
    explanation: "Garder une adresse dans une variable uintptr est interdit : le ramasse-miettes ne voit pas ce nombre, et l'objet peut être libéré entre les deux lignes. Le calcul doit tenir dans une seule expression, ou passer par unsafe.Add. Les trois autres sont des formes documentées."
    concept: go-unsafe-rules
  - id: c5
    type: code-output
    prompt: "Qu'affiche ce programme ?"
    code: |
      package main

      import (
      	"fmt"
      	"unsafe"
      )

      func main() {
      	bs := []byte("hello")
      	s := unsafe.String(unsafe.SliceData(bs), len(bs))
      	bs[0] = 'J'
      	fmt.Println(s)
      }
    answer: "Jello"
    explanation: "unsafe.String construit une chaîne qui partage les octets de la slice, sans copie. Modifier la slice modifie la chaîne, qui devait être immuable : la documentation interdit de modifier les octets tant que la chaîne existe. string(bs) aurait copié. Vérifié avec Go 1.27."
    concept: go-unsafe-rules
  - id: c6
    type: single
    prompt: "Quand checkptr est-il actif ?"
    choices:
      - "Toujours"
      - "Avec -gcflags=-d=checkptr, et automatiquement avec -race, -msan ou -asan"
      - "Seulement avec go vet"
      - "Jamais en dehors du compilateur de Go lui-même"
    answer: 1
    explanation: "Le compilateur active checkptr quand -race, -msan ou -asan est présent, sauf s'il est fixé explicitement (cmd/compile/internal/base/flag.go). Tes tests sous -race vérifient donc déjà certaines conversions unsafe."
    concept: go-unsafe-checkptr
---

## Des millions de trames

Un nœud de Relay garde en mémoire les trames en attente d'envoi, sous forme de `Frame`. Un jour de pic, il y en a dix millions, et le processus dépasse sa limite de mémoire. Personne n'a ajouté de champ. Le problème est ailleurs : sur les 48 octets d'une `Frame`, 21 ne contiennent rien.

Pour le voir, il faut regarder la mémoire telle qu'elle est. C'est le rôle du paquet **`unsafe`**. Le livre résume son usage : comme `reflect` traduit les données **textuelles** à la frontière du programme, `unsafe` traduit les données **binaires** : système d'exploitation, réseau, fichiers à format fixe. Une étude de 2020 citée par le livre trouve `unsafe` dans 24 % de 2 438 projets Go populaires, surtout pour parler au système et au C, et souvent pour gagner en vitesse.

## Taille, position, alignement

Trois fonctions répondent à la question « comment ce type est-il rangé ? », et sont évaluées **à la compilation** (on peut les utiliser dans une constante) :

- `unsafe.Sizeof(x)` : la taille de la valeur, en octets ;
- `unsafe.Offsetof(s.f)` : la position du champ `f` depuis le début de la structure ;
- `unsafe.Alignof(x)` : l'alignement exigé.

Sizeof mesure **la valeur elle-même**, pas ce qu'elle désigne. Une slice fait toujours 24 octets sur une machine 64 bits (un pointeur, une longueur, une capacité), une chaîne 16, une map 8, quel que soit leur contenu. Un tableau, lui, est une valeur : `[10]int64` fait 80 octets.

::checkpoint{id="c2"}

Pour une structure, le livre explique la règle : le processeur lit la mémoire par blocs, et n'aime pas qu'une valeur commence dans un bloc et finisse dans le suivant. Le compilateur fait donc commencer chaque champ à une adresse **multiple de son alignement** (8 pour un `int64`, 4 pour un `uint32`, 2 pour un `uint16`, 1 pour un `bool`), en insérant du **remplissage**. Puis il arrondit la taille totale au multiple du plus grand alignement, pour qu'un tableau de ces structures reste aligné.

::checkpoint{id="c1"}

Déplace les champs de `Frame` et regarde les trous se former ou disparaître :

::visual{id="go-ch14-struct-layout"}

La règle pratique : **du plus grand alignement au plus petit**. Le livre note que c'est surtout utile dans deux cas : les programmes qui gardent de très nombreuses valeurs d'un même type, et la correspondance directe entre des octets et une structure.

> **Sous le capot :** vérifié avec Go 1.27. Sur amd64 et arm64, `Frame` occupe 48 octets ; rangée par alignement décroissant, 32. L'allocateur de Go range ensuite les objets dans des classes de taille fixes (8, 16, 24, 32, 48… octets, dans `internal/runtime/gc/sizeclasses.go`) : gagner un octet ne sert à rien, passer sous un palier, si. Le linter `fieldalignment` du dépôt `golang.org/x/tools` signale les structures qu'on peut réduire.

## Lire un format binaire

Le livre imagine un protocole de 16 octets : un entier non signé de 4 octets en big-endian, une étiquette de 10 octets, un booléen, un octet de remplissage. Et une structure Go dont la disposition en mémoire est **exactement** celle du réseau :

```go
type Data struct {
	Value  uint32   // 4 octets
	Label  [10]byte // 10 octets
	Active bool     // 1 octet
	// Go ajoute 1 octet de remplissage
}

const dataSize = unsafe.Sizeof(Data{}) // 16, calculé à la compilation
```

La version sûre lit chaque champ :

```go
func DataFromBytes(b [dataSize]byte) Data {
	d := Data{}
	d.Value = binary.BigEndian.Uint32(b[:4])
	copy(d.Label[:], b[4:14])
	d.Active = b[14] != 0
	return d
}
```

La version `unsafe` copie les 16 octets d'un coup, en faisant croire au compilateur que l'adresse du tableau est celle d'une `Data` :

```go
func DataFromBytesUnsafe(b [dataSize]byte) Data {
	data := *(*Data)(unsafe.Pointer(&b))
	if isLE {
		data.Value = bits.ReverseBytes32(data.Value)
	}
	return data
}
```

Lis la première ligne de l'intérieur vers l'extérieur : `&b` est un `*[16]byte`, converti en `unsafe.Pointer`, converti en `*Data`, puis déréférencé, ce qui copie la structure.

Reste **l'ordre des octets**. Le réseau envoie les entiers en big-endian, poids fort en premier. Presque tous les processeurs actuels sont little-endian : la valeur lue est à l'envers, d'où `bits.ReverseBytes32`.

::checkpoint{id="c3"}

Le livre détecte l'ordre de la machine dans une fonction `init`, en regardant les octets d'un `uint16` avec `unsafe`. Depuis Go 1.21, `binary.NativeEndian` permet de le faire sans `unsafe` : `binary.NativeEndian.Uint16([]byte{0x00, 0xFF}) == 0xFF00` est vrai sur une machine little-endian.

Pour une slice plutôt qu'un tableau, deux fonctions récentes évitent l'arithmétique manuelle : **`unsafe.SliceData(b)`** donne le pointeur vers le premier élément, et **`unsafe.Slice(ptr, n)`** fabrique une slice de `n` éléments à partir d'un pointeur. Mais une slice peut être trop courte : **vérifie la longueur avant de convertir**, `unsafe` ne le fera pas pour toi.

### Est-ce que ça vaut le coup ?

Le livre mesure, sur Apple M1 et Go 1.20, une version `unsafe` 2 à 2,5 fois plus rapide sur des tableaux, et une version qui renvoie une slice plus lente, car elle alloue. Sa conclusion : pour la très grande majorité des programmes, garde le code sûr.

> **Sous le capot :** vérifié avec Go 1.27 dans le conteneur des exercices (arm64), sur 1 024 en-têtes du livre : environ 2 200 ns pour les deux versions, sans différence mesurable. Le compilateur reconnaît `binary.BigEndian.Uint32` et le remplace par une seule lecture suivie d'une inversion des octets (`MOVWU` puis `REVW` sur arm64, `MOVL` puis `BSWAPL` sur amd64, visibles avec `go build -gcflags=-S`). Mesure avant de choisir `unsafe` : le gain du livre peut avoir disparu.

## Les règles du jeu

`unsafe.Pointer` est un pointeur sans type. La documentation du paquet liste **six formes** d'utilisation valides ; tout le reste est un comportement indéfini, même si ça semble marcher. Les points à retenir :

- `*T1` → `unsafe.Pointer` → `*T2` est valide si `T2` n'est pas plus grand que `T1` et que leurs dispositions sont compatibles ;
- un **`uintptr` n'est qu'un nombre**. Le ramasse-miettes ne sait pas qu'il désigne un objet : il peut le libérer, ou la pile peut être déplacée. La conversion `unsafe.Pointer` → `uintptr` → `unsafe.Pointer` doit tenir **dans une seule expression**, et ne jamais passer par une variable ;
- pour avancer dans la mémoire, préfère **`unsafe.Add(p, n)`** à l'arithmétique sur `uintptr` ;
- **`unsafe.String(ptr, n)`** et **`unsafe.StringData(s)`** convertissent entre octets et chaîne sans copie. La chaîne partage alors la mémoire de la slice, qu'il ne faut plus modifier.

::checkpoint{id="c4"}

::checkpoint{id="c5"}

### Lire un champ non exporté

Le livre montre aussi, « en dernier recours », comment combiner les deux paquets pour écrire dans un champ non exporté d'un autre paquet : `reflect` donne sa position (`FieldByName("b")` renvoie une `StructField` même pour un champ non exporté, avec son `Offset`), `unsafe.Add` calcule l'adresse, et une conversion en `*bool` donne accès au champ. Ce code dépend de détails internes d'un autre paquet : il casse sans prévenir à sa prochaine version.

## L'outil : checkptr

Le livre conseille de tester le code `unsafe` avec l'option **`-gcflags=-d=checkptr`**, qui ajoute des vérifications pendant l'exécution. Comme le détecteur de courses, il ne trouve pas tout, et il ralentit le programme.

::checkpoint{id="c6"}

> **Sous le capot :** vérifié avec Go 1.27. Sous `-race`, un `uintptr` gardé dans une variable puis reconverti fait planter le test avec « fatal error: checkptr: pointer arithmetic result points to invalid allocation ». En revanche, lire une structure sans pointeurs à une adresse non alignée ne déclenche rien : checkptr ne vérifie l'alignement que pour les types qui contiennent des pointeurs.

## Le lab

Tu vas réduire `Frame` de 48 à 32 octets sans perdre un champ (les tests le vérifient par réflexion), puis lire l'en-tête binaire de Relay de deux façons, avec `encoding/binary` et avec `unsafe`. Les tests comparent les deux sur 20 000 en-têtes aléatoires, à des adresses alignées ou non, sous `-race` donc sous checkptr.

> **Si tu viens de Java/Groovy :** la JVM ne te montre jamais la disposition d'un objet ; l'outil JOL (Java Object Layout) ou `sun.misc.Unsafe` sont ce qui s'en approche, et `Unsafe` est justement en voie de retrait au profit de l'API Foreign Function & Memory. Le `ByteBuffer` de Java, avec `order(ByteOrder.BIG_ENDIAN)`, joue le rôle de `encoding/binary`. En Go, `unsafe` fait partie de la bibliothèque standard, mais son nom suffit : un import de `unsafe` dans une revue de code mérite toujours une question.

> **Dans Laravel Go :** tu n'écriras sans doute jamais `unsafe` dans une application, mais la position des champs en mémoire y apparaît sous une forme plus sûre. La validation repère chaque champ par son adresse : « Laravel checks each field's rules in the order you write them, and matches each field pointer to its json tag name when reading input and reporting errors » ([Validation](https://laravel.com/go/docs/validation)). La documentation ne dit pas comment. Une façon de le faire sans `unsafe`, que nous avons vérifiée avec Go 1.27 : parcourir les champs de la structure avec `reflect` et comparer `v.Field(i).Addr().Interface()` au pointeur reçu, puis lire l'étiquette `json` du champ trouvé. L'adresse de `&f.Draft` moins celle de `&f` donne exactement `unsafe.Offsetof(f.Draft)`. Documentation 0.x consultée le 3 décembre 2026.

## Pièges fréquents

- **Convertir sans vérifier la longueur** : `unsafe` lit au-delà de la slice sans rien dire.
- **Oublier l'ordre des octets** : le code marche sur une machine, pas sur le réseau.
- **Garder un `uintptr` dans une variable** puis le reconvertir en pointeur.
- **Modifier les octets** d'une chaîne obtenue par `unsafe.String`.
- **Choisir `unsafe` sans benchmark** : le compilateur fait souvent aussi bien avec le code sûr.
- **Dépendre de la disposition d'un type d'un autre paquet** : elle peut changer à la prochaine version.

## À retenir

- `Sizeof`, `Offsetof`, `Alignof` : la disposition, connue à la compilation.
- Ranger les champs du plus grand alignement au plus petit réduit le remplissage.
- Octets → structure : vérifier la longueur, convertir, corriger l'ordre des octets.
- `unsafe.Add`, `Slice`, `SliceData`, `String`, `StringData` plutôt que l'arithmétique sur `uintptr`.
- Tester sous `-race`, qui active checkptr ; mesurer avant de choisir `unsafe`.

## Pour aller plus loin

- [La documentation du paquet unsafe, et ses six formes valides](https://pkg.go.dev/unsafe)
- [Le paquet encoding/binary](https://pkg.go.dev/encoding/binary)
- [Go 101 : les règles de unsafe.Pointer expliquées en détail](https://go101.org/article/unsafe.html)

> **Source :** *Learning Go*, 2e éd., chapitre 16, pages 449 à 457.
