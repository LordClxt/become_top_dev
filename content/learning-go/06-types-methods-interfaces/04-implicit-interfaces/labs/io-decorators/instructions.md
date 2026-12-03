## Contexte

Le rapport nocturne de Relay doit pouvoir partir vers un fichier, une réponse HTTP ou un tampon de test. Il faut aussi mesurer la taille des fichiers d'import lus, et préfixer chaque ligne des logs d'un worker par son nom. Plutôt que d'écrire une fonction par cas, on écrit des **décorateurs** : des types qui enveloppent un `io.Reader` ou un `io.Writer` et en sont un eux-mêmes.

## Ta mission

Dans `decorators.go` :

- `NewCountingReader(r)` renvoie un `*CountingReader` qui lit dans `r` et compte les octets lus. `Count()` renvoie le total.
- `NewUpperWriter(w)` renvoie un `*UpperWriter` qui écrit dans `w` le texte reçu, en majuscules.
- `NewPrefixWriter(w, prefix)` renvoie un `*PrefixWriter` qui écrit `prefix` au **début de chaque ligne**. Attention : une ligne peut arriver en plusieurs appels à `Write`, et un appel peut contenir plusieurs lignes. Le préfixe s'écrit quand le premier octet d'une ligne arrive, jamais pour une ligne vide finale qui n'a pas commencé.

Le contrat d'`io.Writer` : `Write(p)` renvoie le nombre d'octets **de p** qui ont été traités (`len(p)` si tout va bien), pas le nombre d'octets écrits en dessous, et une erreur non nil si ce nombre est inférieur à `len(p)`.

Dans `report.go`, `WriteReport` doit écrire dans le `io.Writer` reçu, pas ailleurs : une ligne par job, au format `j1 done 120ms`.

Ne modifie que `decorators.go` et `report.go`.
