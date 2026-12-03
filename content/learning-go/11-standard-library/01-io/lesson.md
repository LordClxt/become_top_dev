---
id: go-ch11-l01
title: "io.Reader et io.Writer : lire et écrire par petits morceaux"
source: { chapter: 13, pages: "343-348" }
duration_min: 45
concepts:
  - id: go-io-reader-writer
    label: "io.Reader et io.Writer ont chacun une seule méthode ; Read remplit une tranche fournie par l'appelant, qui contrôle ainsi la mémoire ; on traite les n octets lus avant de regarder l'erreur, et io.EOF signale la fin normale"
  - id: go-io-decorator
    label: "Les lecteurs et écrivains s'enveloppent les uns les autres (gzip.NewReader, io.LimitReader, io.TeeReader…) : chaque couche ajoute un comportement sans que le code qui lit au bout ne change"
  - id: go-io-helpers
    label: "io.Copy, io.MultiReader, io.LimitReader, io.MultiWriter et io.ReadAll couvrent les besoins courants ; io.NopCloser ajoute une méthode Close vide grâce à un type qui intègre io.Reader"
  - id: go-io-closer
    label: "io.Closer libère une ressource ; on ferme avec defer juste après l'ouverture réussie, sauf dans une boucle, où defer attendrait la fin de la fonction"
  - id: go-bufio
    label: "bufio.Reader ajoute un tampon (et Peek, qui regarde sans consommer) ; bufio.Scanner découpe une source en lignes ou en mots, avec une limite de 64 Kio par élément par défaut"
glossary:
  - term: "io.EOF"
    definition: "Erreur sentinelle renvoyée par Read quand il n'y a plus rien à lire. Ce n'est pas un échec : c'est la fin normale du flux."
  - term: "décorateur"
    definition: "Type qui enveloppe une valeur implémentant une interface, implémente la même interface et ajoute un comportement (compter, limiter, décompresser)."
  - term: "tampon"
    definition: "Zone de mémoire qui garde des octets entre la source et le code qui les utilise, pour faire moins d'appels coûteux."
visuals: [go-ch11-reader-pipeline]
labs: [go-ch11-l01-lab-import-reader]
xp: 50
checkpoints:
  - id: c1
    type: code-output
    prompt: "count regarde l'erreur avant de compter. iotest.DataErrReader renvoie les derniers octets et io.EOF dans le même appel, ce qui est permis. Qu'affiche le programme ?"
    code: |
      package main

      import (
      	"fmt"
      	"io"
      	"strings"
      	"testing/iotest"
      )

      func count(r io.Reader) int {
      	buf := make([]byte, 8)
      	total := 0
      	for {
      		n, err := r.Read(buf)
      		if err != nil {
      			return total
      		}
      		total += n
      	}
      }

      func main() {
      	fmt.Println(count(strings.NewReader("Go")))
      	fmt.Println(count(iotest.DataErrReader(strings.NewReader("Go"))))
      }
    answer: |
      2
      0
    explanation: "strings.Reader renvoie (2, nil) puis (0, io.EOF) : tout est compté. DataErrReader renvoie (2, io.EOF) en un seul appel, et count jette ces deux octets. Il faut traiter buf[:n] d'abord, puis regarder err."
    concept: go-io-reader-writer
  - id: c2
    type: single
    prompt: "Pourquoi Read prend-il une tranche `p []byte` au lieu de renvoyer `[]byte` ?"
    choices:
      - "Pour être plus rapide à écrire"
      - "Pour que l'appelant réutilise le même tampon à chaque appel : une seule allocation pour lire une source de n'importe quelle taille"
      - "Parce que Go ne peut pas renvoyer de tranche"
      - "Pour que Read puisse lire plusieurs sources à la fois"
    answer: 1
    explanation: "Mesuré dans le bac à sable, sur 1 Mio lu par blocs de 2 048 octets : 2 allocations avec un tampon réutilisé, 514 avec une API qui renverrait une nouvelle tranche à chaque appel."
    concept: go-io-reader-writer
  - id: c3
    type: code-output
    prompt: "Qu'affiche ce programme ?"
    code: |
      package main

      import (
      	"io"
      	"os"
      	"strings"
      )

      func main() {
      	r := io.MultiReader(strings.NewReader("job-1\n"), strings.NewReader("job-2\n"))
      	io.Copy(os.Stdout, io.LimitReader(r, 9))
      	os.Stdout.WriteString("|\n")
      }
    answer: |
      job-1
      job|
    explanation: "MultiReader enchaîne les deux sources, LimitReader s'arrête après 9 octets : « job-1\\n » (6 octets) puis « job » (3 octets)."
    concept: go-io-helpers
  - id: c4
    type: single
    prompt: "Une fonction parcourt 10 000 fichiers ; pour chacun, elle fait `f, err := os.Open(name)`, puis `defer f.Close()`, puis le lit. Que se passe-t-il ?"
    choices:
      - "Rien de grave : chaque defer s'exécute à la fin de l'itération"
      - "Les 10 000 fichiers restent ouverts jusqu'à la fin de la fonction : on risque « too many open files »"
      - "Le compilateur refuse defer dans une boucle"
      - "Go ferme automatiquement l'ancien fichier quand f change"
    answer: 1
    explanation: "Un defer s'exécute à la fin de la fonction, pas du tour de boucle. Ferme explicitement à la fin de chaque itération, ou déplace le corps de la boucle dans une fonction qui a son propre defer."
    concept: go-io-closer
  - id: c5
    type: single
    prompt: "Une fonction attend un io.ReadCloser, et tu n'as qu'un *strings.Reader. Que fait io.NopCloser(r) ?"
    choices:
      - "Il copie r en mémoire"
      - "Il renvoie une struct qui intègre r (ses méthodes Read sont promues) et ajoute une méthode Close qui ne fait rien"
      - "Il ferme r immédiatement"
      - "Il convertit r en *os.File"
    answer: 1
    explanation: "C'est le motif de l'intégration : `type nopCloser struct{ io.Reader }` et `func (nopCloser) Close() error { return nil }`. Utilise-le chaque fois qu'il manque une méthode pour satisfaire une interface."
    concept: go-io-helpers
---

## Pourquoi c'est important

Un client de Relay envoie une liste de jobs à importer : 2 Go, compressés. L'importeur fait `io.ReadAll`, puis découpe en lignes. Le service occupe aussitôt 2 Go de mémoire pour un seul client, puis s'arrête faute de mémoire. Et il ne sait pas lire le gzip.

Le même travail peut se faire avec quelques kilo-octets : lire par petits morceaux, décompresser au fil de l'eau, s'arrêter à une limite. En Go, ce n'est pas une bibliothèque à part : c'est le rôle de deux interfaces d'une ligne, `io.Reader` et `io.Writer`, que presque toute la bibliothèque standard implémente.

## Deux interfaces d'une méthode

```go
type Reader interface {
	Read(p []byte) (n int, err error)
}

type Writer interface {
	Write(p []byte) (n int, err error)
}
```

`Write` reçoit des octets à écrire et dit combien il en a écrit. `Read` est plus surprenant : au lieu de **renvoyer** des octets, il **remplit** la tranche `p` que tu lui donnes, avec au plus `len(p)` octets, et renvoie leur nombre `n`.

Pourquoi ? Parce que tu crées le tampon une fois et le réutilises à chaque appel. Une seule allocation suffit pour lire une source de n'importe quelle taille.

::checkpoint{id="c2"}

La boucle de lecture type, adaptée du livre :

```go
buf := make([]byte, 2048)
for {
	n, err := r.Read(buf)
	process(buf[:n]) // 1. d'abord les n octets reçus
	if err == io.EOF {
		return nil // 2. fin normale
	}
	if err != nil {
		return err // 3. vrai problème
	}
}
```

Cette boucle a une particularité : c'est l'une des rares fois où on traite les valeurs **avant** de regarder l'erreur. Un `Read` peut renvoyer des octets **et** une erreur dans le même appel, par exemple les derniers octets avec `io.EOF`.

::checkpoint{id="c1"}

`io.EOF` n'est pas un échec : il annonce la fin du flux. Une fin inattendue, au milieu d'une structure, se signale avec `io.ErrUnexpectedEOF`.

## Empiler des lecteurs

Comme `countLetters` du livre ne dépend que d'un `io.Reader`, la même fonction lit une chaîne (`strings.NewReader`), un fichier (`*os.File`), une réponse HTTP ou un fichier compressé :

```go
f, err := os.Open("jobs.txt.gz")
if err != nil {
	return err
}
defer f.Close()
gz, err := gzip.NewReader(f) // un io.Reader qui décompresse ce qu'il lit dans f
if err != nil {
	return err
}
defer gz.Close()
counts, err := countLetters(gz)
```

Chaque couche enveloppe la précédente et implémente la même interface : c'est le motif du **décorateur**. Le paquet `io` en fournit plusieurs, prêts à l'emploi :

| Fonction | Ce qu'elle renvoie |
|---|---|
| `io.Copy(dst, src)` | copie tout `src` dans `dst`, par morceaux |
| `io.MultiReader(r1, r2…)` | un lecteur qui lit `r1`, puis `r2`… |
| `io.LimitReader(r, n)` | un lecteur qui s'arrête après `n` octets |
| `io.TeeReader(r, w)` | un lecteur qui écrit dans `w` tout ce qu'il lit |
| `io.MultiWriter(w1, w2…)` | un écrivain qui écrit dans tous à la fois |
| `io.ReadAll(r)` | tout le contenu, en mémoire : pour les petites sources seulement |

Essaie-les, et regarde chaque appel à `Read` :

::visual{id="go-ch11-reader-pipeline"}

::checkpoint{id="c3"}

## Fermer ce qu'on ouvre

`io.Closer` a une seule méthode, `Close() error`. Un fichier, une connexion ou un lecteur gzip la possèdent, car ils tiennent une ressource. On ferme avec `defer`, juste après avoir vérifié l'ouverture :

```go
f, err := os.Open(name)
if err != nil {
	return err
}
defer f.Close()
```

::checkpoint{id="c4"}

`io` définit aussi des combinaisons, comme `io.ReadCloser`, `io.ReadWriter` ou `io.ReadSeeker`. Le livre conseille de les utiliser en paramètre : une fonction qui prend un `io.Reader` au lieu d'un `*os.File` dit exactement ce qu'elle fait, et accepte toutes les sources. Il note aussi un oubli de conception : le paramètre `whence` de `Seek` est un simple `int` au lieu d'un type dédié.

Quand il manque une méthode pour satisfaire une interface, on l'ajoute par intégration. C'est tout le code de `io.NopCloser` :

```go
type nopCloser struct {
	io.Reader
}

func (nopCloser) Close() error { return nil }
```

::checkpoint{id="c5"}

## Les tampons de bufio

`os.ReadFile` et `os.WriteFile` lisent et écrivent un fichier entier : bien pour un petit fichier, pas pour un gros. Pour un gros, on ouvre le fichier et on le lit avec `bufio` :

- `bufio.Scanner` découpe une source en lignes (par défaut) ou en mots. `sc.Scan()` avance, `sc.Text()` donne la ligne sans son `\n` ni un éventuel `\r`, et `sc.Err()`, **après** la boucle, dit si la lecture a échoué. Vérifié avec Go 1.27 : une ligne de 70 000 caractères donne `bufio.Scanner: token too long`, car la limite par défaut est de 64 Kio. `sc.Buffer` l'augmente ;
- `bufio.Reader` lit par grands blocs et sert ensuite les petites lectures depuis son tampon. Sa méthode `Peek(n)` regarde les `n` prochains octets sans les consommer : de quoi reconnaître un format, comme la signature gzip `0x1f 0x8b`, avant de choisir le bon lecteur.

> **Sous le capot :** mesuré dans le bac à sable avec `testing.AllocsPerRun`, sur 1 Mio lu par blocs de 2 048 octets : **2 allocations** avec un tampon réutilisé (le `strings.Reader` et le tampon), contre **514** avec une API qui renverrait une nouvelle tranche à chaque appel. Autre vérification : `io.LimitReader(io.MultiReader(a, b), 9)` lu avec un tampon de 4 octets donne exactement les appels `(4, nil)`, `(4, nil)`, `(1, nil)`, `(0, EOF)`, comme le simule le visuel. Le paquet `testing/iotest` fournit des lecteurs piégés pour tester ton code : `OneByteReader` (un octet par appel), `DataErrReader` (dernières données et `io.EOF` ensemble), `TimeoutReader` (erreur au deuxième appel), `ErrReader` (toujours une erreur).

> **Si tu viens de Java/Groovy :** `io.Reader` et `io.Writer` jouent le rôle d'`InputStream` et d'`OutputStream`, et `gzip.NewReader(f)` celui de `new GZIPInputStream(in)` : le même motif de décorateur. Mais il n'y a pas de hiérarchie de classes ni de `Reader` séparé pour les caractères : tout est octet, et le texte est de l'UTF-8. `defer f.Close()` remplace `try-with-resources`. Et la fin de flux n'est pas `-1` : c'est la valeur `io.EOF`, qu'on compare avec `==` ou `errors.Is`.

> **Dans Laravel Go :** le stockage de fichiers applique exactement ces principes. `Get` lit un fichier en entier, donc il refuse au-delà de 8 Mio avec une erreur qui correspond à `storage.ErrTooLarge`, comme dans le lab ; pour un gros fichier, `ReadStream` renvoie un `*storage.File` qui est « an io.ReadSeekCloser, so you may pass it to anything that reads an io.Reader, like csv.NewReader ». Dans l'autre sens : « Put holds the whole file in memory. For large files like videos or database exports, use WriteStream, which writes the contents of an io.Reader to storage as they arrive » ([File Storage](https://laravel.com/go/docs/filesystem)). Documentation 0.x consultée le 3 décembre 2026.

## Pièges fréquents

- **Regarder l'erreur avant les octets** dans une boucle `Read` : on perd les derniers octets.
- **`io.ReadAll` sur une source de taille inconnue** : un client peut envoyer des gigaoctets. Limite avec `io.LimitReader`.
- **`defer Close` dans une boucle** : les ressources restent ouvertes jusqu'à la fin de la fonction.
- **Oublier `sc.Err()`** après une boucle `bufio.Scanner` : une erreur de lecture ressemble alors à une fin normale.
- **Lire depuis la source après un `Peek`** : les octets regardés sont dans le tampon du `bufio.Reader`, continue avec lui.

## À retenir

- `Read` remplit ta tranche ; traite `buf[:n]`, puis l'erreur ; `io.EOF` est la fin normale.
- Empile des lecteurs et des écrivains au lieu de tout charger en mémoire.
- `io.Copy`, `MultiReader`, `LimitReader`, `TeeReader`, `MultiWriter` couvrent l'essentiel.
- Ferme avec `defer` juste après l'ouverture, sauf dans une boucle.
- `bufio.Scanner` pour les lignes, `bufio.Reader.Peek` pour regarder sans consommer.

## Pour aller plus loin

- [La documentation du paquet io](https://pkg.go.dev/io)
- [La documentation de bufio.Scanner](https://pkg.go.dev/bufio#Scanner)
- [Le paquet testing/iotest](https://pkg.go.dev/testing/iotest)

> **Source :** *Learning Go*, 2e éd., chapitre 13, pages 343 à 348.
