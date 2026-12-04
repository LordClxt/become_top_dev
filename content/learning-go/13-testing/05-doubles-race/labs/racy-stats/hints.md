## Hint 1
`Record` modifie `s.counts` **avant** de prendre le verrou, et `Total` lit `s.total` sans le prendre. Les deux doivent faire `s.mu.Lock()` et `defer s.mu.Unlock()`.

## Hint 2
`Snapshot` prend bien le verrou, mais renvoie la map interne : dès que la fonction revient, l'appelant la lit hors du verrou pendant que les workers écrivent. Renvoie une copie : `maps.Clone(s.counts)`.

## Hint 3
`make([]string, len(s.counts))` crée une slice de **longueur** n, remplie de chaînes vides, puis `append` ajoute les noms après. Il faut une longueur 0 et une capacité n : `make([]string, 0, len(s.counts))`.
