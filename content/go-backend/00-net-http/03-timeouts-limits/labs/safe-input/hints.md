## Hint 1
`mime.ParseMediaType` sépare le type de ses paramètres : `application/json; charset=utf-8` donne `application/json`. Puis `r.Body = http.MaxBytesReader(w, r.Body, max)` avant de créer le décodeur, et `dec.DisallowUnknownFields()`.

## Hint 2
Trie les erreurs avec `errors.As` et `errors.Is` : `*http.MaxBytesError` (413, à tester en premier), `io.EOF` (vide), `io.ErrUnexpectedEOF` (tronqué), `*json.SyntaxError`, `*json.UnmarshalTypeError` (son champ `Field`). Le champ inconnu n'a pas de type d'erreur : son message commence par `json: unknown field `.

## Hint 3
Pour refuser une seconde valeur, décode encore une fois dans `&struct{}{}` : seul `io.EOF` est acceptable. Cette seconde lecture peut aussi dépasser la limite (des espaces après la valeur) : vérifie `*http.MaxBytesError` avant de conclure à « plusieurs valeurs ».
