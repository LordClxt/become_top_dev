## Hint 1
Pour `Backoff`, écris la suite attendue à la main : 100 ms, 200 ms, 400 ms… La septième tentative attend 6,4 s, la huitième atteindrait 12,8 s et reste donc à 10 s. Teste aussi 0 et une valeur négative.

## Hint 2
Le stub de file :
```go
type QueueStub struct {
	enqueue func(ctx context.Context, j Job) (string, error)
	get     func(ctx context.Context, id string) (Job, error)
}

func (q QueueStub) Enqueue(ctx context.Context, j Job) (string, error) { return q.enqueue(ctx, j) }
func (q QueueStub) Get(ctx context.Context, id string) (Job, error)    { return q.get(ctx, id) }
```
Dans le cas « créé », envoie un payload et une priorité non nuls, et compare le job reçu par `enqueue` au job attendu.

## Hint 3
Pour l'ordre de `Take`, mets en file des priorités comme 1, 5, 5, 0 et vérifie l'ordre des identifiants obtenus : `job-2`, `job-3`, `job-1`, `job-4`. Pour la concurrence, `sync.WaitGroup` et sa méthode `Go` lancent les goroutines ; le détecteur fait le reste.
