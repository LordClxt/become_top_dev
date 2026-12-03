## Le contexte

Relay a deux packages : `jobs` (le type `Job` et sa validation) et `queue` (la file d'attente). Le codec qui encode les jobs pour la sauvegarde vit déjà dans `queue/internal/codec`, car seul `queue` en a besoin.

Mais `go test ./...` refuse de compiler :

```
package lab/jobs
	imports lab/queue from jobs.go
	imports lab/jobs from queue.go: import cycle not allowed
```

Quelqu'un a ajouté à `Job` une méthode `Submit(q *queue.Queue)` « pour le confort », et une méthode `String` qui réutilise le codec de la file. Résultat : `jobs` importe `queue`, qui importe `jobs`. Et `jobs` importe un package `internal` qui ne lui appartient pas.

## Ta mission

1. **Casse le cycle.** `jobs` ne doit plus rien importer de `lab/queue`. Supprime `Submit` : l'appelant écrit déjà `q.Push(j)`, qui fait la même chose dans le bon sens.
2. **Respecte `internal`.** `Job.String()` ne doit plus utiliser `lab/queue/internal/codec`. Elle renvoie `j1 (P2)` pour `Job{ID: "j1", Priority: 2}`. Le format des logs n'a pas à suivre celui de la sauvegarde. Les méthodes exportées de `Job` doivent être exactement `String` et `Validate`.
3. **Documente.** Chaque package a un commentaire qui commence par `Package jobs ` ou `Package queue `. Chaque identifiant exporté (variable, type, fonction, méthode) a un commentaire qui commence par son nom.

`queue` continue à utiliser son codec interne pour `Snapshot` (`j1|2`). Tu modifies seulement `jobs/jobs.go` et `queue/queue.go`.

Lance `go test ./...`. Des tests lisent ton code source : les imports de chaque package et les commentaires de documentation, avec le même outil que `go doc`.
