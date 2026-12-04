# L'en-tête binaire de Relay : remplissage, ordre des octets et unsafe

Les nœuds de Relay se passent des trames sur TCP. Deux problèmes sont remontés :

- un nœud garde des millions de `Frame` en file d'attente, et sa mémoire explose. Sur ses 48 octets, une bonne partie n'est que du **remplissage** ;
- le décodage des en-têtes de 16 octets apparaît dans les profils, et quelqu'un propose « de le faire avec unsafe, comme dans le livre ».

Les tests sont lancés avec `go test -race`, qui active aussi **checkptr** : une conversion `unsafe.Pointer` invalide fait planter le test.

## Ce que tu dois faire

**Dans `frame.go` :** réordonne les champs de `PackedFrame` pour qu'elle garde **exactement** les champs de `Frame` (mêmes noms, mêmes types) avec le plus petit `unsafe.Sizeof` possible. Ne touche pas à `Frame`.

**Dans `header.go` :** l'en-tête fait 16 octets, entiers en **big-endian** :

| Octets | Champ | Type |
|---|---|---|
| 0-1 | Magic | uint16 |
| 2 | Version | uint8 |
| 3 | Flags | uint8 |
| 4-7 | Length | uint32 |
| 8-15 | ID | uint64 |

La structure `Header` est déjà rangée pour avoir exactement cette disposition en mémoire. Écris :

1. `ParseHeader(b []byte) (Header, error)` avec `encoding/binary`, sans `unsafe` ;
2. `ParseHeaderUnsafe(b []byte) (Header, error)` qui copie les 16 octets d'un coup dans une `Header` avec `unsafe.Pointer` (et `unsafe.SliceData`), puis remet les entiers dans l'ordre de la machine si elle est little-endian. Pas de `encoding/binary` dans cette fonction ;
3. `AppendHeader(dst []byte, h Header) []byte`, qui ajoute les 16 octets à la suite de `dst`.

Les deux lectures renvoient `ErrShort` si `b` a moins de 16 octets, doivent donner le même résultat sur 20 000 en-têtes aléatoires (y compris à des adresses non alignées), et aucune des trois fonctions ne doit allouer.
