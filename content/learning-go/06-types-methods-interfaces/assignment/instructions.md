## Contexte

L'association sportive de ton quartier tient son championnat de foot sur un tableur, et les égalités au classement provoquent une dispute chaque dimanche. Tu écris le petit moteur qui enregistre les matchs et calcule le classement, puis un afficheur qui fonctionne avec **n'importe quel** classement, y compris ceux qu'on inventera plus tard (par ordre alphabétique, par différence de buts…).

## Ta mission

Dans `league.go` :

| Élément | Rôle |
|---|---|
| `Team` | une équipe : `Name string`, `Players []string` ; sa méthode `String()` renvoie `"Lions (3 joueurs)"` |
| `NewLeague(teams ...Team) *League` | crée le championnat |
| `(l *League) MatchResult(home string, homeScore int, away string, awayScore int) error` | enregistre un match |
| `(l *League) Points(team string) int` | 3 points par victoire, 1 par match nul, 0 par défaite |
| `(l *League) Ranking() []string` | les noms d'équipes, par points décroissants ; à égalité de points, par différence de buts (marqués moins encaissés) décroissante ; puis par nom croissant |
| `Ranker` | interface : une seule méthode `Ranking() []string` |
| `Alphabetical` | un `[]Team` qui satisfait `Ranker` : noms par ordre alphabétique |
| `RankPrinter(r Ranker, w io.Writer) error` | écrit une ligne par équipe : `1. Lions`, `2. Tigres`… |

### Règles

- `MatchResult` refuse (avec une erreur qui cite le nom ou le score en cause) une équipe inconnue, un match d'une équipe contre elle-même et un score négatif. En cas d'erreur, **rien** n'est enregistré.
- Une équipe qui n'a pas joué apparaît dans le classement avec 0 point.
- `Ranking` renvoie une nouvelle slice à chaque appel : la modifier ne doit pas changer le championnat.
- `RankPrinter` ne connaît que `Ranker` et `io.Writer`, et renvoie la première erreur d'écriture.
