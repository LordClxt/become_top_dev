## Contexte

Quand un job échoue, le worker de Relay le relance trois fois, quelle que soit l'erreur : un fichier de job introuvable est relu trois fois, pour rien. Les logs disent `upstream timeout`, sans préciser quel job ni à quelle tentative. Et un job qui panique arrête tout le worker, avec les autres jobs en cours.

Tu donnes à Relay un modèle d'erreurs, dans `relay.go`.

## Jalon 1 : des erreurs qui disent tout

- **`JobError{JobID, Attempt, Err}`** : `Error()` renvoie `job j1 (attempt 2): upstream timeout`, et l'erreur d'origine reste trouvable (`errors.Is`, `errors.As`).
- **`Permanent(err)`** marque une erreur comme **définitive** : `errors.Is(Permanent(err), ErrPermanent)` est vrai, mais `err` reste trouvable dans l'arbre, et le message ne change pas. `Permanent(nil)` renvoie `nil`.
- **`IsRetryable(err)`** : `false` pour `nil`, pour une erreur permanente, pour une annulation (`context.Canceled`) et pour une panique (`*PanicError`, jalon 2) ; `true` pour le reste, y compris un délai dépassé.

Pour `Permanent`, un type non exporté qui enveloppe l'erreur et dont la méthode `Is` reconnaît `ErrPermanent` fait l'affaire.

## Jalon 2 : une panique devient une erreur

**`SafeRun(ctx, fn)`** exécute `fn` et renvoie son erreur telle quelle. Si `fn` panique, il renvoie un **`*PanicError`** :

- `Value` : la valeur passée à `panic` ; `Stack` : la pile au moment de la panique (`runtime/debug.Stack()`) ;
- `Error()` renvoie `panic: <valeur>` ;
- si la valeur est une erreur (`panic(err)`, ou une erreur du runtime comme `assignment to entry in nil map`), elle reste trouvable sous le `*PanicError` ; sinon, il n'enveloppe rien.

## Jalon 3 : réessayer ce qui peut l'être

- **`Retry(ctx, jobID, attempts, fn)`** exécute `fn` avec `SafeRun`, au plus `attempts` fois (au moins une), et s'arrête au premier succès (`nil`) ou à la première erreur **non réessayable**. En cas d'échec, il renvoie **toutes** les erreurs des tentatives, chacune dans un `*JobError` avec son numéro : une ligne par tentative.
- **`RunAll(ctx, jobs, order, attempts)`** exécute chaque job dans l'ordre de `order` avec `Retry`, et regroupe les échecs ; `nil` si tous réussissent.

Lance `go test ./... -run TestM1` (puis `TestM2`, `TestM3`) pour valider jalon par jalon.

### Pour réfléchir

1. Pourquoi une panique n'est-elle pas réessayée, alors qu'un timeout l'est ?
2. Pourquoi `Permanent` enveloppe-t-elle l'erreur au lieu de la remplacer par `ErrPermanent` ?
3. Laravel Go transforme lui aussi les paniques de ses tâches en erreurs. Que perdrait-on à les laisser arrêter le worker ?
