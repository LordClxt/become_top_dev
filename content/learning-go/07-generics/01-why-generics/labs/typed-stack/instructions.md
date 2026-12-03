## Contexte

La pile d'annulation de Relay est écrite avec des `any`, et elle a déjà provoqué une panique en production (voir la leçon). Tu la réécris avec un paramètre de type, et tu ajoutes deux fonctions utilitaires génériques dont l'équipe a besoin.

## Ta mission

Dans `stack.go`, transforme `Stack` en type générique `Stack[T any]` :

- `Push(v)` empile ;
- `Pop()` dépile et renvoie `(valeur, true)`, ou `(valeur zéro de T, false)` si la pile est vide ;
- `Peek()` renvoie le sommet sans le retirer, avec la même convention ;
- `Len()` renvoie le nombre d'éléments.

Une `Stack[T]` zéro (`var s Stack[int]`) doit être prête à l'emploi.

Puis écris deux fonctions génériques :

- `Index(s, v)` renvoie la position de la première occurrence de `v` dans la slice `s`, ou `-1` ;
- `Reverse(s)` renvoie une **nouvelle** slice avec les éléments dans l'ordre inverse, sans modifier `s`.

Choisis pour chacune la contrainte la plus large possible : `Reverse` doit accepter des slices de slices, `Index` ne le peut pas.

Ne modifie que `stack.go`.
