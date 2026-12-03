## Le contexte

Un partenaire envoie ses commandes à Relay en JSON, une commande par ligne (NDJSON), avec des noms en `snake_case` et une date au format RFC 822 : `"03 Dec 26 14:05 +0100"`. Le code actuel n'a aucune étiquette de struct, lit tout le flux comme un seul objet, et ne sait pas lire la date.

```json
{"id":"o-1","date_ordered":"03 Dec 26 14:05 +0100","customer_id":"c-3","items":[{"id":"x1","name":"Thing 1","qty":2}]}
```

## Ta mission

Dans `order.go` :

1. **Les étiquettes** : `id`, `date_ordered`, `customer_id`, `items`, `note`, `cancelled_at` pour `Order` ; `id`, `name`, `qty` pour `Item`. `note` est omis quand il est vide, `cancelled_at` quand c'est l'instant zéro (étiquette `omitzero`, Go 1.24). `cancelled_at`, quand il est présent, garde le format RFC 3339 par défaut.
2. **`MarshalJSON` et `UnmarshalJSON` sur `Order`** : `date_ordered` s'écrit et se lit au format `time.RFC822Z`. Tous les autres champs gardent le comportement par défaut, **sans les réécrire un par un**. En sortie, des `items` nil s'écrivent `[]`, pas `null`. En entrée, une date `null` ou absente laisse `DateOrdered` à zéro, et une date invalide donne une erreur qui commence par `date_ordered: `. Les champs inconnus sont ignorés.
3. **`DecodeStream(r, fn)`** lit les commandes une à une avec un `json.Decoder`, sans tout charger, et appelle `fn` pour chacune. À la première erreur, elle s'arrête et renvoie le nombre de commandes traitées, avec une erreur qui commence par `order N: ` (N à partir de 1) pour une erreur de JSON, ou par `order N (id): ` quand `fn` échoue. L'erreur d'origine reste trouvable avec `errors.Is`. Un flux vide donne `0, nil`.
4. **`EncodeStream(w, orders)`** écrit une commande par ligne.

Lance `go test ./...` pour vérifier.
