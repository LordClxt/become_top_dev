## Contexte

Avant de compiler, `go build` vérifie le graphe d'imports : un package du module qui n'existe pas, un `internal` importé de trop loin, un cycle. Puis il compile chaque package **après** ceux qu'il importe. L'équipe de Relay veut la même vérification dans sa CI, sur un graphe décrit en texte, avec des messages lisibles et un ordre de compilation stable. Tu l'écris, sans indice.

## Ta mission

Dans `graph.go` :

### `Parse(text string) ([]Package, error)`

Une ligne par package : `chemin: import import …`. Les imports sont séparés par des espaces ; la liste peut être vide (`m/x:`). Les espaces autour des éléments sont ignorés, de même que les lignes vides et celles qui commencent par `#`. Les packages sont renvoyés dans l'ordre du texte, les imports tels qu'écrits, doublons compris.

Une ligne sans `:`, avec un chemin vide ou un chemin qui contient un espace est une erreur `line N: "<ligne>": syntax error` qui enveloppe `ErrSyntax` (N compte toutes les lignes à partir de 1).

### `Check(module string, pkgs []Package) ([]string, error)`

1. **Hors du module** : un import qui n'est ni `module` ni sous `module/` est ignoré (`fmt`, `github.com/x/y`). Attention : `example.com/application` n'est pas sous `example.com/app`.
2. **Violations**, toutes collectées, puis triées par message et renvoyées avec `errors.Join` :
   - un chemin déclaré deux fois : `m/b: duplicate package` (`ErrDuplicate`) ; la première déclaration compte ;
   - un import du module qui ne correspond à aucun package : `m/a imports m/ghost: no such package` (`ErrMissing`) ;
   - un import interdit par la règle d'`internal` : `m/a imports m/b/internal/x: use of internal package not allowed` (`ErrInternal`). Le parent du **dernier** élément `internal` du chemin importé fixe la frontière : seul le code de cet arbre peut l'importer. Vérifié avec Go 1.27 : `m/b/internal/x` ne peut pas importer `m/b/internal/y/internal/z`.

   Un même import répété dans un package ne compte qu'une fois.
3. **Cycle**, seulement s'il n'y a pas de violation : parcours en profondeur, les packages par ordre de chemin, puis les imports de chacun par ordre de chemin. Au premier import qui mène à un package déjà sur la pile du parcours, renvoie le cycle depuis ce package : `m/a -> m/b -> m/c -> m/a: import cycle not allowed` (`ErrCycle`). Un package qui s'importe lui-même donne `m/self -> m/self`.
4. **Ordre de compilation**, sinon : chaque package apparaît après tous les packages du module qu'il importe ; quand plusieurs packages sont prêts, le plus petit chemin passe d'abord.

`Check` ne modifie pas les tranches reçues. Un module sans package donne une liste vide et pas d'erreur.

Les tests comparent ton ordre à une implémentation de référence sur 400 graphes aléatoires, avec ou sans cycle.
