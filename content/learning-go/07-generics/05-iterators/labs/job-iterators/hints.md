## Hint 1
Un `iter.Seq[V]` est une simple fonction `func(yield func(V) bool)`. Pour `Backward`, écris la boucle `for i := r.n - 1; i >= 0; i--` et appelle `yield` sur chaque job. Que faire quand `yield` renvoie `false` ?

## Hint 2
Les adaptateurs renvoient une nouvelle fonction qui parcourt `seq` avec `for v := range seq`, et appelle son propre `yield`. Dès que ce `yield` renvoie `false`, fais `return` : la boucle `range seq` s'arrête, ce qui renvoie `false` à `seq`. Pour `Take`, compte les valeurs transmises et sors **juste après** la `n`-ième, avant de demander la suivante.

## Hint 3
`Zip` :
```go
next, stop := iter.Pull(b)
defer stop()
for x := range a {
	y, ok := next()
	if !ok || !yield(x, y) {
		return
	}
}
```
Le `defer stop()` libère `b` que la boucle se termine, s'arrête sur `break` ou que `a` soit la plus courte.
