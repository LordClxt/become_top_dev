## Hint 1
Une fonction d'aide garde les tests courts. Marque-la avec `t.Helper()` pour que les erreurs pointent vers la ligne du test, pas vers l'aide :
```go
func writeConf(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "relay.conf")
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}
```

## Hint 2
`Config` ne contient que des champs comparables : compare la structure entière avec `!=`, et affiche les deux valeurs avec `%+v`. Un test qui ne vérifie que `Port` laisse passer un changement de `Workers`.

## Hint 3
Les bornes : 0 et 65536 doivent être refusés **avec** `ErrBadPort` (`errors.Is`), 1 et 65535 acceptés. Le mutant « %v au lieu de %w » ne meurt que si tu vérifies l'erreur avec `errors.Is`, pas seulement `err != nil`.
