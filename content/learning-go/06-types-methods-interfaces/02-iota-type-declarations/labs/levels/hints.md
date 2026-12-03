## Hint 1
Commence par le bloc const : si `LevelDebug` vaut 0, la valeur zéro d'un `Level` est debug. Une ligne `LevelUnknown Level = iota` en tête du bloc règle la question, les autres lignes suivent sans expression.

## Hint 2
Pour `String`, un `switch` sur `l`, puis `fmt.Sprintf("Level(%d)", int(l))` pour le reste : la conversion `int(l)` évite que `fmt` rappelle `String` à l'infini. Pour `ParseLevel`, normalise avec `strings.ToLower(strings.TrimSpace(s))` puis compare aux noms.

## Hint 3
`Enabled` : `l != LevelUnknown && min != LevelUnknown && l >= min`. `Has` : `p&q == q` (toutes les permissions de `q` sont dans `p`). `String` des permissions : parcours `[]Perm{PermRead, PermWrite, PermAdmin}`, garde celles que `p` contient, et assemble les noms avec `strings.Join(names, "|")`.
