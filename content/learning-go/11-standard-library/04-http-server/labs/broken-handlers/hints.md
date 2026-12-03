## Hint 1
`r.PathValue` cherche le nom écrit entre accolades dans le motif, **à la casse près**. Un nom inconnu renvoie une chaîne vide, sans erreur.

## Hint 2
L'ordre du `ResponseWriter` est imposé : les en-têtes, puis `WriteHeader`, puis `Write`. Une fois `WriteHeader` appelé, les en-têtes sont partis : les modifier ensuite n'a plus d'effet.

## Hint 3
`http.Error` écrit une réponse, mais n'arrête pas la fonction. Après lui, le code continue : il écrit un deuxième statut (d'où `superfluous response.WriteHeader call`), un deuxième corps… et appelle le handler suivant. Il manque deux `return`.
