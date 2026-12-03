## Hint 1
Une étiquette s'écrit après le type du champ, entre accents graves : `` `json:"date_ordered"` ``. Les options suivent le nom, séparées par des virgules : `` `json:"note,omitempty"` ``, `` `json:"cancelled_at,omitzero"` ``. `omitempty` n'omet pas une struct à zéro comme `time.Time` ; `omitzero` si.

## Hint 2
Dans `MarshalJSON`, appeler `json.Marshal(o)` rappellerait `MarshalJSON` à l'infini. Déclare un type local `type dup Order` : mêmes champs, aucune méthode. Puis intègre-le dans une struct anonyme qui redéclare **seulement** le champ à changer :
```go
tmp := struct {
	DateOrdered string `json:"date_ordered"`
	dup
}{dup: dup(o)}
```
Le champ le moins profond gagne : `date_ordered` vient de `tmp`, le reste de `dup`.

## Hint 3
Pour `UnmarshalJSON`, intègre un `*dup` qui pointe vers `o` : `json.Unmarshal` remplit alors directement les champs de `o`. Déclare la date `*string` pour distinguer « absente ou null » (pointeur nil) d'une chaîne vide. Pour `DecodeStream` : une boucle `for` sur `dec.Decode(&o)`, avec une nouvelle variable `o` à chaque tour, qui s'arrête sur `io.EOF`.
