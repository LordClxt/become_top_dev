## Hint 1
Une fonction `chain(h, mws)` qui enveloppe de la fin vers le début (`for i := len(mws) - 1; i >= 0; i--`) met le premier middleware à l'extérieur. Un `Group` garde son préfixe complet et sa liste complète ; `app.Get` peut déléguer à un groupe racine vide.

## Hint 2
Pour un sous-groupe, `append(slices.Clip(parent.mws), mws...)` force une copie : sans `Clip`, deux sous-groupes peuvent écrire dans le même tableau sous-jacent. Pour rattraper la panique de `Handle`, un `defer func() { if p := recover(); p != nil { ... } }()` dans la fonction qui enregistre.

## Hint 3
Pour `URL`, découpe le chemin enregistré par `/` et remplace chaque segment `{nom}` ou `{nom...}`. Compte les paramètres utilisés pour détecter ceux en trop. Pour `Run`, reprends la fonction du lab de la leçon 4, avec un `atomic.Bool` pour l'état de vidange que lit `ServeHTTP`.
