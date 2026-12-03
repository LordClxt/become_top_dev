## Contexte

Le chapitre 10 de *Learning Go* se termine par trois exercices : publier un module `Add` en v1.0.0, ajouter sa documentation en v1.0.1, puis le rendre générique en v2.0.0. Le bac à sable n'a pas de réseau, donc pas de dépôt ni d'étiquettes : tu simules la publication avec des **`replace` vers des répertoires**. Le module `lab` joue le rôle de Relay, qui utilise ta bibliothèque.

```
go.mod          module lab, ton application
totals.go       le code de Relay qui utilise add
add/go.mod      module example.com/add (la v1)
add/add.go
add/v2/go.mod   la v2, dans un sous-répertoire comme le conseille le livre
add/v2/add.go
```

## Ta mission

1. **v1.0.1, la documentation** (`add/add.go`). Ajoute un commentaire de package qui commence par `Package add `, et un commentaire pour `Add` qui commence par `Add ` et contient un lien vers `https://www.mathsisfun.com/numbers/addition.html`. Utilise la syntaxe des liens de go doc : `[texte]` dans la phrase, et `[texte]: URL` sur une ligne à part, en fin de commentaire. **Ne change pas la signature** de `Add(a, b int) int` : une version corrective ne casse rien.
2. **v2.0.0, le générique** (`add/v2`). Corrige le `go.mod` : une v2 a un chemin qui finit par `/v2`. Puis écris :
   - `Number`, une contrainte qui accepte tous les types entiers et flottants, **y compris les types définis** à partir d'eux, comme `type Celsius float32` ;
   - `Add[T Number](a, b T) T` ;
   - les mêmes commentaires de documentation, plus un pour `Number`.

   Le livre utilise `golang.org/x/exp/constraints`, inaccessible sans réseau : écris la contrainte toi-même.
3. **Le go.mod de `lab`** requiert `example.com/add v1.0.1` et `example.com/add/v2 v2.0.0`, chacun avec son `replace` vers son répertoire.
4. **`totals.go`**. `JobCount` garde la v1. `Revenue` et `AvgLatency` passent à la v2, sans conversion en `int` : aujourd'hui, `AvgLatency(1.5, 2.0)` renvoie `1.5` au lieu de `1.75`.

## Comment c'est vérifié

`go test ./...` à la racine. Les tests :

- appellent les deux versions de `Add`, y compris avec `Celsius` et un `uint8` qui déborde ;
- lisent les **informations de build du binaire de test** (`debug.ReadBuildInfo`) pour vérifier les versions requises ;
- lisent les deux `go.mod` et les commentaires de documentation avec `go/doc`.

Si tu vois `finding module for package example.com/add/v2` suivi d'une erreur réseau, c'est que le `go.mod` de `lab` ne requiert pas encore la v2 : sans `require` ni `replace`, Go essaie de la télécharger.
