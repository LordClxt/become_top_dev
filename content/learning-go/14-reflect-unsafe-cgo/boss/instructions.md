# Boss : un conteneur d'injection de dépendances par réflexion

Le `main` de Relay a grossi : vingt constructeurs, appelés à la main dans le bon ordre, chacun recevant ce que les précédents ont produit. Tu vas écrire le petit conteneur qui fait ce travail, à la manière de Spring ou de `uber-go/dig` : chaque **constructeur** déclare ses dépendances dans ses **paramètres**, et le conteneur les appelle dans le bon ordre, une seule fois chacun.

```go
c := di.New()
c.Provide(LoadConfig)                         // func() Config
c.Provide(OpenDB)                             // func(Config) (*DB, error)
c.Provide(NewUsers)                           // func(*DB, Logger) *Users
c.Provide(func() Logger { return newLogger() })
c.Provide(NewServer)                          // func(*Users, Logger) *Server

err := c.Invoke(func(s *Server) error { return s.ListenAndServe() })
```

Les types, erreurs et signatures sont fixés dans `di.go`. Écris leur implémentation. Il n'y a pas d'indices.

## Ce qui est attendu

**`Provide(constructor)`**
- `constructor` est une fonction non nil et non variadique, sinon `ErrNotFunc` ou `ErrBadSignature` ;
- elle renvoie `T` ou `(T, error)`, avec `T` différent de `error` ; toute autre forme : `ErrBadSignature` ;
- un seul constructeur par type `T` (une interface est un type comme un autre) : `ErrDuplicate`.

**La résolution d'un type**
- une valeur déjà construite est réutilisée : chaque constructeur est appelé **au plus une fois** pendant la vie du conteneur, même si 32 goroutines demandent le même type en même temps ;
- sinon, résous d'abord chaque paramètre du constructeur, **dans l'ordre des paramètres**, puis appelle-le ;
- un type sans constructeur donne une `*MissingError` : le type manquant, et la chaîne des types qui en avaient besoin, du plus proche au plus lointain. Son message cite tous ces types ;
- une boucle (A a besoin de B, qui a besoin de A) donne une `*CycleError` dont `Cycle` commence et finit par le même type (`[A B C A]`), et jamais un débordement de pile ;
- une erreur renvoyée par un constructeur est enveloppée avec le nom du type (`%w`), et **n'est pas gardée** : un appel suivant réessaie.

**`Invoke(fn)`** résout chaque paramètre de `fn`, puis l'appelle. `fn` ne renvoie rien ou une `error`, renvoyée telle quelle ; sinon `ErrBadSignature`.

**`Resolve[T](c)`** renvoie la valeur de type `T`, construite si besoin.

Un constructeur n'appelle jamais le conteneur lui-même : tu peux garder un verrou pendant toute une résolution.

> **Dans Laravel Go :** le framework a fait le choix inverse pour les services de l'application. Pas de conteneur qui devine les dépendances par réflexion : « It defines a Services struct that holds your application's shared dependencies, a New function that constructs them from your environment once at startup » ([Services](https://laravel.com/go/docs/services)). Une fois ton conteneur écrit, compare : une dépendance manquante est ici une erreur au démarrage, là-bas une erreur de compilation. Documentation 0.x consultée le 3 décembre 2026.
