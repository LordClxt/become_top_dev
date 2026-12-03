## Contexte

Relay garde, pour chaque document et chaque facture, qui l'a créé, qui l'a modifié en dernier, et combien de fois. Ces champs vivent dans une struct `Audit`, embarquée dans `Document` et dans `Invoice`. Deux tickets sont ouverts :

- **#301** : « L'historique ne bouge jamais. Après trois modifications, Version vaut toujours 0 et UpdatedBy est vide. »
- **#302** : « Les notifications Slack arrivent avec le préfixe `[base]` au lieu de `:rocket:`. Pourtant `Slack.Format` est correct, son test passe. »

## Ta mission

**`audit.go`**
- `Touch(by)` enregistre une modification : `CreatedBy` prend `by` à la première modification seulement, `UpdatedBy` prend `by` à chaque fois, et `Version` augmente de 1.
- `Describe()` renvoie par exemple `"v2 by bob"` (version et dernier auteur). Une valeur `Document` (pas seulement un pointeur) doit satisfaire l'interface `Describer`.
- `Invoice` a déjà son propre champ `Version` (la version du modèle de facture, comme `"2024-A"`) : `Touch` ne doit pas y toucher.
- `TouchAll(items, by)` applique `Touch` à chaque élément.

**`notify.go`**
- `(&Base{}).Notify(m)` enregistre `"[base] " + m` ; `NewSlack().Notify(m)` enregistre `":rocket: " + m`. `Sent()` renvoie les messages enregistrés, dans l'ordre.
- `Slack` doit continuer à embarquer `Base` (Notify et Sent sont promues), et `Slack.Format` reste la seule source du format Slack.

Ne modifie que `audit.go` et `notify.go`.
