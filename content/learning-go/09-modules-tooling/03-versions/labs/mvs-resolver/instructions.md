## Le contexte

Relay dépend de trois modules qui demandent chacun une version différente de la même bibliothèque. Quelle version sera compilée ? Pour ne plus le deviner, tu écris le calcul que fait `go` : la **sélection de version minimale** (MVS).

Le graphe est donné sous forme de map : pour chaque module à une version, la liste des exigences de son `go.mod`.

```go
g := Graph{
	{"app", ""}:       {{"a", "v1.0.0"}, {"b", "v1.0.0"}},
	{"a", "v1.0.0"}:   {{"d", "v1.1.0"}},
	{"b", "v1.0.0"}:   {{"d", "v1.2.3"}},
	{"d", "v1.1.0"}:   nil,
	{"d", "v1.2.3"}:   nil,
}
BuildList(Module{"app", ""}, g) // [app@ a@v1.0.0 b@v1.0.0 d@v1.2.3]
```

## Ta mission

Dans `semver.go` :

1. **`IsValid(v)`** : `v` suivi de trois nombres séparés par des points, **sans zéro en tête** (`v01.2.3` est invalide), puis éventuellement `-` et une pré-version : des identifiants séparés par des points, non vides, faits de lettres ASCII, de chiffres et de `-`. Un identifiant purement numérique n'a pas de zéro en tête (`v1.2.3-01` est invalide).
2. **`Compare(v, w)`** : `-1`, `0` ou `+1`. Compare les nombres **comme des nombres** (`v1.10.0` est plus récente que `v1.9.0`). À nombres égaux, une pré-version précède la version finale. Deux pré-versions se comparent identifiant par identifiant : deux nombres numériquement, un nombre avant un identifiant alphanumérique, deux identifiants alphanumériques dans l'ordre ASCII ; si tout est égal, la liste la plus courte est la plus ancienne. Une version invalide est plus ancienne que toute version valide.
3. **`CheckPath(path, version)`** : la règle d'import sémantique. À partir de `v2`, le chemin finit par `/vN`, où `N` est la majeure ; en `v0` et `v1`, pas de suffixe `/vN` du tout. Une violation renvoie une erreur qui enveloppe `ErrPathMajor` ; une version invalide renvoie une autre erreur.

Dans `mvs.go` :

4. **`BuildList(root, g, exclude...)`** :
   - parcours **toutes** les exigences atteignables depuis `root`, y compris celles de versions qui ne seront pas retenues, et garde pour chaque chemin la **plus haute** version demandée ;
   - le module principal garde toujours sa place : ignore les exigences qui visent `root.Path` ;
   - les modules peuvent former des cycles : ne visite chaque module à une version qu'une fois ;
   - une exigence vers une version de `exclude` est **ignorée** (c'est ce que fait Go depuis la 1.16) ;
   - si un module atteint n'a pas d'entrée dans `g`, renvoie une erreur `"<chemin>@<version>: missing go.mod"` qui enveloppe `ErrMissing` ;
   - le résultat commence par `root`, puis les autres modules triés par chemin.

Lance `go test ./...` pour vérifier.
