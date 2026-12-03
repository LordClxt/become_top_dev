## Hint 1
Les sentinelles sont des variables de package : `var ErrEmpty = errors.New("config: no settings")`. Parse les renvoie telles quelles (`return Config{}, ErrEmpty`), sans les recréer : l'appelant les compare avec `==`.

## Hint 2
Compte les réglages lus. Après la boucle : zéro réglage → `ErrEmpty` ; `cfg.Name` vide → `ErrNoName`. Pour le numéro de ligne, utilise l'index de `strings.Split` (`i + 1`), en comptant aussi les lignes vides et les commentaires.

## Hint 3
`Error()` : `fmt.Sprintf("line %d: %s: %q", e.Line, e.Msg, e.Text)`. Pour `workers`, `strconv.Atoi(value)` puis vérifie `n >= 1`. Pour la clé inconnue, le message est `"unknown key " + strconv.Quote(key)`.
