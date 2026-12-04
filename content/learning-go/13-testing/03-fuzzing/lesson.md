---
id: go-ch13-l03
title: "Le fuzzing : laisser la machine chercher les entrées qui cassent"
source: { chapter: 15, pages: "410-417" }
duration_min: 50
concepts:
  - id: go-fuzz-target
    label: "Une cible de fuzz est une fonction FuzzXxx(f *testing.F) : f.Add fournit des graines, et f.Fuzz reçoit une fonction dont les paramètres après *testing.T ont exactement les types des graines"
  - id: go-fuzz-property
    label: "Les entrées étant aléatoires, la cible ne connaît pas le résultat attendu : elle vérifie des propriétés vraies pour toute entrée (pas de panique, une erreur propre, un aller-retour identique)"
  - id: go-fuzz-corpus
    label: "Sans -fuzz, go test exécute les graines et les fichiers de testdata/fuzz/FuzzXxx comme des sous-tests ; chaque entrée qui a fait échouer le fuzzer y est écrite et devient un test de non-régression"
  - id: go-fuzz-findings
    label: "Le fuzzing trouve surtout ce qu'on n'imagine pas : une taille venue de l'entrée et jamais bornée, un nombre négatif, une normalisation (\\r, espaces) qui casse l'aller-retour"
glossary:
  - term: "fuzzing"
    definition: "Technique de test qui génère un grand nombre d'entrées en modifiant des exemples, pour trouver celles que le code gère mal."
  - term: "graine"
    definition: "Entrée d'exemple donnée au fuzzer avec f.Add ou un fichier de testdata/fuzz. Le fuzzer la modifie pour en fabriquer d'autres. En anglais : seed."
  - term: "corpus"
    definition: "Ensemble des entrées connues d'une cible : les graines, plus celles que le fuzzer a jugées intéressantes ou qui ont fait échouer la cible."
  - term: "propriété d'aller-retour"
    definition: "Règle selon laquelle encoder puis décoder une valeur redonne la même valeur. En anglais : round trip."
visuals: []
labs: [go-ch13-l03-lab-fuzz-the-batch]
xp: 70
checkpoints:
  - id: c1
    type: code-output
    prompt: "Le fichier dit que le nombre de lignes est -1, et ParseData réserve la place avec make. Qu'affiche ce programme ?"
    code: |
      package main

      import "fmt"

      func main() {
      	defer func() { fmt.Println("recovered:", recover()) }()
      	count := -1 // lu dans le fichier
      	out := make([]string, 0, count)
      	fmt.Println(len(out))
      }
    answer: |
      recovered: runtime error: makeslice: cap out of range
    explanation: "Une capacité négative fait paniquer make à l'exécution. C'est la deuxième trouvaille du fuzzer dans le livre, avec l'entrée []byte(\"-1\")."
    concept: go-fuzz-findings
  - id: c2
    type: single
    prompt: "Une cible commence par `f.Add(3, \"send-email\")`. Quelle signature doit avoir la fonction passée à f.Fuzz ?"
    choices:
      - "func(t *testing.T, data []byte)"
      - "func(t *testing.T, n int, s string)"
      - "func(n int, s string) error"
      - "func(f *testing.F, n int, s string)"
    answer: 1
    explanation: "Après le *testing.T, les paramètres reprennent exactement les types, l'ordre et le nombre des valeurs passées à Add. Le compilateur ne le vérifie pas : une erreur apparaît à l'exécution."
    concept: go-fuzz-target
  - id: c3
    type: code-output
    prompt: "Le fuzzer du livre a trouvé l'entrée `\"1\\n\\r\\r\"`. Qu'affiche ce programme, qui découpe en lignes cette entrée puis sa version ré-encodée ?"
    code: |
      package main

      import (
      	"bufio"
      	"fmt"
      	"strings"
      )

      func lines(s string) []string {
      	var out []string
      	sc := bufio.NewScanner(strings.NewReader(s))
      	for sc.Scan() {
      		out = append(out, sc.Text())
      	}
      	return out
      }

      func main() {
      	fmt.Printf("%q\n", lines("1\n\r\r"))  // l'entrée trouvée
      	fmt.Printf("%q\n", lines("1\n\r\n"))  // ToData de ["\r"]
      }
    answer: |
      ["1" "\r"]
      ["1" ""]
    explanation: "Le Scanner retire un \\r placé juste avant la fin de ligne. La ligne \"\\r\" lue la première fois ne survit pas au ré-encodage : la propriété d'aller-retour est violée. Vérifié avec Go 1.27."
    concept: go-fuzz-property
  - id: c4
    type: single
    prompt: "Tu lances `go test ./...`, sans -fuzz. Que devient FuzzParseData ?"
    choices:
      - "Il est ignoré"
      - "Il tourne comme un test ordinaire, sur les graines de f.Add et les fichiers de testdata/fuzz/FuzzParseData, chacun dans un sous-test"
      - "Il fuzze pendant 10 secondes"
      - "Il échoue, car -fuzz est obligatoire"
    answer: 1
    explanation: "Vérifié avec Go 1.27 : go test -v affiche FuzzParseData/seed#0, seed#1, puis un sous-test par fichier du corpus, nommé comme le fichier. Les entrées trouvées deviennent ainsi des tests de non-régression."
    concept: go-fuzz-corpus
  - id: c5
    type: multiple
    prompt: "Quelles vérifications peut faire une cible qui fuzze un décodeur de lots de jobs ?"
    choices:
      - "Decode ne panique jamais"
      - "Decode(data) renvoie exactement trois jobs"
      - "Si Decode accepte data, Decode(Encode(jobs)) redonne jobs"
      - "Le premier job s'appelle send-email"
    answer: [0, 2]
    explanation: "Les entrées sont aléatoires : seules les propriétés vraies pour toutes les entrées ont un sens. Un nombre de jobs ou un nom précis dépend de l'entrée."
    concept: go-fuzz-property
---

## Toute donnée est suspecte

Relay reçoit des lots de jobs en fichier texte. Le format est simple : une ligne avec le nombre de jobs, puis une ligne par job. Tes tests de table couvrent 100 % du code : un lot normal, un fichier vide, un nombre illisible, des lignes manquantes. Tout passe.

Un jour, un client envoie un fichier dont la première ligne est `300000000000`. Le service réserve de la place pour 300 milliards de jobs et le conteneur est tué, faute de mémoire. Personne n'avait pensé à ce cas, et c'est le problème : **on ne peut pas penser à tout**.

Le livre part de là. Une donnée peut être malveillante, corrompue pendant le transport ou sur disque, ou simplement interprétée autrement par un autre développeur. Les tests unitaires vérifient les cas auxquels tu as pensé. Le **fuzzing** cherche les autres.

## L'idée : muter des exemples

Tu donnes au fuzzer quelques entrées correctes, les **graines**. Il les modifie sans arrêt (il ajoute des octets, en retire ou en change) et appelle ton code avec chaque variante. Il observe aussi quelles branches chaque variante exécute. Quand une variante fait passer le code par un chemin nouveau, il la garde dans son corpus et la modifie à son tour. C'est ainsi qu'il atteint des recoins que des entrées purement aléatoires ne toucheraient jamais.

Dès qu'une entrée fait échouer la cible, il la **réduit** au plus petit exemple qui échoue encore, et l'écrit sur le disque.

## Le code du livre

```go
func ParseData(r io.Reader) ([]string, error) {
	s := bufio.NewScanner(r)
	if !s.Scan() {
		return nil, errors.New("empty")
	}
	count, err := strconv.Atoi(s.Text())
	if err != nil {
		return nil, err
	}
	out := make([]string, 0, count)
	for i := 0; i < count; i++ {
		if !s.Scan() {
			return nil, errors.New("too few lines")
		}
		out = append(out, s.Text())
	}
	return out, nil
}
```

Le test de table du livre couvre ce code à 100 %. La cible de fuzz :

```go
func FuzzParseData(f *testing.F) {
	f.Add([]byte("3\nhello\ngoodbye\ngreetings\n"))
	f.Add([]byte("0\n"))
	f.Fuzz(func(t *testing.T, in []byte) {
		out, err := ParseData(bytes.NewReader(in))
		if err != nil {
			t.Skip("handled error")
		}
		roundTrip := ToData(out)
		out2, err := ParseData(bytes.NewReader(roundTrip))
		if diff := cmp.Diff(out, out2); diff != "" {
			t.Error(diff)
		}
	})
}
```

Les règles :

- le nom commence par **`Fuzz`**, le seul paramètre est un **`*testing.F`** ;
- **`f.Add`** ajoute une graine. Les types permis sont les entiers, les flottants, `bool`, `string` et `[]byte` ;
- **`f.Fuzz`** reçoit la fonction à appeler pour chaque entrée : un `*testing.T`, puis des paramètres qui reprennent **exactement** les types des graines.

::checkpoint{id="c2"}

## Que vérifier quand on ne connaît pas la réponse ?

Une entrée générée n'a pas de « résultat attendu ». La cible vérifie donc des **propriétés**, vraies pour toutes les entrées. Le livre en utilise deux :

1. **pas de panique** : une entrée invalide doit donner une erreur, pas un crash ;
2. **l'aller-retour** : si `ParseData` accepte une entrée, reconvertir le résultat en octets puis le relire doit redonner la même chose.

Le `t.Skip` sur l'erreur est important. Une entrée refusée proprement n'est pas un bug. Mais ne saute pas une erreur sur la **deuxième** lecture : c'est justement le signe que l'encodeur et le décodeur ne s'entendent pas.

::checkpoint{id="c5"}

D'autres propriétés utiles : deux implémentations qui doivent donner le même résultat (une version rapide et une version simple), une fonction idempotente (`Normalize(Normalize(x)) == Normalize(x)`), ou un résultat qui reste dans ses bornes.

## Les trois trouvailles du livre

`go test -fuzz=FuzzParseData` lance le fuzzer. Il tourne jusqu'à trouver une erreur ou jusqu'à ce que tu l'arrêtes ; `-fuzztime=30s` fixe une durée. Le livre le lance trois fois, et trouve trois bugs.

**1. `300000000000`.** Le programme veut réserver 300 milliards de chaînes et il est tué. Correction : borner le nombre (`if count > 1000`).

**2. `-1`.**

::checkpoint{id="c1"}

Correction : refuser les nombres négatifs. Ces deux bugs ont la même cause : **une taille lue dans l'entrée est utilisée sans être bornée**. C'est l'une des trouvailles les plus fréquentes du fuzzing, et une vraie faille de sécurité : un attaquant peut faire tomber le service avec un fichier de quelques octets.

**3. Une ligne qui ne contient que `\r`.**

::checkpoint{id="c3"}

Le décodeur et l'encodeur ne traitent pas `\r` de la même façon. Un test écrit à la main ne l'aurait presque jamais cherché.

> **Sous le capot :** vérifié avec Go 1.27, dans le bac à sable des exercices (1 CPU, 512 Mo). Le fuzzer a trouvé l'entrée `"1\n\r\r"` en moins de 2 secondes de fuzzing. La compilation instrumentée prend une quinzaine de secondes en plus. Le nom du fichier écrit commence par `b605c41104bf41a2`, comme dans le livre : il est dérivé du contenu de l'entrée réduite. Les entrées « intéressantes » qui n'ont rien cassé restent dans le cache de Go (`$GOCACHE/fuzz`), pas dans ton dépôt.

## Le corpus : chaque bug devient un test

Quand la cible échoue, le fuzzer écrit l'entrée dans **`testdata/fuzz/FuzzParseData/`**, dans un fichier comme celui-ci :

```
go test fuzz v1
[]byte("-1")
```

Commite ce fichier. Il devient un **test de non-régression** : chaque `go test`, même sans `-fuzz`, rejoue les graines et tout ce répertoire.

::checkpoint{id="c4"}

`go test -run=FuzzParseData/b605c41104bf41a2` relance une seule entrée, pour déboguer.

Trois limites à connaître :

- **un seul** test à la fois : si `-fuzz` correspond à deux cibles, Go 1.27 refuse avec « -fuzz matches more than one fuzz test » ;
- le fuzzing consomme beaucoup de mémoire et de disque. Le livre prévient qu'il peut réclamer plusieurs gigaoctets ;
- ne rien trouver ne prouve rien : cela veut seulement dire que le fuzzer n'a rien trouvé pendant ce temps.

> **Si tu viens de Java/Groovy :** la « propriété vraie pour toute entrée » est celle des tests de propriétés de jqwik ou de junit-quickcheck : `@Property` et `@ForAll` génèrent des valeurs, et le framework réduit le contre-exemple. Le fuzzing guidé par la couverture existe sur la JVM avec Jazzer. En Go, tout est dans `testing` et `go test`, sans dépendance. Le bug de `\r` te parlera si tu as déjà lu sous Linux un CSV écrit sous Windows.

> **Dans Laravel Go :** le framework applique la même méfiance aux corps de requête et les lit avant ton code : « Laravel reads the request's body before your handler runs, so a body that's malformed or too large fails before your code sees it » ([Handlers](https://laravel.com/go/docs/handlers)). Il ne protège pas pour autant tes propres formats : un fichier importé, un message de file d'attente ou un cookie restent à toi. La documentation des cookies le rappelle : « Visitors can read and modify an unencrypted cookie, so always treat its value as untrusted input » ([Cookies](https://laravel.com/go/docs/cookies)). Documentation 0.x consultée le 3 décembre 2026.

## Pièges fréquents

- **Utiliser une taille lue dans l'entrée** (`make`, une boucle, une allocation) sans borne minimale ni maximale.
- **Vérifier un résultat précis** dans une cible : seules les propriétés générales tiennent.
- **Sauter toutes les erreurs** avec `t.Skip`, y compris celles de l'aller-retour.
- **Ne pas commiter `testdata/fuzz`** : le bug corrigé peut revenir sans que personne le voie.
- **Normaliser d'un seul côté** (`TrimSpace` dans l'encodeur, `\r` retiré par le décodeur) : l'aller-retour casse.

## À retenir

- `FuzzXxx(f *testing.F)`, `f.Add(graines…)`, `f.Fuzz(func(t *testing.T, …))` avec les mêmes types.
- Des propriétés, pas des valeurs : pas de panique, une erreur propre, un aller-retour identique.
- `go test -fuzz=FuzzXxx -fuzztime=30s` cherche ; `go test` rejoue graines et `testdata/fuzz`.
- Toute taille lue dans une entrée doit être bornée avant de servir.

## Pour aller plus loin

- [Le tutoriel officiel sur le fuzzing](https://go.dev/doc/tutorial/fuzz)
- [La documentation du fuzzing en Go](https://go.dev/doc/security/fuzz/)
- [La documentation de testing.F](https://pkg.go.dev/testing#F)

> **Source :** *Learning Go*, 2e éd., chapitre 15, pages 410 à 417.
