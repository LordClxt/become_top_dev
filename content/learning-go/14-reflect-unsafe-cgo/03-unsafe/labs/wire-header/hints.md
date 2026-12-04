## Hint 1
Le remplissage vient de l'alignement : un `uint64` commence à une adresse multiple de 8, un `uint32` de 4, un `uint16` de 2. Range les champs du plus grand alignement au plus petit : d'abord les deux champs de 8 octets, puis celui de 4, ceux de 2, et enfin les `bool`. La taille totale est arrondie au multiple de 8 supérieur.

## Hint 2
Pour détecter l'ordre de la machine sans `init` : `binary.NativeEndian` (Go 1.21) lit un entier dans l'ordre de la machine. `binary.NativeEndian.Uint16([]byte{0x00, 0xFF}) == 0xFF00` est vrai sur une machine little-endian. Calcule-le une fois, dans une variable de paquet.

## Hint 3
Vérifie la longueur **avant** toute conversion : `unsafe` ne vérifie rien, et lirait au-delà de la slice. Puis `h := *(*Header)(unsafe.Pointer(unsafe.SliceData(b)))` copie les 16 octets, et `bits.ReverseBytes16/32/64` remet `Magic`, `Length` et `ID` à l'endroit. `binary.BigEndian.AppendUint16`, `AppendUint32` et `AppendUint64` écrivent sans allouer quand `dst` a la capacité.
