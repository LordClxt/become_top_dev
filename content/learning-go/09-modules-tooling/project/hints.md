## Hint 1
Jalon 1 : `import _ "embed"`, puis `//go:embed defaults/relay.json` au-dessus de `var defaults []byte`. Le chemin est relatif au **répertoire du fichier source**, ici `config/`. Pour les surcharges, `fs.Glob(fsys, "conf.d/*.json")` renvoie les noms déjà triés. `json.Unmarshal` dans la même variable ne touche que les champs présents. Pour refuser les champs inconnus : `d := json.NewDecoder(bytes.NewReader(data)); d.DisallowUnknownFields(); d.Decode(&c)`.

## Hint 2
Jalon 2 :
```go
type Registry struct {
	mu        sync.Mutex
	factories map[string]Factory
}
```
Dans `Register`, crée la map si elle est nil : c'est ce qui rend la valeur zéro utilisable. Attention à `Open` : si elle appelle `Names()` en tenant déjà le verrou, le programme se bloque. Relâche-le avant.

## Hint 3
Jalon 3 : parcours `bi.Settings` (des paires `Key`/`Value`) pour trouver `vcs.revision` et `vcs.modified`. `rev[:min(7, len(rev))]` évite de couper au-delà de la fin. Dans `About`, trie une copie : `deps := slices.Clone(bi.Deps)`, puis `slices.SortFunc(deps, func(a, b *debug.Module) int { return cmp.Compare(a.Path, b.Path) })`. `strings.TrimPrefix(bi.GoVersion, "go")` donne `1.27.2`.
