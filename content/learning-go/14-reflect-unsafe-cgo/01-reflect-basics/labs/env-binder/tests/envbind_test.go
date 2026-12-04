package envbind_test

import (
	"errors"
	"reflect"
	"strconv"
	"testing"
	"time"

	"relay/envbind"
)

func env(m map[string]string) func(string) (string, bool) {
	return func(k string) (string, bool) {
		v, ok := m[k]
		return v, ok
	}
}

type DB struct {
	Host string `env:"RELAY_DB_HOST"`
	Port uint16 `env:"RELAY_DB_PORT"`
}

type Config struct {
	Name     string        `env:"RELAY_NAME"`
	Port     int           `env:"RELAY_PORT"`
	Workers  int8          `env:"RELAY_WORKERS"`
	Debug    bool          `env:"RELAY_DEBUG"`
	Ratio    float64       `env:"RELAY_RATIO"`
	Timeout  time.Duration `env:"RELAY_TIMEOUT"`
	Queues   []string      `env:"RELAY_QUEUES"`
	MaxBody  *int64        `env:"RELAY_MAX_BODY"`
	Region   *string       `env:"RELAY_REGION"`
	DB       DB
	Ignored  string `env:"-"`
	NoTag    string
	internal string `env:"RELAY_INTERNAL"`
}

func defaults() Config {
	return Config{Name: "relay", Port: 8080, Workers: 4, Timeout: 30 * time.Second, NoTag: "keep", Ignored: "keep"}
}

func TestAllTypes(t *testing.T) {
	c := defaults()
	err := envbind.Bind(&c, env(map[string]string{
		"RELAY_NAME": "edge", "RELAY_PORT": "9090", "RELAY_WORKERS": "-3", "RELAY_DEBUG": "true",
		"RELAY_RATIO": "0.25", "RELAY_TIMEOUT": "1m30s", "RELAY_QUEUES": " mail, ,sms ,push",
		"RELAY_MAX_BODY": "1048576", "RELAY_REGION": "eu-west", "RELAY_DB_HOST": "db.local",
		"RELAY_DB_PORT": "5432", "RELAY_INTERNAL": "x", "-": "x", "NoTag": "x",
	}))
	if err != nil {
		t.Fatalf("Bind: %v", err)
	}
	if c.Name != "edge" || c.Port != 9090 || c.Workers != -3 || !c.Debug || c.Ratio != 0.25 {
		t.Errorf("scalaires: got %+v", c)
	}
	if c.Timeout != 90*time.Second {
		t.Errorf("Timeout = %v, want 1m30s (time.Duration se lit avec time.ParseDuration)", c.Timeout)
	}
	if !reflect.DeepEqual(c.Queues, []string{"mail", "sms", "push"}) {
		t.Errorf("Queues = %q, want [mail sms push] (éléments sans espaces, vides retirés)", c.Queues)
	}
	if c.MaxBody == nil || *c.MaxBody != 1048576 {
		t.Errorf("MaxBody = %v, want pointeur vers 1048576", c.MaxBody)
	}
	if c.Region == nil || *c.Region != "eu-west" {
		t.Errorf("Region = %v, want pointeur vers eu-west", c.Region)
	}
	if c.DB != (DB{Host: "db.local", Port: 5432}) {
		t.Errorf("DB = %+v : une structure sans étiquette doit être parcourue", c.DB)
	}
	if c.Ignored != "keep" || c.NoTag != "keep" || c.internal != "" {
		t.Errorf("champs à ignorer modifiés : Ignored=%q NoTag=%q internal=%q", c.Ignored, c.NoTag, c.internal)
	}
}

func TestMissingKeepsDefaults(t *testing.T) {
	c := defaults()
	if err := envbind.Bind(&c, env(map[string]string{"RELAY_PORT": "7000"})); err != nil {
		t.Fatalf("Bind: %v", err)
	}
	want := defaults()
	want.Port = 7000
	if !reflect.DeepEqual(c, want) {
		t.Errorf("got %+v\nwant %+v (une variable absente laisse la valeur par défaut)", c, want)
	}
	if c.MaxBody != nil || c.Queues != nil {
		t.Errorf("pointeur ou slice remplis sans variable : %v %v", c.MaxBody, c.Queues)
	}
}

func TestEmptyStringIsSet(t *testing.T) {
	c := defaults()
	if err := envbind.Bind(&c, env(map[string]string{"RELAY_NAME": ""})); err != nil {
		t.Fatalf("Bind: %v", err)
	}
	if c.Name != "" {
		t.Errorf("Name = %q : une variable présente mais vide doit être appliquée", c.Name)
	}
}

func TestBadDestination(t *testing.T) {
	var nilPtr *Config
	n := 3
	for name, dst := range map[string]any{
		"struct par valeur": defaults(),
		"pointeur nil":      nilPtr,
		"nil":               nil,
		"pointeur vers int": &n,
		"map":               map[string]string{},
	} {
		err := envbind.Bind(dst, env(nil))
		if !errors.Is(err, envbind.ErrNotStructPointer) {
			t.Errorf("%s: err = %v, want ErrNotStructPointer (et pas de panique)", name, err)
		}
	}
}

func TestParseErrors(t *testing.T) {
	cases := []struct {
		key, val, field string
		target          error
	}{
		{"RELAY_PORT", "abc", "Port", strconv.ErrSyntax},
		{"RELAY_WORKERS", "200", "Workers", strconv.ErrRange},
		{"RELAY_DB_PORT", "70000", "DB.Port", strconv.ErrRange},
		{"RELAY_DB_PORT", "-1", "DB.Port", strconv.ErrSyntax},
		{"RELAY_DEBUG", "maybe", "Debug", strconv.ErrSyntax},
		{"RELAY_RATIO", "x", "Ratio", strconv.ErrSyntax},
		{"RELAY_MAX_BODY", "big", "MaxBody", strconv.ErrSyntax},
	}
	for _, tc := range cases {
		t.Run(tc.key+"="+tc.val, func(t *testing.T) {
			c := defaults()
			err := envbind.Bind(&c, env(map[string]string{tc.key: tc.val}))
			var fe *envbind.FieldError
			if !errors.As(err, &fe) {
				t.Fatalf("err = %v, want *envbind.FieldError", err)
			}
			if fe.Field != tc.field || fe.Key != tc.key || fe.Value != tc.val {
				t.Errorf("FieldError = %+v, want Field=%q Key=%q Value=%q", fe, tc.field, tc.key, tc.val)
			}
			if !errors.Is(err, tc.target) {
				t.Errorf("errors.Is(err, %v) = false : garde l'erreur de strconv dans Err (%v)", tc.target, err)
			}
		})
	}
	c := defaults()
	err := envbind.Bind(&c, env(map[string]string{"RELAY_TIMEOUT": "30"}))
	var fe *envbind.FieldError
	if !errors.As(err, &fe) || fe.Field != "Timeout" {
		t.Errorf("RELAY_TIMEOUT=30 : err = %v, want FieldError sur Timeout (time.ParseDuration exige une unité)", err)
	}
}

func TestRequired(t *testing.T) {
	type S struct {
		DSN  string `env:"RELAY_DSN,required"`
		Mode string `env:"RELAY_MODE"`
	}
	var s S
	err := envbind.Bind(&s, env(nil))
	var fe *envbind.FieldError
	if !errors.As(err, &fe) || fe.Field != "DSN" || fe.Key != "RELAY_DSN" || !errors.Is(err, envbind.ErrMissing) {
		t.Fatalf("err = %v, want FieldError{Field: DSN, Key: RELAY_DSN} qui enveloppe ErrMissing", err)
	}
	if err := envbind.Bind(&s, env(map[string]string{"RELAY_DSN": "postgres://x"})); err != nil || s.DSN != "postgres://x" {
		t.Errorf("avec RELAY_DSN : err=%v DSN=%q", err, s.DSN)
	}
}

func TestUnsupported(t *testing.T) {
	type S struct {
		Limits map[string]int `env:"RELAY_LIMITS"`
	}
	type T struct {
		Ports []int `env:"RELAY_PORTS"`
	}
	var s S
	if err := envbind.Bind(&s, env(map[string]string{"RELAY_LIMITS": "a=1"})); !errors.Is(err, envbind.ErrUnsupported) {
		t.Errorf("map : err = %v, want ErrUnsupported", err)
	}
	var tt T
	if err := envbind.Bind(&tt, env(map[string]string{"RELAY_PORTS": "1,2"})); !errors.Is(err, envbind.ErrUnsupported) {
		t.Errorf("[]int : err = %v, want ErrUnsupported (seul []string est pris en charge)", err)
	}
	if err := envbind.Bind(&s, env(nil)); err != nil {
		t.Errorf("type non pris en charge mais variable absente : err = %v, want nil", err)
	}
}

type Level string
type Seconds int32

func TestNamedTypesUseKind(t *testing.T) {
	type S struct {
		Level Level   `env:"RELAY_LEVEL"`
		Wait  Seconds `env:"RELAY_WAIT"`
	}
	var s S
	if err := envbind.Bind(&s, env(map[string]string{"RELAY_LEVEL": "debug", "RELAY_WAIT": "12"})); err != nil {
		t.Fatalf("Bind: %v (un type nommé se traite selon son kind)", err)
	}
	if s.Level != "debug" || s.Wait != 12 {
		t.Errorf("got %+v", s)
	}
}
