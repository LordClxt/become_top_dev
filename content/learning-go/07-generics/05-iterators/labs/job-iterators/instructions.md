## Le contexte

Relay garde l'historique des derniers jobs soumis dans un anneau (`Ring`) de taille fixe : quand il est plein, un nouveau job écrase le plus ancien. Le tableau de bord veut parcourir cet historique (du plus ancien au plus récent, ou l'inverse), le filtrer, le transformer et l'associer à d'autres données, **sans copier l'anneau dans un slice à chaque fois**.

`NewRing`, `Push` et `Len` sont fournis. Le job de position `i` (0 = le plus ancien) est `r.buf[(r.start+i)%len(r.buf)]`.

## Ta mission

Dans `ring.go` :

1. `All() iter.Seq2[int, Job]` : la position et le job, du plus ancien au plus récent.
2. `Backward() iter.Seq[Job]` : les jobs du plus récent au plus ancien.

Dans `seq.go`, des adaptateurs génériques qui fonctionnent sur **n'importe quelle** séquence, y compris infinie :

3. `Filter(seq, keep)` : ne garde que les valeurs acceptées.
4. `Map(seq, f)` : transforme chaque valeur.
5. `Take(seq, n)` : les `n` premières valeurs au plus, sans demander la `n+1`-ième.
6. `Zip(a, b)` : les paires `(a₁, b₁), (a₂, b₂)…`, jusqu'à la fin de la plus courte.

Règles à respecter, toutes vérifiées par les tests :

- un itérateur qui reçoit `false` de `yield` s'arrête **immédiatement** (sinon : panique au premier `break`) ;
- `Filter`, `Map` et `Take` sont **paresseux** : ils ne produisent rien avant la boucle, et seulement ce qui est demandé ;
- `Zip` ne peut pas parcourir deux séquences avec deux `range` imbriqués : utilise `iter.Pull` sur `b`, et appelle `stop` dans **tous** les cas.

Lance `go test ./...` pour vérifier.

## Pour aller plus loin

Écris `Chunk[V any](seq iter.Seq[V], size int) iter.Seq[[]V]`, qui regroupe les valeurs par paquets, et compare avec `slices.Chunk`, qui ne fonctionne que sur un slice.
