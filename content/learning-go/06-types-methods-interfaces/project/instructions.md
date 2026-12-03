## Contexte

La boucle principale de Relay fait tout elle-même : elle relance un job trois fois s'il échoue, écrit des logs avant et après, vérifie les arguments de certains types de jobs, et tient le statut à jour avec des entiers. Chaque nouveau besoin ajoute un `if` dans la boucle. Tu la découpes en pièces qui se composent, avec les outils de ce module.

## Jalon 1 : l'état d'un job

```go
type State int
```

- Constantes, dans cet ordre, avec iota : `StateUnknown` (la valeur zéro), `StatePending`, `StateRunning`, `StateSucceeded`, `StateFailed`.
- `String()` : `"unknown"`, `"pending"`, `"running"`, `"succeeded"`, `"failed"`, et `"State(9)"` hors liste.
- `ParseState(s)` lit les quatre états valides (pas `unknown`), sans tenir compte de la casse ; sinon `StateUnknown` et une erreur qui cite le texte avec `%q`.
- `IsTerminal()` : vrai pour `StateSucceeded` et `StateFailed`.
- `CanTransition(to)` : les seules transitions permises sont pending → running, running → succeeded, running → failed, et failed → pending (une relance).

## Jalon 2 : des exécuteurs

```go
type Job struct {
	ID   string
	Kind string
	Args map[string]string
}

type Executor interface {
	Execute(job Job) error
}
```

- `ExecutorFunc` : un type fonction `func(Job) error` qui satisfait `Executor`.
- `WithRetry(next, attempts)` : un `Executor` qui appelle `next` jusqu'à `attempts` fois au total, s'arrête au premier succès, et renvoie la dernière erreur. `attempts < 1` compte comme 1.
- `WithLogging(next, log)`, où `log` est une `func(string)` : écrit `start <id>` avant, puis `end <id>: ok` ou `end <id>: <message d'erreur>` après, et renvoie le résultat de `next` tel quel.
- `Chain(base, decorators...)`, où chaque décorateur est une `func(Executor) Executor` : le **premier** décorateur de la liste est le plus **extérieur**. `Chain(e, a, b)` vaut `a(b(e))`.

## Jalon 3 : une validation optionnelle

```go
type Validator interface {
	Validate(job Job) error
}
```

Certains exécuteurs savent vérifier un job avant de l'exécuter. C'est une **interface optionnelle** : `Run(e, job)` teste si `e` est aussi un `Validator`.

- `Run(e, job) (State, error)` : si `e` est un `Validator` et que `Validate` renvoie une erreur, `Run` renvoie `StateFailed` et cette erreur **sans exécuter** le job. Sinon il exécute : `StateFailed` et l'erreur en cas d'échec, `StateSucceeded` et une erreur **nil** en cas de succès.
- Les décorateurs de `WithRetry` et `WithLogging` ne doivent **pas masquer** la validation : un exécuteur décoré satisfait aussi `Validator`, et délègue à l'exécuteur enveloppé s'il en est un (sinon, il accepte le job).
- Chaque décorateur a une méthode `Unwrap() Executor` qui renvoie l'exécuteur enveloppé.

Ne modifie que `relay.go`.
