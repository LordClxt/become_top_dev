## Contexte

Relay exécute les jobs dans l'ordre d'arrivée. Ce matin, une alerte de sécurité (priorité 1) a attendu vingt minutes derrière trois cents rapports PDF (priorité 5). L'équipe veut :

- une **file de priorité** réutilisable pour les jobs, mais aussi pour les relances planifiées et les webhooks ;
- des outils pour **regrouper** les jobs par file et les **découper** en lots ;
- un moyen de **vider la file par lots** de façon paresseuse, pour envoyer les jobs aux workers sans tout charger d'un coup.

Tu travailles dans `relay.go`. Les tests déclarent leur propre type `Job` : ton code ne doit dépendre d'aucun type de job précis.

## Jalon 1 : une file de priorité générique

```go
func NewPriorityQueue[T any](less func(a, b T) bool) *PriorityQueue[T]
```

- `less(a, b)` vaut `true` si `a` doit sortir **avant** `b` : la même file sert de file min, de file max ou de file sur des structs.
- `Push(v)`, `Pop() (T, bool)`, `Peek() (T, bool)` et `Len() int`. Sur une file vide, `Pop` et `Peek` renvoient la valeur zéro et `false`.
- `Push` et `Pop` en **O(log n)** : un test compte les appels à `less`. Utilise un **tas binaire** rangé dans un slice : le parent de l'indice `i` est `(i-1)/2`, ses enfants `2i+1` et `2i+2`.

## Jalon 2 : regrouper et découper

- `GroupBy(items, key)` renvoie une `map[K][]T` : les éléments par clé, dans leur ordre d'origine. Une liste vide donne une map vide, pas `nil`.
- `Partition(items, keep)` renvoie deux slices : les éléments qui vérifient `keep`, puis les autres.
- `Batch(items, size)` renvoie des paquets de `size` éléments au plus ; `size < 1` compte comme 1. Les paquets **ne partagent pas** la mémoire de `items` : ajouter à un paquet ne doit rien écraser.

## Jalon 3 : des itérateurs

- `(q *PriorityQueue[T]) Drain() iter.Seq[T]` retire un élément par tour de boucle, par ordre de priorité. Après un `break`, les éléments non lus **restent dans la file**.
- `Batches(seq, size) iter.Seq[[]T]` regroupe les valeurs de **n'importe quelle** séquence par paquets de `size`, le dernier pouvant être incomplet. Il ne lit **pas plus de valeurs que nécessaire** : si la boucle s'arrête après deux paquets de 4, la source n'a fourni que 8 valeurs. Chaque paquet est un nouveau slice.

Combinés, ils donnent l'envoi par lots : `for lot := range Batches(q.Drain(), 50) { workers.Send(lot) }`.

Lance `go test ./... -run TestM1` (puis `TestM2`, `TestM3`) pour valider jalon par jalon.

### Pour réfléchir

1. Pourquoi la file prend-elle une fonction `less` plutôt que d'exiger `T cmp.Ordered` ?
2. Dans `Pop`, pourquoi remettre à zéro la case libérée du slice avant de le raccourcir ?
3. Avec `Batches(q.Drain(), 4)` et un `break` après le premier lot, combien de jobs restent dans la file ? Pourquoi est-ce exactement ce qu'on veut ?
