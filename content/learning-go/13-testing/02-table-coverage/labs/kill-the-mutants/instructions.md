# Éliminer les mutants de la fonction de prix

`Price(qty, unit, coupon)` calcule le prix d'une commande de crédits Relay, en centimes. Ses règles sont écrites au-dessus de la fonction, dans `pricing.go`. Ce code est **correct** : tu ne le modifies pas.

Le test fourni passe et couvre la moitié du code. Il ne protège presque rien : 11 mutants sur 11 survivent.

## Ce que tu dois faire, dans `pricing_test.go`

1. Transforme `TestPrice` en **test de table** : une slice de cas (nom, quantité, prix unitaire, coupon, total attendu, erreur attendue) et une boucle qui appelle `t.Run(cas.name, …)` pour chacun. Au moins 8 cas.
2. Vérifie l'erreur avec `errors.Is(err, cas.err)` : `ErrQuantity`, `ErrCoupon` ou `nil`.
3. Ajoute des cas jusqu'à éliminer les **11 mutants**. Le correcteur affiche ceux qui survivent, en une phrase chacun.
4. Bonus, non noté : appelle `t.Parallel()` dans chaque sous-test. Les cas sont indépendants, et le `go.mod` déclare `go 1.27`.

## Comment c'est noté

Les tests doivent passer sur le vrai `pricing.go`, puis échouer sur chacune de ses 11 copies mutées. Le correcteur compte aussi les sous-tests lancés par `t.Run`.

Avant de lancer, essaie de deviner : quels mutants une table qui couvre 100 % du code peut-elle encore laisser vivre ?
