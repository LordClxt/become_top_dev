# Remplir la configuration de Relay depuis l'environnement

Relay a maintenant une vingtaine de réglages, et chacun se lit de la même façon : `os.LookupEnv`, une conversion, une erreur à envelopper. Les vingt blocs se ressemblent tous, et le dernier ajouté a oublié la conversion d'erreur. Tu vas écrire une seule fonction qui fait ce travail pour **n'importe quelle** structure, à partir de ses étiquettes :

```go
type Config struct {
	Port    int           `env:"RELAY_PORT"`
	Timeout time.Duration `env:"RELAY_TIMEOUT"`
	DSN     string        `env:"RELAY_DSN,required"`
	DB      DBConfig      // pas d'étiquette : ses propres champs sont lus
}

cfg := Config{Port: 8080} // valeurs par défaut
err := envbind.Bind(&cfg, os.LookupEnv)
```

## Ce que tu dois faire, dans `envbind.go`

Écris `Bind(dst any, lookup func(string) (string, bool)) error`. Les tests passent une fausse fonction `lookup`, une map : pas besoin de `t.Setenv`.

1. **La destination.** `dst` doit être un pointeur non nil vers une structure. Sinon (structure par valeur, `nil`, pointeur nil, pointeur vers un `int`), renvoie `ErrNotStructPointer`, **sans paniquer**.
2. **Les champs.** Pour chaque champ **exporté** :
   - avec une étiquette `env:"CLÉ"` : si `lookup(CLÉ)` trouve la variable, convertis la valeur et écris-la dans le champ ; si elle est absente, ne touche pas au champ (il garde sa valeur par défaut). Une variable présente mais vide s'applique quand même ;
   - `env:"-"` ou pas d'étiquette : ignore le champ, **sauf** s'il est de kind `struct` (et n'est pas un `time.Duration`) : parcours alors ses champs ;
   - l'option `,required` : si la variable est absente, renvoie une `*FieldError` qui enveloppe `ErrMissing`.
3. **Les types.** `string`, `bool`, tous les entiers signés et non signés, `float32` et `float64`, `time.Duration` (avec `time.ParseDuration`), `[]string` (valeurs séparées par des virgules, espaces retirés, éléments vides ignorés) et un **pointeur** vers l'un de ces types (alloue la valeur). Un type nommé (`type Level string`) se traite selon son **kind**. Tout autre type renvoie une `*FieldError` qui enveloppe `ErrUnsupported`, mais seulement si la variable est présente.
4. **Les erreurs.** Une conversion ratée renvoie une `*FieldError` avec `Field` (le chemin, `"DB.Port"` pour un champ imbriqué), `Key`, `Value` et `Err`, l'erreur d'origine de `strconv` ou de `time`. `errors.Is(err, strconv.ErrRange)` doit fonctionner : un `int8` refuse `"200"`, un `uint16` refuse `"70000"`.

Les tests vérifient chaque type, les valeurs par défaut, les champs ignorés, les erreurs et la destination.
