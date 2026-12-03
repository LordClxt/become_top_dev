## Contexte

Le chapitre 9 de *Learning Go* se termine par trois exercices sur un programme qui lit des salariés dans un fichier CSV et les valide. Le code fonctionne, mais sa gestion d'erreurs est à refaire : il s'arrête à la première erreur, et rien ne permet de la reconnaître sans lire son texte. Tu fais les trois exercices, avec des tests, et tu répares aussi la lecture du CSV, qui avale les erreurs.

## Ta mission

Dans `employees.go` :

| Élément | Rôle |
|---|---|
| `ErrInvalidID` (exercice 1) | une sentinelle, message `invalid ID`, pour un ID qui ne respecte pas le format (`validID`) |
| `EmptyFieldError` (exercice 2) | un type d'erreur avec le nom du champ vide ; `Error()` renvoie `empty field Title` |
| `ValidateEmployee(e)` (exercice 3) | renvoie **toutes** les erreurs du salarié, regroupées, ou `nil` |
| `Report(e)` | une ligne par problème, pour le rapport de fin d'import |
| `LoadCSV(r)` | lit les salariés après l'en-tête, sans avaler les erreurs |

### Règles de validation

- `ID` vide : `*EmptyFieldError{Field: "ID"}` (et **pas** `ErrInvalidID`) ; `ID` mal formé : une erreur qui enveloppe `ErrInvalidID` et cite l'ID, par exemple `invalid ID: "nope"`.
- `FirstName`, `LastName`, `Title` vides : un `*EmptyFieldError` chacun.
- Les erreurs sont dans cet ordre : ID, FirstName, LastName, Title.

### Report

- aucun problème : `["ab12-345: ok"]` ;
- sinon une ligne par erreur, dans l'ordre : `x-1: invalid ID` si l'erreur est (ou enveloppe) `ErrInvalidID`, `x-1: missing Title` pour un `*EmptyFieldError`. Utilise `errors.Is` et `errors.As` (ou `AsType`), jamais le texte des messages.

### LoadCSV

- un fichier vide renvoie aucun salarié et `nil` ;
- une erreur de lecture renvoie `nil` et l'erreur enveloppée avec le numéro de l'enregistrement : `record 3: …` (l'en-tête est l'enregistrement 1). L'appelant doit pouvoir tester `errors.Is(err, csv.ErrFieldCount)`.

Lance `go test ./...` pour vérifier.

### Pour réfléchir

1. Pourquoi `ErrInvalidID` est-il une sentinelle, et le champ vide un type d'erreur ?
2. Comment `Report` parcourt-il les erreurs regroupées par `errors.Join` ? Pourquoi pas avec `errors.Unwrap` ?
