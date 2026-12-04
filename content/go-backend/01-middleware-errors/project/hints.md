## Hint 1
L'adaptateur est un `http.Handler` qui appelle `h` avec une enveloppe de `ResponseWriter` (statut, octets, `Unwrap`) ; `endpoint` renvoie `chain(adaptateur, mws)`, pour que les middlewares du groupe soient à l'extérieur.

## Hint 2
Pour garder `request_id` après `With` et `WithGroup`, ton `slog.Handler` doit renvoyer un handler du même type qui enveloppe `inner.WithAttrs(…)` ou `inner.WithGroup(…)`.

## Hint 3
Dans `stack`, crée un `*reqInfo` vide et range-le dans le contexte avec l'identifiant. `endpoint` le retrouve et y écrit son motif : un pointeur survit à toutes les copies de la requête. Lis-le dans le `defer` du journal d'accès.
