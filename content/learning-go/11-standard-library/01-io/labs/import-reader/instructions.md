## Le contexte

Les clients de Relay envoient des listes de jobs à importer : un identifiant par ligne, parfois compressées avec gzip, parfois énormes. L'importeur actuel lit tout avec `io.ReadAll`, ne sait pas lire le gzip, et compte mal les octets reçus. Tu le réécris en **composant des `io.Reader`** : chaque étape enveloppe la précédente, et rien n'est chargé en entier.

## Ta mission

Dans `importer.go` :

1. **`CountingReader`** compte tous les octets lus, **y compris ceux qui arrivent avec une erreur** : un `Read` peut renvoyer `n > 0` et `io.EOF` en même temps.
2. **`Open(r)`** regarde les deux premiers octets **sans les consommer** : s'ils valent `0x1f 0x8b` (la signature gzip), il renvoie un lecteur qui décompresse ; sinon un lecteur sur le texte tel quel. Une source vide ou d'un seul octet est du texte. Une erreur de lecture de la source est renvoyée. Fermer le résultat ne ferme **pas** `r`.
3. **`ReadJobs(r, max)`** renvoie les identifiants, sans les espaces autour (y compris un `\r` final), en ignorant les lignes vides et celles qui commencent par `#`. Si la source contient **plus** de `max` octets, renvoie une erreur qui enveloppe `ErrTooLarge`, sans lire beaucoup plus loin que la limite. Une erreur de lecture n'est jamais avalée.
4. **`Archive(dst, log, r)`** copie `r` à la fois dans `dst` et dans `log`, et renvoie le nombre d'octets copiés.

Les tests utilisent `testing/iotest`, qui fournit des lecteurs difficiles : un octet à la fois, données et `io.EOF` ensemble, erreur au deuxième appel.

Lance `go test ./...` pour vérifier.
