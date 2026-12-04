# Atelier : le routeur, les groupes et le démarrage d'un mini-framework

**Atelier** est le mini-framework que tu construis tout au long du parcours « Go backend ». Chaque module y ajoute une pièce que Laravel Go possède aussi : ici, l'application et ses routes. Au module 10, tu liras le code de Laravel Go en reconnaissant chaque pièce.

Atelier ne réécrit pas le routage : il s'appuie sur `http.ServeMux`, comme Laravel Go suit ses règles. Son travail est l'ergonomie et la sûreté autour.

## Jalon 1 : routes, groupes et middlewares

```go
app := atelier.New(logRequests)               // middlewares globaux
app.Get("/", home)
api := app.Group("/api", requireToken)
v1 := api.Group("/v1")
v1.Get("/orders/{id}", showOrder)             // GET /api/v1/orders/{id}
v1.Post("/orders", createOrder)
```

- Chaque méthode enregistre le motif `MÉTHODE préfixe+chemin` dans un `ServeMux`. Un chemin terminé par `/` est **exact** dans Atelier : `app.Get("/", home)` ne doit pas attraper toutes les requêtes. Ajoute `{$}` au motif.
- Les middlewares d'un groupe enveloppent ses routes ; un sous-groupe ajoute les siens après ceux du parent. Attention à `append` : deux sous-groupes ne doivent pas partager la slice de leur parent.
- Les middlewares de `New` enveloppent **toute** requête, 404 et 405 compris. Dans toutes les listes, le premier middleware est le plus à l'extérieur.
- `ServeMux.Handle` panique sur un motif invalide ou en conflit. Atelier ne panique pas : il rattrape, garde l'erreur (enveloppant `ErrRoute`) et continue. `Err()` les renvoie **toutes** avec `errors.Join`, comme Laravel Go liste tous les problèmes avant de refuser de démarrer.

## Jalon 2 : noms, URL et liste des routes

```go
app.Get("/orders/{id}", show).Name("orders.show")
u, err := app.URL("orders.show", "id", "42")   // "/orders/42"
```

- Les valeurs sont échappées avec `url.PathEscape`. Pour un joker `{chemin...}`, échappe chaque segment et garde les barres.
- Erreurs : nom inconnu (`ErrNoRoute`), paramètre manquant, nombre impair d'arguments ou paramètre inconnu (`ErrParams`), nom déjà pris (`ErrDuplicateName`, rangé dans `Err`).
- `Routes()` renvoie la liste des routes, triée par chemin puis par méthode : c'est l'équivalent de `laravel route:list`.

## Jalon 3 : démarrer et s'arrêter

- `GET /up` répond `200 ok` **avant** les middlewares globaux (une sonde de santé ne doit pas passer par l'authentification), puis `503` pendant la vidange.
- `NewServer()` renvoie un `http.Server` avec `ReadHeaderTimeout`, `WriteTimeout`, `IdleTimeout` et `MaxHeaderBytes`.
- `Run(ctx, ln, opts)` renvoie `Err()` sans servir si des routes sont invalides. Sinon il sert jusqu'à l'annulation de `ctx`, puis : vidange pendant `opts.Drain`, `Shutdown` avec `opts.Grace`, et à l'échéance, annulation des contextes de requête et `Close`. Un arrêt propre renvoie `nil`.

Ce jalon est relu : la revue regarde l'ordre d'application des middlewares, la gestion des paniques de `ServeMux` et la séquence d'arrêt.
