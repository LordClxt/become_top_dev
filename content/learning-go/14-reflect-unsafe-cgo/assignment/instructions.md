# Les exercices du livre : un validateur par étiquettes, des octets bien rangés, une bibliothèque C

Le chapitre se termine par trois exercices, un par outil. Les tests sont lancés avec `go test -race`, qui active aussi checkptr.

## Exercice 1 : un validateur de longueur par réflexion (`validate.go`)

Écris `ValidateStringLength(v any) error`, le validateur minimal que demande le livre :

- `v` est une structure, ou un pointeur non nil vers une structure. Sinon, renvoie `ErrNotStruct` (sans paniquer) ;
- pour chaque champ **de texte** (kind `string`, types nommés compris) qui porte une étiquette `minStrlen:"N"`, exporté **ou non** (la réflexion permet de lire un champ non exporté, pas de l'écrire), vérifie que sa longueur (en octets, comme `len`) est au moins `N`. Sinon, une `*LengthError{Field, Min, Got}` ;
- une étiquette qui n'est pas un entier positif ou nul donne une `*TagError` ;
- les autres champs sont ignorés ;
- réunis **toutes** les erreurs avec `errors.Join`, dans l'ordre des champs, et renvoie `nil` si tout est valide.

## Exercice 2 : la disposition d'OrderInfo (`orders.go`)

Le livre demande d'afficher la taille et la position de chaque champ de son `OrderInfo`, puis d'écrire `SmallOrderInfo`, avec les mêmes champs rangés pour occuper le moins de mémoire possible.

- Écris `Layout(v any) (Report, bool)`, qui décrit le type structure de `v` (ou du pointeur `v`) : sa taille, et pour chaque champ son nom, sa position et sa taille, plus le total du **remplissage**. Les tests comparent ton rapport à `unsafe.Sizeof` et `unsafe.Offsetof`, mais tu peux l'écrire sans `unsafe` : `reflect.StructField` connaît sa position. `ok` vaut `false` pour tout autre type.
- Réordonne `SmallOrderInfo` : les tests attendent les mêmes champs, avec une taille de 40 octets.

## Exercice 3 : appeler une bibliothèque C (`calc.go`)

Le livre fournit une petite bibliothèque C, `mini_calc`, à appeler depuis Go. Les exercices tournent sans réseau : `minicalc.h` et `minicalc.c` en fournissent une du même genre. Ne les modifie pas.

- `Apply(op byte, a, b float64) (float64, error)` appelle `mc_apply`, qui écrit le résultat à l'adresse que tu lui donnes et renvoie un code. Traduis `MC_DIV_BY_ZERO` en `ErrDivByZero` et `MC_UNKNOWN_OP` en `ErrUnknownOp`.
- `Sum(values []float64) float64` appelle `mc_sum` en lui prêtant la slice **sans la copier** : les tests vérifient que `Sum` n'alloue pas.
