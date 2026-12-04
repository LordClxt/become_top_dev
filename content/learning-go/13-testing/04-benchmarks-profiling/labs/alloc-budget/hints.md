## Hint 1
Le benchmark :
```go
func BenchmarkSummary(b *testing.B) {
	jobs := make([]Job, 50)
	for i := range jobs {
		jobs[i] = Job{ID: 1000 + i, Name: fmt.Sprintf("job-%d", i)}
	}
	b.ReportAllocs()
	for b.Loop() {
		Summary(jobs)
	}
}
```

## Hint 2
Chaque `s += …` crée une nouvelle chaîne, et `fmt.Sprintf` en crée une autre, plus ses arguments convertis en `any`. Un `strings.Builder` écrit dans un seul tableau d'octets, et `String()` le renvoie sans copie.

## Hint 3
Calcule d'abord une taille suffisante (`len(j.Name) + 28` par job couvre `", #"`, 20 chiffres au plus et `" [x]"`), puis `b.Grow(size)`. Pour les nombres, `var num [20]byte` puis `b.Write(strconv.AppendInt(num[:0], int64(j.ID), 10))` : `num` reste sur la pile.
