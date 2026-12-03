## Le contexte

Relay planifie des jobs récurrents (« toutes les 15 minutes à partir de 9 h »), relance les échecs avec une attente croissante, facture au mois et lit les journaux d'un partenaire. Chacune de ces fonctions a un bug lié au temps : un intervalle de 0 seconde accepté, une facture du 31 janvier envoyée le 3 mars, une heure affichée dans le mauvais fuseau.

## Ta mission

Dans `schedule.go` :

1. **`ParseEvery(s)`** lit un intervalle au format de `time.ParseDuration` (`90s`, `1h30m`, `1.5h`). Un format invalide renvoie l'erreur de `ParseDuration` ; un intervalle inférieur à une seconde (négatif compris) renvoie une erreur qui enveloppe `ErrTooFrequent` et cite la valeur entre guillemets.
2. **`Backoff(attempt, base, max)`** : `base` pour la tentative 1 (et en dessous), puis `2×base`, `4×base`…, plafonné à `max`. Même pour la tentative 200 : ne laisse pas l'entier déborder.
3. **`NextRun(now, start, every)`** : la première exécution **strictement** après `now`, parmi `start`, `start+every`, `start+2×every`… Si `now` est avant `start`, c'est `start`. Calcule-la directement, sans boucle.
4. **`AddMonths(t, n)`** ajoute `n` mois (`n` peut être négatif). Si le jour n'existe pas dans le mois d'arrivée, prends le dernier jour du mois : le 31 janvier plus un mois donne le 28 février, ou le 29 les années bissextiles. Garde l'heure et le fuseau.
5. **`FormatIn(t, tz)`** affiche `t` dans le fuseau `tz` (`Europe/Paris`…), au format `2006-01-02 15:04 MST`. Un fuseau inconnu renvoie une erreur.
6. **`ParseLog(s)`** lit `03/12/2026 14:05:00 +0100` : **jour/mois/année**, puis l'heure et le décalage.

Lance `go test ./...` pour vérifier.
