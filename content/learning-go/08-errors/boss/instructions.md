## Contexte

Tu as utilisé `errors.Is`, `errors.AsType` et `errors.Join` tout au long du module. Pour être sûr de comprendre l'arbre d'erreurs, rien ne vaut de les **réécrire**. L'outil de diagnostic de Relay a aussi besoin de deux fonctions que la bibliothèque standard ne fournit pas : parcourir tout l'arbre, et l'afficher.

Interdiction d'importer le package `errors` dans `xerr.go` (un test le vérifie). `fmt`, `strings` et `iter` sont autorisés.

## Ta mission

Dans `xerr.go` :

| Fonction | Rôle |
|---|---|
| `All(err) iter.Seq[error]` | parcourt l'arbre en profondeur : le nœud, puis chacun de ses enfants dans l'ordre ; rien pour `nil` |
| `Is(err, target) bool` | se comporte **exactement** comme `errors.Is` |
| `AsType[E error](err) (E, bool)` | se comporte **exactement** comme `errors.AsType` |
| `Join(errs ...error) error` | se comporte comme `errors.Join` : `nil` sans erreur non nil, messages séparés par `\n`, `Unwrap() []error` sans les `nil` |
| `Format(err) string` | une ligne par nœud, indentée de deux espaces par niveau : `<type>: <message>` (le type avec `%T`), les retours à la ligne du message remplacés par ` \| ` ; chaîne vide pour `nil` |

Exemple de `Format` :

```text
*fmt.wrapError: top: a | w: c
  *lab.joined: a | w: c
    *errors.errorString: a
    lab.wrapper: w: c
      *errors.errorString: c
```

### Ce que « exactement » veut dire

Lis la documentation de `errors.Is` et `errors.AsType` (`go doc errors.Is`) : tout y est. En particulier :

- un enfant `nil` (un `Unwrap() error` qui renvoie `nil`, un `nil` dans un `Unwrap() []error`) termine la branche ;
- `Is` utilise `==` **et** une éventuelle méthode `Is(error) bool` de chaque nœud, et ne panique **jamais**, même si la cible ou un nœud est d'un type non comparable ;
- `AsType` utilise une assertion de type **et** une éventuelle méthode `As(any) bool` de chaque nœud, à qui il passe un `*E` ;
- `Is(nil, nil)` est vrai.

Un test compare tes fonctions à celles de la bibliothèque standard sur 3 000 arbres aléatoires (`%w`, plusieurs `%w`, `Join`, types à soi, méthodes `Is` et `As`, types non comparables).

Pas d'indice pour ce boss. Lance `go test ./...` pour vérifier.
