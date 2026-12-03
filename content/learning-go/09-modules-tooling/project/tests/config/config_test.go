package config

import (
	"errors"
	"os"
	"strings"
	"testing"
	"testing/fstest"
)

func TestM1Defaults(t *testing.T) {
	// Depuis un autre répertoire : seules des valeurs embarquées dans le binaire sont encore lisibles.
	wd, _ := os.Getwd()
	if err := os.Chdir(t.TempDir()); err != nil {
		t.Fatal(err)
	}
	defer os.Chdir(wd)
	c, err := Defaults()
	if err != nil {
		t.Fatalf("Defaults() depuis un autre répertoire : %v (les valeurs par défaut doivent être embarquées)", err)
	}
	if want := (Config{Workers: 4, Queue: "memory", Retries: 3}); c != want {
		t.Fatalf("Defaults() = %+v ; attendu %+v", c, want)
	}
}

func TestM1Load(t *testing.T) {
	fsys := fstest.MapFS{
		"conf.d/10-workers.json": {Data: []byte(`{"workers": 8}`)},
		"conf.d/20-queue.json":   {Data: []byte(`{"queue": "log", "retries": 1}`)},
		"conf.d/30-retries.json": {Data: []byte(`{"retries": 5}`)},
		"conf.d/_40-off.json":    {Data: []byte(`{"workers": 99}`)},
		"conf.d/notes.txt":       {Data: []byte(`pas du JSON`)},
		"other/ignored.json":     {Data: []byte(`{"workers": 77}`)},
	}
	c, err := Load(fsys)
	if err != nil {
		t.Fatal(err)
	}
	if want := (Config{Workers: 8, Queue: "log", Retries: 5}); c != want {
		t.Fatalf("Load = %+v ; attendu %+v (ordre des noms, champs absents conservés, fichiers _ ignorés)", c, want)
	}
}

func TestM1LoadNoOverrides(t *testing.T) {
	c, err := Load(fstest.MapFS{})
	if err != nil {
		t.Fatalf("Load sans conf.d : %v", err)
	}
	if c != (Config{Workers: 4, Queue: "memory", Retries: 3}) {
		t.Fatalf("Load sans conf.d = %+v", c)
	}
}

func TestM1Errors(t *testing.T) {
	cases := map[string]string{
		`{"worker": 8}`: "unknown field",
		`{"workers": 8`: "unexpected EOF",
		`{"queue": 12}`: "cannot unmarshal",
	}
	for data, msg := range cases {
		_, err := Load(fstest.MapFS{"conf.d/50-bad.json": {Data: []byte(data)}})
		if err == nil || !strings.HasPrefix(err.Error(), "conf.d/50-bad.json: ") || !strings.Contains(err.Error(), msg) {
			t.Errorf("Load(%s) : err = %v ; attendu \"conf.d/50-bad.json: …%s…\"", data, err, msg)
		}
	}
	_, err := Load(fstest.MapFS{"conf.d/z.json": {Data: []byte(`{"workers": 0}`)}})
	if !errors.Is(err, ErrInvalid) {
		t.Errorf("workers = 0 : err = %v ; attendu ErrInvalid", err)
	}
}
