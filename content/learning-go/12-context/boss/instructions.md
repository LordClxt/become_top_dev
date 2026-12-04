# Boss : réécrire le package context

Le package `context` tient en quelques centaines de lignes, et pourtant il porte l'annulation de tous les serveurs Go. Tu le réécris : `Background`, `WithValue`, `WithCancel`, `WithCancelCause`, `WithDeadline`, `WithTimeout` et `Cause`, dans `ctx.go`.

Pas d'indice. Le code source de `context` est interdit de copie, mais pas de lecture… après ta propre tentative.

## Règles

- Tes contextes implémentent l'interface `context.Context`. Tu peux utiliser les types `context.Context`, `context.CancelFunc`, `context.CancelCauseFunc`, les erreurs `context.Canceled` et `context.DeadlineExceeded`, et `context.Cause` **seulement** pour lire la cause d'un parent qui ne vient pas de ton package. Tout autre usage du package `context` est refusé par un test.
- Les tests tournent avec le **détecteur de courses** (`go test -race`) : tout accès concurrent non protégé les fait échouer.

## Ce que tes contextes doivent faire

1. **`Background()`** : jamais annulé, sans échéance, sans valeur.
2. **`WithValue(parent, key, val)`** : la clé la plus proche gagne ; les clés sont comparées comme des valeurs `any` ; une clé `nil` provoque une panique.
3. **`WithCancel`**, **`WithCancelCause`** :
   - annuler un contexte ferme son `Done` et celui de **tous ses descendants**, jamais de ses ancêtres ;
   - `Err` vaut `context.Canceled` ; un second appel d'annulation ne change rien ;
   - `Cause` renvoie la cause du **premier** appel (ou `context.Canceled` sans cause), celle de l'ancêtre qui a annulé pour un descendant, et `nil` pour un contexte actif ;
   - un enfant créé sous un parent déjà annulé naît annulé.
4. **`WithDeadline`**, **`WithTimeout`** : annulation automatique avec `context.DeadlineExceeded` ; l'échéance d'un enfant ne dépasse jamais celle de son parent (`Deadline` renvoie alors celle du parent) ; une échéance passée donne un contexte déjà terminé.
5. **Parents étrangers** : un parent de la bibliothèque standard (ou de n'importe quel autre package) doit être pris en compte : ses valeurs, son annulation et sa cause. À l'inverse, `context.WithCancel(tonContexte)` doit fonctionner.
6. **Ressources** :
   - créer 1 000 enfants de **tes** contextes ne doit pas lancer 1 000 goroutines ;
   - une goroutine qui surveille un parent étranger s'arrête dès que l'enfant est annulé ;
   - un enfant annulé est oublié par son parent : 100 000 enfants créés puis annulés sous un même parent ne doivent pas faire grossir la mémoire.
