## Hint 1
Garde dans le registre, pour chaque nom, le type **structure** (`reflect.Type`, sans pointeur) et un booléen « enregistré par pointeur ». Pour `Name` sur un pointeur nil : si `reflect.ValueOf(job)` est un pointeur nil, remplace-le par `reflect.New(t)` avant de tester `.Interface().(Namer)` ; appeler `JobName` sur un pointeur nil paniquerait si la méthode a un récepteur par valeur.

## Hint 2
Pour décoder : `v := reflect.New(entry.t)` donne un `*T` tout neuf ; `json.Unmarshal(p.Data, v.Interface())` le remplit. Renvoie `v.Interface().(Job)` pour un type enregistré par pointeur, `v.Elem().Interface().(Job)` sinon. Dans `Run`, un `defer` avec `recover()` et un résultat nommé `(err error)` transforme la panique en erreur.

## Hint 3
Pour le parcours de l'étape 3, une fonction récursive `storable(t reflect.Type, path string, seen map[reflect.Type]bool)` qui fait un `switch t.Kind()` : `Pointer` continue sur `t.Elem()` avec le même chemin, `Slice` et `Array` ajoutent `[]`, `Map` vérifie `t.Key().Kind()` puis continue sur `t.Elem()`, `Struct` marque `seen[t]` avant de parcourir ses champs (c'est ce qui arrête la récursion sur `Node`).
