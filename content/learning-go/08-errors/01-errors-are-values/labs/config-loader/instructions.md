## Le contexte

Le planificateur de Relay lit sa configuration au démarrage. Aujourd'hui, `Parse` renvoie `errors.New("Error!")` pour tout problème : impossible de savoir si le fichier est vide, s'il manque un réglage ou quelle ligne est fausse. L'outil de déploiement veut **réagir différemment** selon le cas, et l'éditeur veut **surligner la ligne fautive**.

## Le format

```text
# commentaire
name = relay-eu
workers = 8
queue = mail
```

- Une ligne par réglage, `key=value`, espaces autour de la clé et de la valeur ignorés.
- Lignes vides et lignes qui commencent par `#` ignorées.
- Clés connues : `name` (obligatoire), `workers` (entier positif, 4 par défaut), `queue` (`default` par défaut).

## Ta mission

Dans `config.go` :

1. Déclare deux **sentinelles** :
   - `ErrEmpty` (`"config: no settings"`) : aucun réglage dans le texte (vide ou seulement des commentaires) ;
   - `ErrNoName` (`"config: name is required"`) : des réglages, mais pas de `name`.
2. Complète `SyntaxError` : sa méthode `Error` renvoie `line 2: expected key=value: "workers 4"` (le texte est entre guillemets, avec `%q`).
3. Réécris `Parse` pour renvoyer un `*SyntaxError` (avec la ligne, à partir de 1, et le texte de la ligne sans espaces autour) quand :
   - une ligne n'a pas de `=` ou a une clé vide : `expected key=value` ;
   - `workers` n'est pas un entier `>= 1` : `workers must be a positive integer` ;
   - la clé est inconnue : `unknown key "color"`.

En cas d'erreur, `Parse` renvoie `Config{}`. En cas de succès, une erreur `nil`.

Garde le chemin doré à gauche : chaque cas d'erreur sort tout de suite avec `return`.

Lance `go test ./...` pour vérifier.
