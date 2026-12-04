## Hint 1
La cible, en trois temps :
```go
jobs, err := Decode(data)
if err != nil {
	t.Skip("erreur gérée")
}
encoded, err := Encode(jobs)
if err != nil {
	t.Fatalf("Encode(%#v) : %v", jobs, err)
}
// puis Decode(encoded), et slices.Equal(jobs, again)
```
Ne fais **pas** `t.Skip` sur l'erreur du second `Decode` : c'est justement un bug.

## Hint 2
`make([]Job, 0, count)` panique si `count` est négatif, et réserve des gigaoctets si `count` vaut 300 000 000 000. Vérifie les bornes **avant** le `make`, et enveloppe `ErrCount` avec `fmt.Errorf("%w: %d", ErrCount, count)`.

## Hint 3
`bufio.Scanner` retire un `\r` final avant le `\n`. Un nom terminé par `\r` ne survit donc pas à l'aller-retour. Une fonction `validName(name string) bool` qui refuse `\r` et `\n`, appelée par `Decode` et par `Encode`, règle le problème des deux côtés. Et retire le `strings.TrimSpace` de `Encode` : il change les noms.
