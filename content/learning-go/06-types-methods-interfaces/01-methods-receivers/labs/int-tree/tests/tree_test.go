package lab

import (
	"slices"
	"testing"
)

func safely(t *testing.T, what string, f func()) {
	t.Helper()
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("%s a paniqué : %v", what, r)
		}
	}()
	f()
}

func TestEmptyTreeIsNil(t *testing.T) {
	var root *IntTree
	safely(t, "les méthodes sur un arbre nil", func() {
		if root.Contains(1) {
			t.Error("un arbre vide ne contient rien")
		}
		if n := root.Len(); n != 0 {
			t.Errorf("Len() d'un arbre vide = %d, attendu 0", n)
		}
		if got := root.InOrder(); len(got) != 0 {
			t.Errorf("InOrder() d'un arbre vide = %v", got)
		}
	})
}

func TestInsertBuildsOneTree(t *testing.T) {
	var root *IntTree
	safely(t, "Insert", func() {
		for _, v := range []int{50, 30, 70, 20, 40, 60, 80, 30, 70} {
			root = root.Insert(v)
		}
		if got := root.InOrder(); !slices.Equal(got, []int{20, 30, 40, 50, 60, 70, 80}) {
			t.Fatalf("InOrder() = %v", got)
		}
		if root.Len() != 7 {
			t.Errorf("Len() = %d, attendu 7 (pas de doublon)", root.Len())
		}
		for _, v := range []int{20, 50, 80} {
			if !root.Contains(v) {
				t.Errorf("Contains(%d) = false", v)
			}
		}
		for _, v := range []int{0, 45, 90} {
			if root.Contains(v) {
				t.Errorf("Contains(%d) = true", v)
			}
		}
	})
}

func TestInsertKeepsTheSameRoot(t *testing.T) {
	safely(t, "Insert", func() {
		root := (*IntTree)(nil).Insert(10)
		again := root.Insert(5)
		if again != root {
			t.Error("insérer dans un arbre non vide doit renvoyer la même racine, modifiée sur place")
		}
		if !root.Contains(5) {
			t.Error("la valeur insérée doit être visible depuis la racine d'origine")
		}
	})
}

func TestTallyKeepsCounts(t *testing.T) {
	var tl Tally
	tl.Record("w1")
	tl.Record("w2")
	tl.Record("w1")
	if tl.Count("w1") != 2 || tl.Count("w2") != 1 || tl.Count("w3") != 0 {
		t.Errorf("comptes : w1=%d w2=%d w3=%d, attendu 2 1 0", tl.Count("w1"), tl.Count("w2"), tl.Count("w3"))
	}
	if tl.Total() != 3 {
		t.Errorf("Total() = %d, attendu 3", tl.Total())
	}
}

func TestTallySharedThroughPointer(t *testing.T) {
	tl := &Tally{}
	record := tl.Record // valeur de méthode, liée à tl
	record("a")
	record("a")
	if tl.Total() != 2 {
		t.Errorf("Total() = %d après deux appels d'une valeur de méthode, attendu 2", tl.Total())
	}
}
