## Hint 1
Le format de Go se lit avec la date de référence : `01` le mois, `02` le jour, `15` l'heure sur 24 h, `04` les minutes, `05` les secondes, `2006` l'année, `-0700` le décalage, `MST` l'abréviation du fuseau. Pour `ParseLog` : `"02/01/2006 15:04:05 -0700"`.

## Hint 2
`time.AddDate(0, 1, 0)` normalise : le 31 janvier plus un mois devient le « 31 février », soit le 3 mars. Pars plutôt du **1er** du mois d'arrivée (`time.Date` accepte un mois hors de 1 à 12 et le normalise), trouve le dernier jour du mois avec `AddDate(0, 1, -1)`, puis ajoute `min(jour, dernier)-1` jours.

## Hint 3
`now.Sub(start)` est une `time.Duration`, et diviser deux durées donne un nombre de périodes : `k := now.Sub(start)/every + 1`. Pour `Backoff`, avant de doubler, vérifie que le résultat ne dépassera pas `max` (`d >= max/2`). Pour les fuseaux, `time.LoadLocation(tz)` puis `t.In(loc)` ; importe `_ "time/tzdata"` pour embarquer la base des fuseaux dans le binaire.
