package lab

import (
	"context"
	"errors"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"
)

func isDone(c context.Context) bool {
	select {
	case <-c.Done():
		return true
	default:
		return false
	}
}

func eventually(t *testing.T, what string, f func() bool) {
	t.Helper()
	deadline := time.Now().Add(time.Second)
	for !f() {
		if time.Now().After(deadline) {
			t.Fatalf("%s : toujours faux après 1s", what)
		}
		time.Sleep(time.Millisecond)
	}
}

func goroutinesBack(t *testing.T, before int, what string) {
	t.Helper()
	deadline := time.Now().Add(time.Second)
	for runtime.NumGoroutine() > before {
		if time.Now().After(deadline) {
			t.Fatalf("%s : %d goroutines avant, %d après", what, before, runtime.NumGoroutine())
		}
		time.Sleep(5 * time.Millisecond)
	}
}

// Le boss interdit de déléguer au package context : seuls ses types et ses erreurs sont permis.
func TestNoDelegation(t *testing.T) {
	allowed := map[string]bool{"Context": true, "CancelFunc": true, "CancelCauseFunc": true, "Canceled": true, "DeadlineExceeded": true, "Cause": true}
	files, _ := filepath.Glob("*.go")
	fset := token.NewFileSet()
	for _, f := range files {
		if strings.HasSuffix(f, "_test.go") {
			continue
		}
		src, _ := os.ReadFile(f)
		file, err := parser.ParseFile(fset, f, src, 0)
		if err != nil {
			t.Fatal(err)
		}
		ast.Inspect(file, func(n ast.Node) bool {
			if sel, ok := n.(*ast.SelectorExpr); ok {
				if id, ok := sel.X.(*ast.Ident); ok && id.Name == "context" && !allowed[sel.Sel.Name] {
					t.Errorf("%s : context.%s est interdit ; seuls Context, CancelFunc, CancelCauseFunc, Canceled, DeadlineExceeded et Cause (pour lire la cause d'un parent étranger) sont permis", fset.Position(sel.Pos()), sel.Sel.Name)
				}
			}
			return true
		})
	}
}

func TestBackground(t *testing.T) {
	b := Background()
	if b.Done() != nil || b.Err() != nil || b.Value("x") != nil || Cause(b) != nil {
		t.Error("Background doit être vide : Done nil, Err nil, Value nil, Cause nil")
	}
	if _, ok := b.Deadline(); ok {
		t.Error("Background n'a pas d'échéance")
	}
}

func TestValues(t *testing.T) {
	type k1 struct{}
	type k2 int
	c := WithValue(Background(), k1{}, "ana")
	c2 := WithValue(c, k2(1), 42)
	c3 := WithValue(c2, k1{}, "bob")
	if c3.Value(k1{}) != "bob" || c2.Value(k1{}) != "ana" || c3.Value(k2(1)) != 42 || c3.Value(1) != nil {
		t.Error("Value : la clé la plus proche gagne, les clés sont comparées avec leur type")
	}
	cc, cancel := WithCancel(c3)
	defer cancel()
	if cc.Value(k1{}) != "bob" {
		t.Error("un contexte annulable doit transmettre Value à son parent")
	}
	std := context.WithValue(context.Background(), k1{}, "std")
	if WithValue(std, k2(2), 0).Value(k1{}) != "std" {
		t.Error("un parent de la bibliothèque standard doit être consulté")
	}
	defer func() {
		if recover() == nil {
			t.Error("WithValue avec une clé nil doit paniquer")
		}
	}()
	WithValue(Background(), nil, 1)
}

func TestCancelTree(t *testing.T) {
	root, cancelRoot := WithCancel(Background())
	a, cancelA := WithCancel(root)
	b, cancelB := WithCancelCause(WithValue(a, "k", 1))
	c, cancelC := WithCancel(b)
	defer cancelB(nil)
	defer cancelC()
	if isDone(root) || isDone(c) || root.Err() != nil {
		t.Fatal("rien ne doit être annulé au départ")
	}
	cancelA()
	cancelA()
	if !isDone(a) || !isDone(b) || !isDone(c) || isDone(root) {
		t.Fatal("annuler a doit annuler b et c, jamais root")
	}
	if a.Err() != context.Canceled || c.Err() != context.Canceled || Cause(c) != context.Canceled {
		t.Errorf("Err = %v, %v ; Cause = %v ; attendu context.Canceled", a.Err(), c.Err(), Cause(c))
	}
	cancelRoot()

	p, cp := WithCancelCause(Background())
	ch, cch := WithCancel(p)
	defer cch()
	boom := errors.New("boom")
	cp(boom)
	cp(errors.New("second"))
	if p.Err() != context.Canceled || Cause(p) != boom || Cause(ch) != boom || Cause(WithValue(ch, "k", 1)) != boom {
		t.Errorf("Cause = %v / %v, attendu la première cause (boom), propagée aux enfants", Cause(p), Cause(ch))
	}
	if Cause(root) != context.Canceled {
		t.Errorf("Cause sans cause = %v, attendu context.Canceled", Cause(root))
	}
	if x, cx := WithCancel(p); !isDone(x) || Cause(x) != boom {
		t.Error("un enfant créé sous un parent déjà annulé naît annulé, avec la cause du parent")
	} else {
		cx()
	}
	live, cl := WithCancel(Background())
	defer cl()
	if Cause(live) != nil {
		t.Error("Cause d'un contexte actif : nil")
	}
}

func TestDeadlines(t *testing.T) {
	parent, cp := WithTimeout(Background(), 80*time.Millisecond)
	defer cp()
	child, cc := WithTimeout(parent, time.Hour)
	defer cc()
	pd, ok1 := parent.Deadline()
	cd, ok2 := child.Deadline()
	if !ok1 || !ok2 || !cd.Equal(pd) {
		t.Errorf("échéance de l'enfant %v, du parent %v : l'enfant ne peut pas dépasser son parent", cd, pd)
	}
	start := time.Now()
	select {
	case <-child.Done():
	case <-time.After(time.Second):
		t.Fatal("l'enfant n'expire pas")
	}
	if d := time.Since(start); d < 60*time.Millisecond {
		t.Errorf("expiré trop tôt : %v", d)
	}
	if !errors.Is(child.Err(), context.DeadlineExceeded) || Cause(child) != context.DeadlineExceeded {
		t.Errorf("Err = %v, Cause = %v ; attendu context.DeadlineExceeded", child.Err(), Cause(child))
	}
	short, cs := WithTimeout(Background(), time.Hour)
	inner, ci := WithDeadline(short, time.Now().Add(30*time.Millisecond))
	defer ci()
	eventually(t, "un enfant plus court que son parent expire à sa propre échéance", func() bool { return isDone(inner) })
	if isDone(short) {
		t.Error("l'expiration de l'enfant ne doit pas toucher le parent")
	}
	cs()
	past, cpast := WithDeadline(Background(), time.Now().Add(-time.Second))
	defer cpast()
	if past.Err() != context.DeadlineExceeded {
		t.Errorf("échéance passée : Err = %v, attendu DeadlineExceeded tout de suite", past.Err())
	}
	early, ce := WithTimeout(Background(), time.Hour)
	ce()
	if early.Err() != context.Canceled {
		t.Errorf("cancel avant l'échéance : Err = %v, attendu Canceled", early.Err())
	}
}

func TestForeignParent(t *testing.T) {
	before := runtime.NumGoroutine()
	std, cancelStd := context.WithCancelCause(context.Background())
	c, cancel := WithCancel(WithValue(std, "k", "v"))
	defer cancel()
	cancelStd(errors.New("from std"))
	eventually(t, "l'annulation d'un parent standard doit atteindre l'enfant", func() bool { return isDone(c) })
	if c.Err() != context.Canceled || Cause(c) == nil || Cause(c).Error() != "from std" {
		t.Errorf("Err = %v, Cause = %v ; attendu la cause du parent standard", c.Err(), Cause(c))
	}
	// Les goroutines qui surveillent un parent étranger doivent s'arrêter quand l'enfant est annulé.
	longStd, cl := context.WithCancel(context.Background())
	defer cl()
	for range 200 {
		_, cx := WithCancel(longStd)
		cx()
	}
	goroutinesBack(t, before+1, "200 enfants annulés d'un parent standard")
	// Et la bibliothèque standard doit accepter tes contextes comme parents.
	mine, cm := WithCancel(Background())
	stdChild, cs := context.WithCancel(mine)
	defer cs()
	cm()
	eventually(t, "un enfant standard d'un de tes contextes doit être annulé avec lui", func() bool { return isDone(stdChild) })
}

func TestNoGoroutinePerChild(t *testing.T) {
	root, cancel := WithCancel(Background())
	defer cancel()
	before := runtime.NumGoroutine()
	var cancels []context.CancelFunc
	for range 1000 {
		_, c := WithCancel(WithValue(root, "k", 1))
		cancels = append(cancels, c)
	}
	if n := runtime.NumGoroutine() - before; n > 10 {
		t.Errorf("%d goroutines pour 1000 enfants de tes propres contextes : un parent de ton package doit enregistrer ses enfants, sans goroutine", n)
	}
	for _, c := range cancels {
		c()
	}
}

func TestChildrenAreForgotten(t *testing.T) {
	root, cancel := WithCancel(Background())
	defer cancel()
	var m1, m2 runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&m1)
	for range 100_000 {
		_, c := WithCancel(root)
		c()
	}
	runtime.GC()
	runtime.ReadMemStats(&m2)
	if grow := int64(m2.HeapAlloc) - int64(m1.HeapAlloc); grow > 4<<20 {
		t.Errorf("le tas a grossi de %d Kio après 100 000 enfants annulés : un enfant annulé doit être retiré de son parent", grow>>10)
	}
}

func TestConcurrentCancel(t *testing.T) {
	for range 50 {
		root, cancelRoot := WithCancelCause(Background())
		var wg sync.WaitGroup
		var children []context.Context
		var mu sync.Mutex
		for i := range 20 {
			wg.Add(1)
			go func() {
				defer wg.Done()
				c, cc := WithCancel(root)
				mu.Lock()
				children = append(children, c)
				mu.Unlock()
				if i%3 == 0 {
					cc()
				} else {
					defer cc()
				}
				_ = c.Err()
				_ = Cause(c)
			}()
			if i == 10 {
				go cancelRoot(errors.New("race"))
			}
		}
		wg.Wait()
		cancelRoot(errors.New("late"))
		for _, c := range children {
			if !isDone(c) {
				t.Fatal("un enfant créé pendant une annulation concurrente n'a jamais été annulé")
			}
		}
	}
}
