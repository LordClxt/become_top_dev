# Boss : le routeur d'Atelier, sans ServeMux

Atelier s'appuie sur `http.ServeMux`. Pour comprendre ce qu'il fait vraiment, écris ton propre routeur, avec les mêmes règles de précision, sans importer de routeur. Pas d'indice : la leçon 2 contient tout ce qu'il faut.

## L'API

```go
rt := router.New()
err := rt.Handle("GET", "/orders/{id}", show)   // erreur au lieu d'une panique
rt.ServeHTTP(w, r)
```

## Les motifs

- Un chemin commence par `/` et se découpe en segments.
- Un segment est un littéral, un joker `{nom}` (un segment **non vide**), ou un joker `{nom...}` (tout le reste du chemin, éventuellement vide, barres comprises), forcément en dernier.
- Un joker occupe un segment entier ; un nom de joker est non vide et unique dans le motif.
- La méthode est non vide et sans espace. `GET` couvre aussi `HEAD`.
- Pas de `{$}`, pas de sous-arbre implicite : `/` ne correspond qu'à `/`, et `/files/{p...}` correspond à `/files/` mais pas à `/files`.
- Un motif invalide renvoie une erreur qui enveloppe `ErrBadPattern`.

## La précision et les conflits

Un motif est **plus précis** qu'un autre s'il correspond à un sous-ensemble strict de ses chemins. Comme dans `ServeMux`, deux motifs qui ont des chemins en commun sans que l'un soit plus précis sont **en conflit** : `Handle` renvoie une erreur qui enveloppe `ErrConflict`, et n'enregistre rien.

Une simplification par rapport à `ServeMux` : la comparaison porte sur les **chemins seuls**, sans regarder les méthodes. Donc :

- même forme de chemin et mêmes noms de jokers, méthode différente : permis (`GET /x` et `POST /x`) ;
- même forme et même méthode : conflit ;
- même forme avec des noms de jokers différents (`/orders/{id}` et `/orders/{ref}`) : conflit, quelles que soient les méthodes.

L'ordre d'enregistrement ne doit jamais changer le résultat.

## Le choix d'une route

Pour une requête :

1. garde les motifs dont le chemin correspond ; aucun : `404` avec `http.NotFound` ;
2. parmi eux, garde ceux qui acceptent la méthode ; aucun : `405`, corps `Method Not Allowed`, et en-tête `Allow` avec toutes les méthodes acceptées par les motifs de l'étape 1 (plus `HEAD` si `GET` en fait partie), triées et séparées par `, ` ;
3. sinon, le plus précis gagne. Remplis les valeurs des jokers avec `r.SetPathValue` et `r.Pattern` avec `"MÉTHODE /motif"`, la méthode étant celle de la route choisie (`GET` pour une requête `HEAD` servie par une route `GET`).

Le routeur doit supporter des appels concurrents à `ServeHTTP` une fois les routes enregistrées (`-race`).
