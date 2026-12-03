## Hint 1
Le constructeur reçoit déjà les trois dépendances : il suffit de les ranger dans la struct, puis de remplacer dans `Retry` chaque usage global par le champ correspondant. `LoggerFunc` suit le motif `http.HandlerFunc` de la leçon.

## Hint 2
`func (f LoggerFunc) Log(msg string) { f(msg) }`. Dans `Retry` : `j, ok := s.store.Get(id)`, puis les deux cas d'erreur, puis la mise à jour, `s.store.Save(j)`, et seulement si l'enregistrement a réussi, `s.log.Log(fmt.Sprintf(…))`.

## Hint 3
`MemStore` : une struct avec un champ `jobs map[string]Job`, créé par `NewMemStore` avec `make`. `Save` et `Get` ont un récepteur pointeur, ce qui fait de `*MemStore` (et non `MemStore`) un `JobStore`. Une map de structs stocke des copies : modifier le `Job` renvoyé par `Get` ne change pas le stockage tant qu'on n'a pas appelé `Save`.
