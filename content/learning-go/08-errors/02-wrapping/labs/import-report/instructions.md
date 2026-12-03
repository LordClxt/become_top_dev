## Le contexte

L'import nocturne de Relay lit un fichier de jobs ligne par ligne. Aujourd'hui, `Import` s'arrête à la **première** erreur, et l'enveloppe avec `%v` : l'équipe corrige une ligne, relance, découvre l'erreur suivante, et ainsi de suite. Pire, le code qui relance l'import en cas de `db timeout` ne reconnaît plus jamais l'erreur.

## Ta mission

Dans `report.go` :

1. **`validate`** doit signaler **toutes** les erreurs d'une ligne : `ErrMissingID` si `JobID` est vide, et `priority 9: <ErrPriority>` si la priorité n'est pas entre 1 et 5, en gardant `ErrPriority` dans l'arbre. Plusieurs erreurs se regroupent avec `errors.Join`.
2. **`Import`** valide puis enregistre (avec `save`) **chaque** ligne, sans s'arrêter à la première erreur. Une ligne invalide n'est pas enregistrée. Chaque erreur est enveloppée avec son numéro : `line 4: db timeout`.
   - aucune erreur : `Import` renvoie `nil` ;
   - sinon : un `*ImportError{File, Errs}` avec les erreurs des lignes, dans l'ordre.
3. **`ImportError`** : `Error()` renvoie `import jobs.csv: 2 errors` (ou `1 error`), et une méthode expose les erreurs des lignes, pour que `errors.Is(err, ErrTimeout)` trouve un timeout survenu à n'importe quelle ligne.
4. **`Flatten(err)`** renvoie les **feuilles** de l'arbre (les erreurs qui n'en enveloppent aucune), dans l'ordre d'un parcours en profondeur. Elle doit fonctionner sur n'importe quel arbre : `%w`, plusieurs `%w`, `errors.Join`, ton `ImportError`.

Lance `go test ./...` pour vérifier.
