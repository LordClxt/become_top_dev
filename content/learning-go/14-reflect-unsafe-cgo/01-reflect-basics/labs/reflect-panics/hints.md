## Hint 1
`reflect.TypeOf(&w).NumField()` panique : le type est `*Worker`, de kind `Pointer`, et seul un type de kind `Struct` a des champs. Passe d'abord du pointeur à la valeur pointée avec `Elem()`, et seulement s'il n'est pas nil.

## Hint 2
`Value.IsNil` panique sur un `int`, une `string` ou une structure. Le livre écrit `hasNoValue` avec `IsValid()` puis un `switch` sur le kind : `Pointer`, `Slice`, `Map`, `Func`, `Chan` et `Interface` sont les seuls kinds qui peuvent être nil.

## Hint 3
`Reset` : un champ non exporté se lit par réflexion, mais `Set` et `SetZero` le refusent ; vérifie `sf.IsExported()` (ou `CanSet()`). `Redact` : `Type.Name()` donne le **nom** du type (`Token`), `Type.Kind()` sa **nature** (`string`).
