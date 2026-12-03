## Contexte

Relay range les identifiants des jobs déjà vus dans un arbre binaire de recherche, et compte les jobs traités par worker. Les deux types ont été écrits avec des récepteurs valeur : l'arbre panique dès qu'on lui demande s'il est vide, et le compteur reste à zéro.

## Ta mission

`IntTree` : l'arbre vide est un `*IntTree` **nil**, et toutes les méthodes doivent fonctionner dessus.
- `Insert(v)` ajoute `v` sans doublon et renvoie l'arbre ; dans un arbre non vide, elle modifie l'arbre sur place et renvoie **la même racine**.
- `Contains(v)`, `Len()`, et `InOrder()` (les valeurs dans l'ordre croissant).

`Tally` : `Record(worker)` compte un job de plus, `Count(worker)` et `Total()` lisent les comptes. Un `Tally` zéro doit être prêt à l'emploi.

Ne modifie que `tree.go`.
