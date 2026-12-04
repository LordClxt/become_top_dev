## Hint 1
Vérifie la destination dans cet ordre, pour ne jamais appeler une méthode qui panique : `v := reflect.ValueOf(dst)`, puis `v.Kind() != reflect.Pointer`, puis `v.IsNil()`, puis `v.Elem().Kind() != reflect.Struct`. Un `reflect.ValueOf(nil)` a le kind `Invalid` : le premier test l'écarte déjà.

## Hint 2
Lis les étiquettes sur le **type** (`st.Field(i).Tag.Lookup("env")`, `strings.Cut(tag, ",")`) et écris dans la **valeur** (`sv.Field(i)`). `sf.IsExported()` écarte les champs que `Set` refuserait. Pour `time.Duration`, compare le type **avant** le switch sur le kind : son kind est `int64`, et `ParseInt("1m30s")` échouerait.

## Hint 3
Pour les entiers, `strconv.ParseInt(raw, 10, fv.Type().Bits())` vérifie la taille du champ et renvoie `ErrRange` pour `"200"` dans un `int8`. Pour un pointeur : `p := reflect.New(fv.Type().Elem())`, remplis `p.Elem()` avec la même fonction (appel récursif), puis `fv.Set(p)`. Pour `[]string` : `reflect.MakeSlice(fv.Type(), n, n)` puis `Index(i).SetString`.
