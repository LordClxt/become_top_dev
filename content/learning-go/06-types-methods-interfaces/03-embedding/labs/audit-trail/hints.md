## Hint 1
Ticket #301 : regarde le récepteur de `Touch`. Ticket #302 : dans `Base.Notify`, que vaut `b`, et quel `Format` désigne `b.Format` ? Relis le visuel de la leçon.

## Hint 2
`Touch` modifie le récepteur : il lui faut un récepteur pointeur. `Describe` ne modifie rien : en le laissant en récepteur valeur, il reste dans l'ensemble de méthodes de `Document`. Pour le notificateur, la base ne peut pas deviner le format de la struct qui l'embarque : elle doit **recevoir** une fonction de mise en forme, dans un champ.

## Hint 3
Dans `Base`, ajoute un champ `format func(string) string`. `Notify` utilise `b.format` s'il est non nil, sinon `b.Format`. `NewSlack` crée `s := &Slack{}` puis `s.format = s.Format` (une valeur de méthode, leçon 1) et renvoie `s`. Une `Base` zéro reste utilisable, puisque son champ `format` vaut nil.
