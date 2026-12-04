package config

import (
	"os"
	"strings"
	"testing"
)

var learnerFiles = []string{"config_test.go"}
var implFiles = []string{"config.go", "testdata/full.conf"}

var mutants = []mutant{
	{"Default renvoie 8 workers au lieu de 4", "config.go", "Workers: 4}", "Workers: 8}"},
	{"Default renvoie le niveau warn au lieu de info", "config.go", `LogLevel: "info"`, `LogLevel: "warn"`},
	{"les commentaires ne sont plus ignorés", "config.go", `if text == "" || strings.HasPrefix(text, "#") {`, `if text == "" {`},
	{"les lignes vides ne sont plus ignorées", "config.go", `if text == "" || strings.HasPrefix(text, "#") {`, `if strings.HasPrefix(text, "#") {`},
	{"les espaces autour de la valeur sont gardés", "config.go", `strings.TrimSpace(k), strings.TrimSpace(v)`, `strings.TrimSpace(k), v`},
	{"un fichier absent donne la configuration par défaut, sans erreur", "config.go", "return Config{}, fmt.Errorf(\"config: %w\", err)\n\t}\n\tdefer", "return Default(), nil\n\t}\n\tdefer"},
	{"les variables d'environnement sont ignorées", "config.go", "if v, ok := os.LookupEnv(env); ok {", "if v, ok := os.LookupEnv(env); ok && env == \"\" {"},
	{"le port 0 est accepté", "config.go", "p < 1 ||", "p < 0 ||"},
	{"le port 65536 est accepté", "config.go", "p > 65535", "p > 65536"},
	{"l'erreur de ligne n'enveloppe plus la cause (%v au lieu de %w)", "config.go", `"config: line %d: %w", line, err`, `"config: line %d: %v", line, err`},
	{"une clé inconnue est acceptée", "config.go", "return fmt.Errorf(\"unknown key %q\", key)", "return nil"},
	{"une variable d'environnement invalide est ignorée", "config.go", "return Config{}, fmt.Errorf(\"config: %s: %w\", env, err)", "continue"},
}

func TestBlackBoxPackage(t *testing.T) {
	b, err := os.ReadFile("config_test.go")
	if err != nil {
		t.Fatal(err)
	}
	src := string(b)
	if !strings.Contains(src, "package config_test") {
		t.Error("config_test.go doit être dans le paquet config_test : tu testes l'API publique, comme un utilisateur du paquet")
	}
	for _, want := range []string{"t.TempDir()", "t.Setenv(", "testdata/full.conf"} {
		if !strings.Contains(src, want) {
			t.Errorf("config_test.go n'utilise pas %s", want)
		}
	}
}

func TestMutants(t *testing.T) {
	checkSuite(t, implFiles, learnerFiles, mutants)
}
