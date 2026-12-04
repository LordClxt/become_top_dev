# Durcir le CSV du livre pour les rapports de Relay

L'équipe d'exploitation veut ses rapports de jobs en CSV, et veut pouvoir en réimporter. Le paquet `csvx` reprend **le code du livre** (pages 442 à 445) : il passe l'exemple `name,age,has_pet`. Sur un vrai rapport, il panique dès le premier fichier vide, ne connaît que `int`, `string` et `bool`, et ajoute les lignes importées à la suite des anciennes.

## Ce que tu dois faire, dans `csvx.go`

Garde les signatures de `Marshal` et `Unmarshal`, les erreurs déclarées en haut du fichier et `ParseError`.

1. **Les colonnes.** Chaque champ **exporté** donne une colonne, dans l'ordre des champs. Son nom est la valeur de l'étiquette `csv:"..."`, ou le **nom du champ** s'il n'a pas d'étiquette. `csv:"-"` et les champs non exportés n'ont pas de colonne.
2. **Les types.** `string`, `bool`, tous les entiers signés et non signés, `float32` et `float64` (écrits avec `strconv.FormatFloat(f, 'g', -1, bits)`), les types nommés selon leur kind, et un **pointeur** vers l'un d'eux : `nil` s'écrit `""`, et une cellule vide se relit `nil`. Un autre kind renvoie une erreur qui enveloppe `ErrUnsupported`.
3. **Marshal** renvoie l'en-tête puis une ligne par élément. Une slice vide donne l'en-tête seul. Si `v` n'est pas une slice de structures : `ErrBadTarget`.
4. **Unmarshal** :
   - `v` doit être un pointeur non nil vers une slice de structures, sinon `ErrBadTarget` ; aucune ligne du tout : `ErrNoHeader` ;
   - les colonnes de l'en-tête peuvent être **dans n'importe quel ordre** ; une colonne inconnue est ignorée, une colonne absente laisse le champ à zéro ;
   - le contenu précédent de la slice est **remplacé** ;
   - une ligne qui n'a pas autant de cellules que l'en-tête renvoie une `*ParseError` avec `Line` et `ErrFieldCount` ; une conversion ratée, une `*ParseError` avec `Line`, `Column` et l'erreur de `strconv`. `Line` compte à partir de 1, l'en-tête étant la ligne 1.
5. **Jamais de panique**, quelle que soit l'entrée.

Les tests reprennent l'exemple du livre, puis un rapport de jobs avec tous les types, les erreurs et un aller-retour `Marshal` puis `Unmarshal`.
