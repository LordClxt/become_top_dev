## Hint 1
Un motif s'écrit `"MÉTHODE /chemin/{joker}"`. `GET` couvre aussi `HEAD`. `{$}` ancre la fin du chemin : `GET /{$}` ne répond qu'à `/`. Un joker terminé par `...`, comme `{path...}`, prend tout le reste du chemin.

## Hint 2
L'ordre d'enregistrement ne compte pas : `GET /orders/latest` gagne sur `GET /orders/{id}` parce qu'il est plus précis. Et `DELETE /orders/latest` n'est pas concerné par `GET /orders/latest` : seul `DELETE /orders/{id}` correspond.

## Hint 3
Le `ServeMux` remplit `r.Pattern` pendant son `ServeHTTP`, sur la requête qu'il reçoit. Lis-le donc **après** `next.ServeHTTP(w, r)`. Une chaîne vide veut dire qu'aucune route n'a été trouvée.
