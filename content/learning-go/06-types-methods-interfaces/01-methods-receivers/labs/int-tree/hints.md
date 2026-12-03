## Hint 1
Un récepteur valeur est une copie : `Record` incrémente la copie, et `Insert` construit une copie de la racine. Et appeler une méthode à récepteur valeur sur un pointeur nil oblige Go à déréférencer nil.

## Hint 2
Passe tous les récepteurs en pointeur (`func (it *IntTree) …`, `func (t *Tally) …`), puis commence chaque méthode de l'arbre par le cas `it == nil` : `Insert` renvoie `&IntTree{val: v}`, `Contains` renvoie `false`, `Len` renvoie `0`.

## Hint 3
Pour `InOrder`, un parcours récursif gauche, nœud, droite, qui ajoute chaque valeur à une slice : `it.left.walk(visit); visit(it.val); it.right.walk(visit)`, sans oublier `if it == nil { return }`.
