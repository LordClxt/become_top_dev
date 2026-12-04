# Envelopper la bibliothèque C de Relay

Avant d'être réécrit en Go, Relay utilisait **textlib**, une petite bibliothèque C maison (`textlib.h`, `textlib.c`). Une partie de l'équipe veut s'en débarrasser ; en attendant, d'autres services en dépendent, et il faut l'appeler depuis Go **sans fuite de mémoire et sans enfreindre les règles de cgo**.

Les fichiers `textlib.h`, `textlib.c` et `live.go` sont fournis : ne les modifie pas. `clib.go` contient déjà le préambule cgo (`import "C"`). Les tests sont en Go pur (un fichier `_test.go` ne peut pas utiliser cgo) : ils comparent tes fonctions aux paquets de la bibliothèque standard.

## Ce que tu dois faire, dans `clib.go`

1. **`Checksum(data []byte) uint32`** appelle `tl_adler32`. Passe-lui l'adresse du premier octet de la slice (sans copie) et sa longueur. Une slice vide ou `nil` doit fonctionner.
2. **`Upper(s string) string`** appelle `tl_upper_dup`. Elle reçoit une chaîne C : convertis `s` avec `C.CString`, qui alloue avec `malloc`, et libère-la avec `C.free`. Le résultat est alloué **par textlib** : copie-le en chaîne Go avec `C.GoString`, puis rends-le avec `tl_free`, jamais avec `C.free`. Les tests vérifient avec `Live()` qu'aucun bloc de textlib ne reste alloué.
3. **`Each(values []int32, f func(int32) bool) int`** appelle `tl_each`, qui rappelle la fonction Go **`goVisit`** pour chaque valeur. Une fonction Go (`f`) ne peut pas être passée à C : enveloppe-la dans un **`cgo.Handle`**, passe le handle à C sous forme de `C.uintptr_t`, et supprime-le après l'appel. Dans `goVisit`, retrouve `f` à partir du handle, appelle-la, et renvoie 1 pour continuer, 0 pour arrêter.

Les tests vérifient aussi que deux `Each` imbriqués fonctionnent : chaque appel doit avoir son propre handle.
