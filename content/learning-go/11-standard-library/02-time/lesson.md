---
id: go-ch11-l02
title: "time : durées, instants, formats et fuseaux"
source: { chapter: 13, pages: "348-351" }
duration_min: 40
concepts:
  - id: go-time-duration
    label: "time.Duration est un int64 de nanosecondes ; on l'écrit avec des constantes typées (2*time.Hour + 30*time.Minute), on le lit avec time.ParseDuration, et un int doit être converti avant de le multiplier"
  - id: go-time-time
    label: "time.Time est un instant avec un fuseau ; on compare avec Equal, Before et After, pas avec == ; Sub, Add et AddDate calculent sans modifier la valeur, et AddDate normalise les dates impossibles"
  - id: go-time-layout
    label: "Format et Parse utilisent un exemple écrit avec la date de référence Mon Jan 2 15:04:05 MST 2006 (01/02 03:04:05PM '06 -0700) ; les formats courants ont des constantes (time.RFC3339, time.DateOnly…)"
  - id: go-time-monotonic
    label: "time.Now lit aussi l'horloge monotone, qui ne recule jamais : Sub et Since l'utilisent pour mesurer une durée, même si l'horloge murale change"
  - id: go-time-zones
    label: "time.LoadLocation charge un fuseau de la base IANA ; t.In(loc) affiche le même instant ailleurs ; importer time/tzdata embarque la base dans le binaire"
  - id: go-time-timers
    label: "time.After, time.NewTimer, time.NewTicker et time.AfterFunc déclenchent du travail plus tard ; arrêter un Ticker avec Stop reste la bonne pratique"
glossary:
  - term: "horloge murale"
    definition: "L'heure affichée par le système. Elle peut sauter en avant ou en arrière (changement d'heure, synchronisation NTP, seconde intercalaire)."
  - term: "horloge monotone"
    definition: "Compteur qui augmente depuis le démarrage de la machine, sans jamais reculer. Il sert à mesurer des durées, pas à dire l'heure."
  - term: "fuseau IANA"
    definition: "Nom standard d'une zone horaire, comme Europe/Paris, avec l'historique de ses décalages et changements d'heure."
visuals: [go-ch11-time-layout]
labs: [go-ch11-l02-lab-schedule]
xp: 50
checkpoints:
  - id: c1
    type: code-output
    prompt: "Qu'affiche ce programme ?"
    code: |
      package main

      import (
      	"fmt"
      	"time"
      )

      func main() {
      	t := time.Date(2026, 12, 3, 14, 5, 0, 0, time.UTC)
      	fmt.Println(t.Format("2006-01-02"))
      	fmt.Println(t.Format("2006-02-01"))
      	fmt.Println(t.Format("02/01/2006 3:04PM"))
      }
    answer: |
      2026-12-03
      2026-03-12
      03/12/2026 2:05PM
    explanation: "Dans un format, 01 désigne le mois et 02 le jour, où qu'ils soient. 2006-02-01 inverse donc le jour et le mois, sans erreur. 3 et PM donnent l'heure sur 12 h."
    concept: go-time-layout
  - id: c2
    type: code-output
    prompt: "Deux valeurs pour le même instant, dans deux fuseaux. Qu'affiche le programme ?"
    code: |
      package main

      import (
      	"fmt"
      	"time"
      )

      func main() {
      	utc := time.Date(2026, 12, 3, 13, 0, 0, 0, time.UTC)
      	cet := utc.In(time.FixedZone("CET", 3600))
      	fmt.Println(utc == cet, utc.Equal(cet))
      	fmt.Println(cet.Format(time.Kitchen))
      }
    answer: |
      false true
      2:00PM
    explanation: "== compare aussi le fuseau (et la lecture d'horloge monotone) : false. Equal compare l'instant : true. Le même instant s'affiche 2:00PM à Paris."
    concept: go-time-time
  - id: c3
    type: code-output
    prompt: "La facturation de Relay ajoute un mois au 31 janvier. Qu'affiche le programme ?"
    code: |
      package main

      import (
      	"fmt"
      	"time"
      )

      func main() {
      	t := time.Date(2026, 1, 31, 0, 0, 0, 0, time.UTC)
      	fmt.Println(t.AddDate(0, 1, 0).Format(time.DateOnly))
      }
    answer: "2026-03-03"
    explanation: "AddDate calcule le 31 février, qui n'existe pas, puis normalise : 31 février 2026 = 3 mars. Pour « le même jour, ou le dernier du mois », il faut le coder (c'est le lab)."
    concept: go-time-time
  - id: c4
    type: single
    prompt: "`n := 5` puis `time.Sleep(n * time.Second)`. Que se passe-t-il ?"
    choices:
      - "Le programme dort 5 secondes"
      - "Erreur de compilation : mismatched types int and time.Duration ; il faut time.Duration(n) * time.Second"
      - "Le programme dort 5 nanosecondes"
      - "Une panique à l'exécution"
    answer: 1
    explanation: "Vérifié avec Go 1.27 : « invalid operation: n * time.Second (mismatched types int and time.Duration) ». `5 * time.Second` compile, car 5 est une constante non typée ; une variable int doit être convertie."
    concept: go-time-duration
  - id: c5
    type: single
    prompt: "Tu mesures la durée d'une requête avec `start := time.Now()` puis `time.Since(start)`. Pendant la requête, NTP recule l'horloge du système de 2 secondes. Que mesures-tu ?"
    choices:
      - "Une durée négative"
      - "La vraie durée : time.Now enregistre aussi l'horloge monotone, et Since l'utilise"
      - "La durée plus 2 secondes"
      - "Zéro"
    answer: 1
    explanation: "C'est le bug que Go a corrigé en 1.9 après l'incident de Cloudflare cité par le livre : un calcul de durée sur l'horloge murale était devenu négatif lors d'une seconde intercalaire."
    concept: go-time-monotonic
---

## Pourquoi c'est important

Trois tickets arrivent sur Relay la même semaine :

- un client a programmé un job « toutes les 0s », et le planificateur tourne en boucle ;
- la facture du 31 janvier est partie le 3 mars ;
- les heures du tableau de bord sont décalées d'une heure pour les clients de Paris.

Aucun de ces bugs ne produit d'erreur. Le temps est un domaine où le code « marche » en apparence. Le paquet `time` distingue soigneusement durées, instants, formats et fuseaux ; cette leçon apprend à s'en servir sans se tromper.

## Durées : time.Duration

Une durée est un `time.Duration`, un `int64` de nanosecondes. On l'écrit avec des constantes typées :

```go
d := 2*time.Hour + 30*time.Minute
fmt.Println(d) // 2h30m0s
```

Ces constantes rendent le code lisible et sûr : `time.Sleep(5)` dort 5 **nanosecondes**, `time.Sleep(5 * time.Second)` 5 secondes. Mais une variable doit être convertie :

::checkpoint{id="c4"}

`time.ParseDuration` lit le format texte : « a possibly signed sequence of decimal numbers, each with optional fraction and a unit suffix, such as "300ms", "-1.5h" or "2h45m" ». Vérifié : `ParseDuration("1.5h")` donne `1h30m0s`, et `90*time.Minute` s'affiche aussi `1h30m0s`. Une durée a des méthodes `Hours`, `Minutes`, `Seconds`…, et `Truncate` et `Round` pour arrondir.

## Instants : time.Time

Un instant est un `time.Time`, **avec son fuseau**. `time.Now()` donne l'instant présent, `time.Date(2026, 12, 3, 14, 5, 0, 0, time.UTC)` un instant précis.

Comme le fuseau fait partie de la valeur, deux `time.Time` qui désignent le même instant peuvent être différents pour `==` :

::checkpoint{id="c2"}

Règle : compare avec **`Equal`**, `Before` et `After`.

Les calculs renvoient une nouvelle valeur, sans modifier l'original :

- `t.Sub(u)` renvoie la durée entre deux instants ;
- `t.Add(d)` ajoute une durée ;
- `t.AddDate(ans, mois, jours)` ajoute des unités du calendrier.

`AddDate` a un piège : il **normalise** les dates impossibles au lieu de les refuser.

::checkpoint{id="c3"}

## Formater et lire une date

Go n'utilise pas de codes comme `%Y-%m-%d` ou `yyyy-MM-dd`. Le format est un **exemple** : la façon dont tu écrirais une date de référence précise, le lundi 2 janvier 2006 à 15:04:05, dans le fuseau MST (UTC−7). Chaque élément correspond à un chiffre de 1 à 7 : `01/02 03:04:05PM '06 -0700`.

```go
t, err := time.Parse("2006-01-02 15:04:05 -0700", "2023-03-13 00:00:00 +0000")
fmt.Println(t.Format("January 2, 2006 at 3:04:05PM MST"))
// March 13, 2023 at 12:00:00AM UTC
```

Tout ce qui n'est pas reconnu est recopié tel quel. D'où les erreurs silencieuses : essaie quelques formats.

::visual{id="go-ch11-time-layout"}

::checkpoint{id="c1"}

L'auteur reconnaît chercher le format à chaque fois. Les formats courants ont des constantes : `time.RFC3339` (`2006-01-02T15:04:05Z07:00`, celui des API JSON), `time.DateTime`, `time.DateOnly`, `time.TimeOnly`, `time.Kitchen`. À la lecture, `Parse` vérifie les valeurs : `time.Parse("2006-01-02", "2026-13-01")` répond `parsing time "2026-13-01": month out of range`.

## Fuseaux horaires

`time.LoadLocation("Europe/Paris")` charge un fuseau de la base IANA, qui connaît les changements d'heure. `t.In(loc)` donne le **même instant** vu depuis ce fuseau :

```go
paris, err := time.LoadLocation("Europe/Paris")
fmt.Println(t.In(paris).Format("15:04 MST")) // 14:00 CET pour 13:00 UTC en décembre
```

La base des fuseaux est lue sur le système. Dans un conteneur minimal, elle peut manquer, et `LoadLocation` échoue. L'import `_ "time/tzdata"` l'embarque dans le binaire, pour environ 450 Ko.

Conseil courant : stocke et échange les instants en UTC (ou en RFC 3339 avec décalage), et ne convertis dans le fuseau de l'utilisateur qu'à l'affichage.

## L'horloge monotone

Les systèmes gardent deux horloges. L'**horloge murale** donne l'heure, mais elle peut sauter : changement d'heure, correction NTP, seconde intercalaire. L'**horloge monotone** compte depuis le démarrage et ne recule jamais.

`time.Now()` lit les deux. `Sub`, `Since` et les minuteurs utilisent l'horloge monotone quand les deux valeurs l'ont :

::checkpoint{id="c5"}

## Minuteurs

`time.After(d)` renvoie un canal qui reçoit une valeur après `d` : on s'en sert dans un `select` pour un délai maximal (module Concurrence). `time.NewTimer` fait de même, avec `Stop` et `Reset`. `time.NewTicker(d)` envoie une valeur toutes les `d`. `time.AfterFunc(d, f)` lance `f` dans sa propre goroutine après `d`.

> **Sous le capot :** le livre déconseille `time.Tick`, car le `Ticker` qu'il crée « cannot be shut down (and therefore cannot be garbage collected) ». C'était vrai quand le livre a été écrit ; **Go 1.23** a changé deux choses, vérifiées dans le bac à sable avec Go 1.27. D'abord, un `Ticker` ou un `Timer` qui n'est plus référencé est récupéré par le ramasse-miettes même sans `Stop` : un pointeur faible (`weak.Pointer`) vers un ticker jamais arrêté devient `nil` après quelques `runtime.GC()`. Ensuite, le canal d'un minuteur n'a plus de tampon : `cap(time.NewTimer(time.Hour).C)` vaut `0`, ce qui garantit qu'après `Stop` ou `Reset`, aucune ancienne valeur n'attend dans le canal. Appeler `Stop` reste une bonne pratique : le ticker cesse de travailler dès qu'il n'est plus utile. Autre vérification : `a := time.Now()` s'affiche avec un suffixe `m=+0.000…`, la lecture monotone ; `a.Round(0)` la retire, et `a == a.Round(0)` vaut `false` alors que `Equal` vaut `true`.

> **Si tu viens de Java/Groovy :** `time.Duration` correspond à `java.time.Duration`, et `time.Time` à un `ZonedDateTime` (un instant plus un fuseau). Il n'y a pas de `LocalDate` : une date seule est un `time.Time` à minuit. Le format remplace `DateTimeFormatter.ofPattern("yyyy-MM-dd")` par `"2006-01-02"`. Et le piège du 31 janvier diffère : `LocalDate.of(2026, 1, 31).plusMonths(1)` donne le 28 février, alors que `AddDate` de Go donne le 3 mars.

> **Dans Laravel Go :** « Dates in Laravel are the standard library's time values » : `time.Time` et `time.Duration`, sans autre dépendance. Le paquet `date` ajoute ce qui manque, dont une arithmétique des mois « that stops at the end of a short month », exactement l'`AddMonths` du lab. Deux règles de la documentation rejoignent cette leçon : « Keep your dates in UTC while you calculate and store them, and convert them with the time's In method when you show a user their local time », et « Always read the time with date.Now, not the standard library's time.Now, so your tests can move the clock » ([Dates and Time](https://laravel.com/go/docs/time)). Documentation 0.x consultée le 3 décembre 2026.

## Pièges fréquents

- **Comparer des instants avec `==`** : utilise `Equal`.
- **Multiplier un `int` par une durée** : convertis avec `time.Duration(n)`.
- **Inverser `01` et `02`** dans un format : aucune erreur, une date fausse.
- **Compter sur `AddDate` pour « le même jour le mois suivant »** : il normalise vers le mois d'après.
- **Supposer que la base des fuseaux est présente** : importe `time/tzdata` pour un conteneur minimal.

## À retenir

- `time.Duration` : des nanosecondes, avec des constantes typées et `ParseDuration`.
- `time.Time` : un instant et un fuseau ; `Equal`, `Before`, `After`.
- Les formats s'écrivent avec la date de référence `2006-01-02 15:04:05 -0700`.
- `t.In(loc)` change l'affichage, pas l'instant ; stocke en UTC.
- `time.Since` mesure avec l'horloge monotone ; arrête tes tickers.

## Pour aller plus loin

- [La documentation du paquet time](https://pkg.go.dev/time)
- [Les constantes de format](https://pkg.go.dev/time#pkg-constants)
- [Go 1.23 : les changements des minuteurs](https://go.dev/doc/go1.23#timer-changes)
- [Cloudflare : How and why the leap second affected Cloudflare DNS](https://blog.cloudflare.com/how-and-why-the-leap-second-affected-cloudflare-dns/)

> **Source :** *Learning Go*, 2e éd., chapitre 13, pages 348 à 351.
