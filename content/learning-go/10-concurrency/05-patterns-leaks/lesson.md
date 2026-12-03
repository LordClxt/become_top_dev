---
id: go-ch10-l05
title: 'Bonnes pratiques : API, fuites, tampons et délais'
source:
  chapter: 12
  pages: 331-335
duration_min: 50
concepts:
- id: go-api-no-concurrency
  label: 'La concurrence est un détail d''implémentation : une API publique n''expose ni channels ni mutex, sauf si c''est son but'
- id: go-goroutine-leak
  label: 'Fuite de goroutine : une goroutine bloquée pour toujours garde sa mémoire ; toute goroutine doit avoir une condition d''arrêt'
- id: go-context-cancel
  label: On arrête une goroutine par annulation (context ou channel done) lue dans un select
- id: go-buffer-choice
  label: 'Tampon : utile quand on connaît le nombre de goroutines ou qu''on veut borner la charge ; jamais pour masquer un blocage'
- id: go-backpressure
  label: 'Contre-pression : un channel tamponné comme jeu de jetons, avec select et default, refuse l''excédent au lieu de faire grossir une file'
- id: go-timeout-pattern
  label: 'Limiter la durée d''un travail : le travail s''exécute dans une goroutine qui écrit sur un channel de capacité 1, pour ne pas fuir si
    le délai a expiré'
glossary:
- term: fuite de goroutine
  definition: Goroutine qui ne se termine jamais, le plus souvent bloquée sur un channel que personne ne lira.
- term: contre-pression
  definition: Mécanisme qui ralentit ou refuse les producteurs quand le consommateur ne suit pas.
- term: annulation
  definition: Signal envoyé à une goroutine pour lui demander de s'arrêter, par exemple via ctx.Done().
- term: sémaphore
  definition: Compteur de jetons qui borne le nombre d'opérations simultanées.
visuals:
- go-ch10-goroutine-leak
- go-ch10-backpressure
labs:
- go-ch10-l05-lab-no-leaks
xp: 50
checkpoints:
- id: c1
  type: single
  prompt: Ton package expose `func Fetch(urls []string) <-chan Result`. Pourquoi est-ce discutable ?
  choices:
  - Parce qu'un channel ne peut pas être renvoyé
  - Parce que l'appelant doit alors gérer la concurrence (lire jusqu'au bout, sinon des goroutines fuient), et que l'API ne pourra plus changer d'implémentation sans casser les clients
  - Parce que <-chan est plus lent qu'une slice
  - Ce n'est pas discutable
  answer: 1
  explanation: 'La concurrence est un détail d''implémentation : une API qui renvoie une []Result (ou prend un callback) cache ses goroutines et garde la liberté de les changer. Un appelant qui arrête de lire un channel renvoyé laisse des goroutines bloquées pour toujours.'
  concept: go-api-no-concurrency
- id: c2
  type: single
  prompt: Un serveur accepte au plus 10 traitements en même temps et doit répondre 429 au 11e au lieu de l'attendre. Quel outil ?
  choices:
  - Un channel sans tampon
  - 'Un channel tamponné de 10 jetons, pris avec un select et un default : sans jeton disponible, on refuse aussitôt'
  - Un time.Sleep avant chaque traitement
  - Une goroutine par requête, sans limite
  answer: 1
  explanation: 'C''est la contre-pression : le tampon borne le nombre de traitements, et le default transforme l''attente en refus immédiat. Le client sait qu''il doit réessayer plus tard, et le serveur ne s''effondre pas.'
  concept: go-backpressure
- id: c3
  type: code-output
  prompt: Un travail de 50 ms, avec un délai de 10 ms. Qu'affiche ce programme ?
  code: "ch := make(chan int, 1)\ngo func() {\n\ttime.Sleep(50 * time.Millisecond)\n\tch <- 42\n}()\nselect {\ncase v := <-ch:\n\tfmt.Println(v)\ncase <-time.After(10 * time.Millisecond):\n\tfmt.Println(\"délai dépassé\")\n}\n"
  answer: délai dépassé
  explanation: 'time.After renvoie un channel qui reçoit une valeur après la durée donnée : il gagne la course. Le tampon d''une place est essentiel : sans lui, la goroutine resterait bloquée pour toujours sur son envoi, faute de lecteur.'
  concept: go-timeout-pattern
---

## Pourquoi c'est important

Les outils (goroutines, channels, select) sont simples ; les **erreurs** viennent de la façon de les assembler. Cette leçon rassemble les habitudes qui séparent un programme concurrent fiable d'un programme qui fuit, se bloque ou s'effondre sous la charge.

## Garde la concurrence hors de ton API

La concurrence est un **détail d'implémentation**. Une fonction publique qui expose des channels ou demande à l'appelant de prendre un mutex lui impose de connaître ses règles internes. Préfère une API **synchrone** qui renvoie un résultat, et gère la concurrence **à l'intérieur**.

```go
// Plutôt que : func Fetch(ids []int) <-chan Result   (l'appelant doit lire, fermer, gérer les erreurs)
func Fetch(ctx context.Context, ids []int) ([]Result, error)   // la concurrence reste cachée
```

Il y a des exceptions : une API dont le but **est** de livrer un flux (un abonnement, un générateur) renvoie un channel. Dans ce cas, documente qui ferme et comment on l'arrête.

::checkpoint{id="c1"}


## Nettoie toujours tes goroutines

Une goroutine qui ne se termine pas est une **fuite**. Elle garde sa pile et tout ce qu'elle référence, et le ramasse-miettes ne la collecte pas, car une goroutine bloquée est considérée comme vivante. Le cas typique : un générateur dont le consommateur s'arrête avant la fin.

::visual{id="go-ch10-goroutine-leak"}

**Règle** : chaque goroutine démarrée doit avoir une **condition d'arrêt claire**. Le moyen standard est un signal d'annulation lu dans un `select`, avec le package `context` (`ctx.Done()` est un channel fermé à l'annulation) :

```go
func countTo(ctx context.Context, max int) <-chan int {
    ch := make(chan int)
    go func() {
        defer close(ch)
        for i := 1; i <= max; i++ {
            select {
            case ch <- i:
            case <-ctx.Done():
                return              // le consommateur est parti : on s'arrête
            }
        }
    }()
    return ch
}
```

Le consommateur fait `ctx, cancel := context.WithCancel(...)` puis `defer cancel()` : où qu'il sorte de la boucle, le producteur est libéré. (Le package `context` est étudié en détail dans un module ultérieur ; ici seul `Done()` compte.) Tu peux vérifier l'absence de fuite dans un test avec `runtime.NumGoroutine()`.

## Tampon ou pas ?

Un tampon n'est pas un remède magique. Il a deux bons usages :

- **Le nombre de goroutines est connu** : tu lances 10 workers qui écriront chacun un résultat ; avec un tampon de 10, aucun n'attend le lecteur, aucun ne fuit s'il part trop tôt.
- **Tu veux borner la charge** : le tampon est un nombre de places, et le remplir est le signal de dire non.

Mauvais usage : ajouter un tampon pour faire disparaître un blocage dont on ne comprend pas la cause. Le blocage revient dès que le tampon est plein.

## La contre-pression

Un serveur qui accepte toutes les requêtes finit par s'effondrer : les files grandissent, la latence explose pour tout le monde. Mieux vaut **refuser tôt** ce qu'on ne peut pas traiter. Un channel tamponné sert de **jeu de jetons** (un sémaphore) : prendre un jeton, c'est envoyer dans le channel ; le rendre, c'est lire. Avec `select` et `default`, on **refuse sans attendre** quand il n'y a plus de place.

::visual{id="go-ch10-backpressure"}

C'est la structure d'un limiteur de charge : au-delà de N requêtes simultanées, on répond « 429, trop de requêtes » plutôt que de mettre en file.

::checkpoint{id="c2"}


## Limiter la durée d'un travail

Pour donner un délai maximal à une fonction lente, on la lance dans une goroutine et on attend le résultat **ou** le délai, avec `select`. Piège : si le délai expire d'abord, la goroutine finira plus tard et voudra **écrire son résultat** sur un channel que plus personne ne lit : elle resterait bloquée pour toujours. La parade : un channel de **capacité 1**. L'écriture réussit toujours sans lecteur, et la goroutine se termine.

```go
func timeLimit[T any](work func() T, limit time.Duration) (T, error) {
    out := make(chan T, 1)          // capacité 1 : la goroutine ne fuira pas
    go func() { out <- work() }()
    select {
    case v := <-out:
        return v, nil
    case <-time.After(limit):
        var zero T
        return zero, errors.New("délai dépassé")
    }
}
```

Note : le travail continue de s'exécuter en arrière-plan jusqu'à sa fin ; on n'a pas arrêté le calcul, seulement cessé de l'attendre. Pour l'interrompre vraiment, le travail doit lui-même observer un `ctx`.

::checkpoint{id="c3"}


> **Si tu viens de Java/Groovy.** Une goroutine bloquée ne s'arrête jamais toute seule, et on ne peut ni l'interrompre ni la tuer de l'extérieur : `Thread.interrupt()` et `Future.cancel(true)` n'ont pas d'équivalent. Si personne ne lit son channel, elle reste en mémoire jusqu'à la fin du programme. L'arrêt est toujours **coopératif** : la goroutine surveille un channel `done` ou un `context`, et se termine quand on le lui demande.


## Pièges fréquents

- **Une API qui impose à l'appelant de gérer des channels** sans raison.
- **Une goroutine sans issue** : générateur abandonné, `select` sans case de sortie.
- **Un tampon « pour que ça passe »** : le problème est seulement repoussé.
- **Un channel de délai sans tampon** : la goroutine de travail fuit si le délai expire.
- **File d'attente non bornée** : la mémoire et la latence explosent sous charge.

## À retenir

- Cache la concurrence derrière une API synchrone quand c'est possible.
- Toute goroutine a une condition d'arrêt ; l'annulation se lit dans un `select` (`ctx.Done()`).
- Tampon : nombre de goroutines connu ou charge bornée, jamais un pansement.
- Contre-pression : jetons dans un channel tamponné, `select` + `default` pour refuser.
- Délai : channel de résultat de capacité 1 pour ne pas fuir.

## Pour aller plus loin

- [Go Concurrency Patterns: Pipelines and cancellation](https://go.dev/blog/pipelines) : l'article de référence sur l'arrêt propre des goroutines.
- [Go Concurrency Patterns: Context](https://go.dev/blog/context) : l'annulation par contexte, reprise au module Context.
