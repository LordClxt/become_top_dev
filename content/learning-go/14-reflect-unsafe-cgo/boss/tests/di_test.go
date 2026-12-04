package di_test

import (
	"errors"
	"reflect"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"relay/di"
)

type Config struct{ DSN string }
type DB struct{ cfg Config }
type Users struct{ db *DB }
type Logger interface{ Log(string) }
type memLogger struct{ lines []string }

func (m *memLogger) Log(s string) { m.lines = append(m.lines, s) }

type Server struct {
	users *Users
	log   Logger
}

func noPanic(t *testing.T, name string, f func()) {
	t.Helper()
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("%s : panique %q", name, r)
		}
	}()
	f()
}

func typeOf[T any]() reflect.Type { return reflect.TypeFor[T]() }

func TestGraphBuiltOnceInOrder(t *testing.T) {
	noPanic(t, "graphe", func() {
		c := di.New()
		var calls []string
		var dbCount int
		must(t, c.Provide(func() Config { calls = append(calls, "config"); return Config{DSN: "pg://x"} }))
		must(t, c.Provide(func(cfg Config) (*DB, error) {
			calls = append(calls, "db")
			dbCount++
			return &DB{cfg: cfg}, nil
		}))
		must(t, c.Provide(func(db *DB, l Logger) *Users { calls = append(calls, "users"); l.Log("users"); return &Users{db: db} }))
		must(t, c.Provide(func() Logger { calls = append(calls, "logger"); return &memLogger{} }))
		must(t, c.Provide(func(u *Users, l Logger) *Server { calls = append(calls, "server"); return &Server{users: u, log: l} }))

		var srv *Server
		if err := c.Invoke(func(s *Server, db *DB) { srv = s; _ = db }); err != nil {
			t.Fatalf("Invoke: %v", err)
		}
		if srv == nil || srv.users == nil || srv.users.db == nil || srv.users.db.cfg.DSN != "pg://x" {
			t.Fatalf("serveur mal construit : %+v", srv)
		}
		want := []string{"config", "db", "logger", "users", "server"}
		if !reflect.DeepEqual(calls, want) {
			t.Errorf("ordre des constructeurs = %v, want %v (dépendances d'abord, dans l'ordre des paramètres)", calls, want)
		}
		if dbCount != 1 {
			t.Errorf("constructeur de *DB appelé %d fois, want 1 (une valeur par type, partagée)", dbCount)
		}
		db2, err := di.Resolve[*DB](c)
		if err != nil || db2 != srv.users.db {
			t.Errorf("Resolve[*DB] = %p, %v ; want la même valeur que celle du serveur (%p)", db2, err, srv.users.db)
		}
		l, err := di.Resolve[Logger](c)
		if err != nil || l != srv.log || len(l.(*memLogger).lines) != 1 {
			t.Errorf("Resolve[Logger] = %v, %v : l'interface est un type comme un autre, construite une fois", l, err)
		}
		if len(calls) != 5 {
			t.Errorf("Resolve a reconstruit des valeurs : %v", calls)
		}
	})
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func TestProvideErrors(t *testing.T) {
	noPanic(t, "Provide", func() {
		c := di.New()
		var nilFn func() int
		cases := []struct {
			name string
			ctor any
			want error
		}{
			{"nil", nil, di.ErrNotFunc},
			{"int", 3, di.ErrNotFunc},
			{"fonction nil", nilFn, di.ErrNotFunc},
			{"aucun résultat", func() {}, di.ErrBadSignature},
			{"error seule", func() error { return nil }, di.ErrBadSignature},
			{"deux résultats sans error", func() (int, string) { return 0, "" }, di.ErrBadSignature},
			{"trois résultats", func() (int, string, error) { return 0, "", nil }, di.ErrBadSignature},
			{"(error, error)", func() (error, error) { return nil, nil }, di.ErrBadSignature},
			{"variadique", func(xs ...int) string { return "" }, di.ErrBadSignature},
		}
		for _, cs := range cases {
			if err := c.Provide(cs.ctor); !errors.Is(err, cs.want) {
				t.Errorf("Provide(%s) err = %v, want %v", cs.name, err, cs.want)
			}
		}
		must(t, c.Provide(func() Config { return Config{} }))
		if err := c.Provide(func() (Config, error) { return Config{}, nil }); !errors.Is(err, di.ErrDuplicate) {
			t.Errorf("deuxième constructeur de Config : err = %v, want ErrDuplicate", err)
		}
	})
}

func TestInvokeSignature(t *testing.T) {
	noPanic(t, "Invoke", func() {
		c := di.New()
		must(t, c.Provide(func() Config { return Config{DSN: "a"} }))
		if err := c.Invoke(42); !errors.Is(err, di.ErrNotFunc) {
			t.Errorf("Invoke(42) err = %v, want ErrNotFunc", err)
		}
		if err := c.Invoke(func(Config) int { return 0 }); !errors.Is(err, di.ErrBadSignature) {
			t.Errorf("Invoke(func(Config) int) err = %v, want ErrBadSignature", err)
		}
		boom := errors.New("boom")
		if err := c.Invoke(func(cfg Config) error { return boom }); err != boom {
			t.Errorf("Invoke renvoie %v, want l'erreur de fn telle quelle", err)
		}
		if err := c.Invoke(func(cfg Config) error { return nil }); err != nil {
			t.Errorf("Invoke(nil error) = %v", err)
		}
		called := false
		if err := c.Invoke(func() { called = true }); err != nil || !called {
			t.Errorf("Invoke(func()) : err %v, appelée %v", err, called)
		}
	})
}

func TestMissing(t *testing.T) {
	noPanic(t, "manquant", func() {
		c := di.New()
		must(t, c.Provide(func(db *DB) *Users { return &Users{db: db} }))
		must(t, c.Provide(func(u *Users) *Server { return &Server{users: u} }))
		must(t, c.Provide(func(cfg Config) *DB { return &DB{cfg: cfg} }))
		err := c.Invoke(func(*Server) {})
		var me *di.MissingError
		if !errors.As(err, &me) || !errors.Is(err, di.ErrMissing) {
			t.Fatalf("err = %v, want *MissingError qui enveloppe ErrMissing", err)
		}
		wantPath := []reflect.Type{typeOf[*DB](), typeOf[*Users](), typeOf[*Server]()}
		if me.Type != typeOf[Config]() || !reflect.DeepEqual(me.Path, wantPath) {
			t.Errorf("MissingError{Type: %v, Path: %v}, want Type di_test.Config et Path %v", me.Type, me.Path, wantPath)
		}
		for _, s := range []string{"di_test.Config", "*di_test.DB", "*di_test.Users", "*di_test.Server"} {
			if !strings.Contains(err.Error(), s) {
				t.Errorf("le message %q doit citer %s", err.Error(), s)
			}
		}
		_, err = di.Resolve[Logger](c)
		if !errors.As(err, &me) || me.Type != typeOf[Logger]() || len(me.Path) != 0 {
			t.Errorf("Resolve[Logger] err = %v, want MissingError{Type: Logger, Path: []}", err)
		}
	})
}

type A struct{}
type B struct{}
type C struct{}

func TestCycle(t *testing.T) {
	noPanic(t, "cycle", func() {
		c := di.New()
		must(t, c.Provide(func(B) A { return A{} }))
		must(t, c.Provide(func(C) B { return B{} }))
		must(t, c.Provide(func(A) C { return C{} }))
		must(t, c.Provide(func(A) Config { return Config{} }))
		_, err := di.Resolve[Config](c)
		var ce *di.CycleError
		if !errors.As(err, &ce) || !errors.Is(err, di.ErrCycle) {
			t.Fatalf("err = %v, want *CycleError qui enveloppe ErrCycle (et pas de débordement de pile)", err)
		}
		want := []reflect.Type{typeOf[A](), typeOf[B](), typeOf[C](), typeOf[A]()}
		if !reflect.DeepEqual(ce.Cycle, want) {
			t.Errorf("Cycle = %v, want %v", ce.Cycle, want)
		}
		self := di.New()
		must(t, self.Provide(func(Config) Config { return Config{} }))
		if _, err := di.Resolve[Config](self); !errors.As(err, &ce) || len(ce.Cycle) != 2 {
			t.Errorf("constructeur qui dépend de son propre type : err = %v, want Cycle [Config Config]", err)
		}
	})
}

func TestConstructorErrorNotCached(t *testing.T) {
	noPanic(t, "erreur de constructeur", func() {
		c := di.New()
		fail := errors.New("db down")
		attempts := 0
		must(t, c.Provide(func() (*DB, error) {
			attempts++
			if attempts == 1 {
				return nil, fail
			}
			return &DB{}, nil
		}))
		must(t, c.Provide(func(db *DB) *Users { return &Users{db: db} }))
		_, err := di.Resolve[*Users](c)
		if !errors.Is(err, fail) || !strings.Contains(err.Error(), "*di_test.DB") {
			t.Fatalf("err = %v, want une erreur qui enveloppe « db down » et cite *di_test.DB", err)
		}
		u, err := di.Resolve[*Users](c)
		if err != nil || u == nil || u.db == nil || attempts != 2 {
			t.Errorf("deuxième essai : %v, %v, %d tentatives ; une erreur ne doit pas être gardée", u, err, attempts)
		}
	})
}

func TestConcurrentSingleton(t *testing.T) {
	c := di.New()
	var built atomic.Int32
	must(t, c.Provide(func() *DB { built.Add(1); return &DB{} }))
	must(t, c.Provide(func(db *DB) *Users { return &Users{db: db} }))
	var wg sync.WaitGroup
	results := make([]*Users, 32)
	for i := range results {
		wg.Go(func() {
			if err := c.Invoke(func(u *Users) { results[i] = u }); err != nil {
				t.Error(err)
			}
		})
	}
	wg.Wait()
	if n := built.Load(); n != 1 {
		t.Errorf("*DB construit %d fois par 32 goroutines, want 1", n)
	}
	for _, u := range results {
		if u != results[0] {
			t.Fatal("les goroutines n'ont pas reçu la même *Users")
		}
	}
}
