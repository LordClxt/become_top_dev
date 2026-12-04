# Débogage : des statistiques qui mentent sous la charge

Sur la machine du développeur, le tableau de bord de Relay affiche des chiffres justes. En production, avec 8 workers, le total est faux d'un jour à l'autre, la liste des noms commence par des lignes vides, et le service a planté une fois avec `fatal error: concurrent map writes`.

Les tests de ce lab sont lancés avec le **détecteur de courses** : `go test -race ./...`. Quand deux goroutines touchent la même donnée sans synchronisation, il affiche `WARNING: DATA RACE` avec les deux piles d'appels, et le test échoue.

## Ce que tu dois faire, dans `stats.go`

Le fichier contient **quatre bugs**. Lis les rapports du détecteur : chacun donne la ligne de la lecture et celle de l'écriture qui se croisent.

- Trois bugs sont des accès concurrents mal protégés. Un verrou n'a d'effet que si **toutes** les lectures et écritures de la donnée le prennent, et une donnée renvoyée à l'appelant sort de la protection du verrou.
- Le quatrième n'a rien de concurrent : c'est le bug que le livre glisse dans `GetPetNames`.

Ne corrige pas en ajoutant des `time.Sleep` : le livre le rappelle, cela cache la course sans la supprimer.
