## Hint 1
Trois symptômes, trois causes, dans trois fichiers. Pour le premier, appelle `Min([]int{7, 3, 9})` à la main : d'où part la comparaison, et que vaut une variable `var best T` quand `T` est `time.Duration` ?

## Hint 2
Pour la liste corrompue : `Filter` écrit dans `xs[:0]`. Ce slice a une longueur nulle, mais quel tableau sous-jacent partage-t-il, et avec qui ? Pour le plantage, lis le message de la panique : quel type a la clé passée au cache, et `Cache[any, Summary]` vérifie-t-il qu'elle est hachable ?

## Hint 3
`stats.go` : pars de `xs[0]`, comme `Max`. `filter.go` : construis un nouveau slice (`var out []T`) au lieu de réutiliser `xs[:0]`. `dashboard.go` : déclare le cache `Cache[string, Summary]` et utilise la route comme clé ; avec une clé `[]string`, le compilateur refusera désormais le code.
