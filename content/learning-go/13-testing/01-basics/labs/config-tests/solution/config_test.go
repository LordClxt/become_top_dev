package config_test

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	"relay/config"
)

// writeConf écrit un fichier de configuration dans un répertoire
// temporaire, supprimé à la fin du test.
func writeConf(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "relay.conf")
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestDefault(t *testing.T) {
	want := config.Config{Port: 8080, LogLevel: "info", Workers: 4}
	if got := config.Default(); got != want {
		t.Errorf("Default() = %+v, want %+v", got, want)
	}
}

func TestLoadFullFile(t *testing.T) {
	cfg, err := config.Load("testdata/full.conf")
	if err != nil {
		t.Fatal(err)
	}
	want := config.Config{Port: 9090, LogLevel: "debug", Workers: 16}
	if cfg != want {
		t.Errorf("Load = %+v, want %+v", cfg, want)
	}
}

func TestLoadKeepsDefaults(t *testing.T) {
	cfg, err := config.Load(writeConf(t, "port=7000\n"))
	if err != nil {
		t.Fatal(err)
	}
	want := config.Config{Port: 7000, LogLevel: "info", Workers: 4}
	if cfg != want {
		t.Errorf("Load = %+v, want %+v", cfg, want)
	}
}

func TestLoadMissingFile(t *testing.T) {
	_, err := config.Load(filepath.Join(t.TempDir(), "absent.conf"))
	if !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("err = %v, want fs.ErrNotExist", err)
	}
}

func TestLoadPortBounds(t *testing.T) {
	for _, port := range []string{"0", "65536"} {
		_, err := config.Load(writeConf(t, "port="+port+"\n"))
		if !errors.Is(err, config.ErrBadPort) {
			t.Errorf("port %s: err = %v, want ErrBadPort", port, err)
		}
	}
	for _, port := range []string{"1", "65535"} {
		if _, err := config.Load(writeConf(t, "port="+port+"\n")); err != nil {
			t.Errorf("port %s: err = %v, want nil", port, err)
		}
	}
}

func TestLoadUnknownKey(t *testing.T) {
	if _, err := config.Load(writeConf(t, "colour=blue\n")); err == nil {
		t.Error("unknown key accepted")
	}
}

func TestEnvOverridesFile(t *testing.T) {
	t.Setenv("RELAY_PORT", "6000")
	t.Setenv("RELAY_LOG_LEVEL", "warn")
	t.Setenv("RELAY_WORKERS", "2")
	cfg, err := config.Load("testdata/full.conf")
	if err != nil {
		t.Fatal(err)
	}
	want := config.Config{Port: 6000, LogLevel: "warn", Workers: 2}
	if cfg != want {
		t.Errorf("Load = %+v, want %+v", cfg, want)
	}
}

func TestEnvInvalid(t *testing.T) {
	t.Setenv("RELAY_PORT", "abc")
	if _, err := config.Load("testdata/full.conf"); err == nil {
		t.Error("RELAY_PORT=abc accepted")
	}
}
