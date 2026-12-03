---
id: go-ch08-l01
title: "Les erreurs sont des valeurs"
source: { chapter: 9, pages: "227-234" }
duration_min: 40
concepts:
  - id: go-error-interface
    label: "error est une interface à une méthode, Error() string ; une fonction signale un échec en renvoyant une erreur non nil en dernière valeur, et des valeurs zéro pour le reste"
  - id: go-golden-path
    label: "Le traitement d'erreur est indenté dans un if, le chemin normal ne l'est pas : on lit le « chemin doré » en descendant la marge gauche"
  - id: go-error-messages
    label: "Un message d'erreur commence par une minuscule, sans ponctuation finale ni retour à la ligne, parce qu'il sera souvent préfixé par un autre"
  - id: go-sentinel-error
    label: "Une erreur sentinelle (var ErrX = errors.New(...), au niveau du package) signale un état précis sans détail ; elle fait partie de l'API publique, et on la compare à la variable, jamais au texte"
  - id: go-custom-error-type
    label: "Un type d'erreur (struct avec une méthode Error) transporte des détails exploitables par l'appelant (ligne, champ, statut) ; la fonction renvoie quand même le type error"
glossary:
  - term: "erreur sentinelle"
    definition: "Variable de package, créée une seule fois, qui désigne un état précis (io.EOF, sql.ErrNoRows). L'appelant la reconnaît par identité."
  - term: "chemin doré"
    definition: "La suite d'instructions exécutée quand tout se passe bien. En Go, elle reste à gauche ; les cas d'erreur sont dans des if indentés qui sortent tôt."
  - term: "type d'erreur"
    definition: "Type à soi qui satisfait error et porte des champs (ligne, champ, statut) que l'appelant peut lire."
visuals: []
labs: [go-ch08-l01-lab-config-loader]
xp: 40
checkpoints:
  - id: c1
    type: code-output
    prompt: "Deux erreurs créées avec le même texte. Qu'affiche ce code ?"
    code: |
      e1 := errors.New("queue full")
      e2 := errors.New("queue full")
      fmt.Println(e1 == e2, e1.Error() == e2.Error())
    answer: "false true"
    explanation: "errors.New renvoie un pointeur vers une nouvelle struct à chaque appel : deux interfaces qui contiennent deux pointeurs différents ne sont pas égales. Seul le texte est identique. C'est pourquoi une erreur qu'on veut reconnaître est créée une seule fois, dans une variable de package."
    concept: go-sentinel-error
  - id: c2
    type: single
    prompt: "Quel message d'erreur respecte les conventions de Go ?"
    choices:
      - "\"Failed to open the configuration file.\""
      - "\"open relay.conf: permission denied\""
      - "\"ERROR: could not open file\\n\""
      - "\"Error opening file!\""
    answer: 1
    explanation: "Minuscule, sans ponctuation finale ni retour à la ligne, et préfixé par l'opération : le message sera souvent intégré à un autre (« load config: open relay.conf: permission denied »), et une majuscule ou un point au milieu de la chaîne se lisent mal."
    concept: go-error-messages
  - id: c3
    type: single
    prompt: "Le parseur de configuration de Relay doit signaler une ligne mal formée, et l'éditeur veut surligner la ligne fautive. Que renvoyer ?"
    choices:
      - "Une sentinelle ErrSyntax : l'éditeur lira le numéro de ligne dans le message"
      - "Un type d'erreur SyntaxError avec un champ Line, renvoyé comme error"
      - "Une fonction qui renvoie *SyntaxError plutôt que error, pour que l'appelant ait les champs directement"
      - "Une panique, puisque le fichier est invalide"
    answer: 1
    explanation: "Une sentinelle ne porte aucun détail, et lire un numéro dans un texte est fragile. Un type d'erreur porte Line ; la fonction déclare quand même error, pour pouvoir renvoyer d'autres erreurs et éviter le piège de l'interface non nil (module 6)."
    concept: go-custom-error-type
  - id: c4
    type: code-output
    prompt: "io.EOF est une sentinelle qui ne signale pas un échec. Qu'affiche ce code ?"
    code: |
      r := strings.NewReader("go")
      buf := make([]byte, 4)
      n, err := r.Read(buf)
      fmt.Println(n, err)
      n, err = r.Read(buf)
      fmt.Println(n, err == io.EOF)
    answer: |
      2 <nil>
      0 true
    explanation: "Le premier Read lit les deux octets disponibles. Le second n'a plus rien à lire et renvoie io.EOF : ce n'est pas un échec, c'est l'état « fin des données ». Une sentinelle signale un état où l'on ne peut pas continuer, pas forcément une panne."
    concept: go-sentinel-error
---

## Pourquoi c'est important

Le planificateur de Relay lit un fichier de configuration au démarrage. Un matin, il refuse de démarrer, et le log dit seulement : `Error!`. Quelle ligne ? Quel champ ? Le fichier est-il vide, mal formé, ou illisible ? Personne ne peut le dire sans relancer le programme dans un débogueur.

À l'inverse, un autre programme compare le texte des erreurs : `if err.Error() == "config is empty"`. Un collègue corrige une faute d'orthographe dans le message, et le cas « fichier vide » n'est plus reconnu.

En Go, une erreur est une **valeur ordinaire**. On peut lui donner un message utile, la reconnaître sans lire son texte, et y ranger les détails dont l'appelant a besoin. Ce module explique comment, à commencer par les bases.

## Le type error

`error` est une interface prédéclarée, avec une seule méthode :

```go
type error interface {
	Error() string
}
```

Tout type qui a cette méthode est une erreur. Par convention, une fonction qui peut échouer renvoie une `error` en **dernière** valeur : `nil` si tout s'est bien passé (c'est la valeur zéro d'une interface), une erreur sinon. Les autres valeurs renvoyées sont alors en général leur valeur zéro :

```go
func Load(path string) (Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Config{}, err
	}
	return Parse(string(data))
}
```

Le livre donne deux raisons de préférer des valeurs aux exceptions. Une exception ajoute des chemins d'exécution invisibles dans la signature. Et comme le compilateur exige que chaque variable soit lue, une erreur renvoyée doit être traitée, ou ignorée explicitement avec `_`.

## Le chemin doré

Regarde la marge gauche de `Load` : elle se lit de haut en bas comme le scénario normal (lire le fichier, l'analyser). Chaque cas d'erreur est un `if` indenté qui **sort tout de suite**. On n'écrit pas de `else` après un `return` :

```go
data, err := os.ReadFile(path)
if err != nil {
	return Config{}, err // cas d'erreur : indenté, sort tôt
}
// chemin doré : continue à gauche
```

## Créer une erreur simple

- `errors.New("queue is full")` crée une erreur dont le message est fixe ;
- `fmt.Errorf("job %s: priority %d out of range", id, p)` construit le message avec les verbes de `Printf`.

Le message commence par une **minuscule**, sans point final ni retour à la ligne : il sera souvent placé derrière un autre (`start scheduler: load config: …`).

::checkpoint{id="c1"}

::checkpoint{id="c2"}

## Les erreurs sentinelles

Certaines erreurs désignent un **état précis** que l'appelant doit pouvoir reconnaître : `io.EOF` (plus rien à lire), `sql.ErrNoRows` (aucune ligne), `zip.ErrFormat` (ce n'est pas un ZIP). On les déclare une fois, au niveau du package, avec un nom qui commence par `Err` (sauf `io.EOF`, exception historique) :

```go
var ErrEmpty = errors.New("config: no settings")

if err == config.ErrEmpty {
	// démarrer avec la configuration par défaut
}
```

Deux règles :

- on la reconnaît **par identité** (la variable), jamais par son texte ;
- elle fait partie de ton **API publique** : une fois publiée, tu dois la garder dans toutes les versions compatibles. N'en crée une que si l'appelant doit vraiment distinguer ce cas, et si aucun détail n'est nécessaire.

::checkpoint{id="c4"}

## Les types d'erreur

Quand l'appelant a besoin de **détails**, une sentinelle ne suffit pas. On déclare un type :

```go
type SyntaxError struct {
	Line int
	Text string
}

func (e *SyntaxError) Error() string {
	return fmt.Sprintf("line %d: expected key=value, got %q", e.Line, e.Text)
}

func Parse(text string) (Config, error) { // error, pas *SyntaxError
	// …
	return Config{}, &SyntaxError{Line: i + 1, Text: line}
}
```

L'appelant lira `Line` grâce à `errors.As` (leçon 3). Deux règles, déjà vues au module 6 :

- la fonction déclare le type de retour **`error`**, pas `*SyntaxError`, pour pouvoir renvoyer d'autres erreurs et ne pas lier l'appelant à ton type ;
- en cas de succès, elle renvoie **`nil` littéralement**, jamais une variable `*SyntaxError` qui vaut nil : l'interface ne serait pas nil.

Choisis un récepteur pointeur pour `Error` et renvoie toujours des pointeurs (`&SyntaxError{…}`) : chaque erreur est une valeur distincte, et l'appelant cherchera toujours le même type, `*SyntaxError`.

::checkpoint{id="c3"}

> **Sous le capot :** le code de `errors.New` tient en une ligne, `return &errorString{text}`, et son commentaire précise : « Each call to New returns a distinct error value even if the text is identical ». C'est ce pointeur qui rend chaque erreur unique. Dans le bac à sable du cours (Go 1.27), `testing.AllocsPerRun` mesure 1 allocation pour `errors.New(…)`, 0 pour renvoyer une sentinelle déjà créée, et 2 pour `fmt.Errorf("job %d: queue full", 42)`. Pour une erreur renvoyée des milliers de fois par seconde (un `io.EOF` à chaque fin de lecture), la sentinelle est donc aussi la solution la plus économe.

> **Si tu viens de Java/Groovy :** pas de `throw`, pas de `try/catch`, pas d'exceptions vérifiées : une erreur est une valeur de retour, et le `if err != nil` remplace le `catch`. Une sentinelle joue le rôle d'une exception sans champ que l'on attrape par sa classe (`catch (EOFException e)`), un type d'erreur celui d'une exception avec des champs. Deux différences de taille : rien ne remonte tout seul (chaque fonction décide de renvoyer, d'envelopper ou de traiter l'erreur), et une erreur n'a **pas de pile d'appels** par défaut. Le contexte, on l'ajoute soi-même en enveloppant (leçon 2).

> **Dans Laravel Go :** la documentation reprend exactement ce choix : « For a failure that needs no details, declare a sentinel error with errors.New. For a failure that carries details, like the reason a card was declined, define a type with an Error method. » Elle montre `var ErrBelowMinimum = errors.New(…)` et un `*DeclinedError` avec un champ `Reason`. Un détail montre ce que le framework ajoute : ses messages d'exemple commencent par une majuscule et finissent par un point (« The amount is below the minimum. »), parce que le message de l'erreur qui choisit le statut HTTP est affiché à l'utilisateur ; le contexte ajouté autour reste dans les logs ([Error Handling](https://laravel.com/go/docs/errors)). Documentation 0.x consultée le 3 décembre 2026.

## Pièges fréquents

- **Comparer le texte d'une erreur** : il change au premier correctif de message.
- **Recréer la sentinelle à chaque appel** (`return errors.New("not found")` puis `err == ErrNotFound`) : jamais égal.
- **Ignorer une erreur sans le dire** : écris `_ =` explicitement si c'est voulu, et commente pourquoi.
- **Renvoyer un `*MonErreur` nil dans un `error`** : l'erreur n'est pas nil (module 6).
- **Un message vague** (`"error"`, `"failed"`) : dis quelle opération a échoué et sur quelle donnée.

## À retenir

- `error` est une interface à une méthode ; `nil` signifie « pas d'erreur ».
- Le chemin doré reste à gauche, les erreurs sortent tôt.
- Messages en minuscules, sans ponctuation finale.
- Sentinelle pour un état précis sans détail, type d'erreur pour des détails.
- La fonction renvoie toujours `error`, et `nil` littéralement en cas de succès.

## Pour aller plus loin

- [Le blog Go : Error handling and Go](https://go.dev/blog/error-handling-and-go)
- [Le blog Go : Errors are values](https://go.dev/blog/errors-are-values)
- [Go Code Review Comments : Error Strings](https://go.dev/wiki/CodeReviewComments#error-strings)

> **Source :** *Learning Go*, 2e éd., chapitre 9, pages 227 à 234.
