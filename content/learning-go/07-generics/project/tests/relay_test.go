package lab

import (
	"cmp"
	"iter"
	"math/rand"
	"slices"
	"testing"
)

type Job struct {
	ID       string
	Priority int // 1 = le plus urgent
	Seq      int // ordre d'arrivée
	Queue    string
}

func byUrgency(a, b Job) bool {
	if a.Priority != b.Priority {
		return a.Priority < b.Priority
	}
	return a.Seq < b.Seq
}

func jobs() []Job {
	return []Job{
		{"a", 3, 1, "mail"}, {"b", 1, 2, "pdf"}, {"c", 2, 3, "mail"},
		{"d", 1, 4, "mail"}, {"e", 5, 5, "pdf"}, {"f", 2, 6, "sms"},
	}
}

func ids(js []Job) []string {
	var out []string
	for _, j := range js {
		out = append(out, j.ID)
	}
	return out
}

// ---- Jalon 1 ----

func TestM1PopOrder(t *testing.T) {
	q := NewPriorityQueue(byUrgency)
	for _, j := range jobs() {
		q.Push(j)
	}
	if q.Len() != 6 {
		t.Fatalf("Len = %d ; attendu 6", q.Len())
	}
	if top, ok := q.Peek(); !ok || top.ID != "b" || q.Len() != 6 {
		t.Fatalf("Peek = %v, %v (Len %d) ; attendu b, true, sans retirer", top.ID, ok, q.Len())
	}
	var got []Job
	for q.Len() > 0 {
		j, _ := q.Pop()
		got = append(got, j)
	}
	if want := []string{"b", "d", "c", "f", "a", "e"}; !slices.Equal(ids(got), want) {
		t.Fatalf("ordre de sortie %v ; attendu %v", ids(got), want)
	}
	if _, ok := q.Pop(); ok {
		t.Fatal("Pop sur une file vide doit renvoyer false")
	}
	if _, ok := q.Peek(); ok {
		t.Fatal("Peek sur une file vide doit renvoyer false")
	}
}

func TestM1AnyTypeAndOrder(t *testing.T) {
	max := NewPriorityQueue(func(a, b int) bool { return a > b })
	min := NewPriorityQueue(cmp.Less[string])
	r := rand.New(rand.NewSource(7))
	var all []int
	for range 500 {
		v := r.Intn(1000)
		all = append(all, v)
		max.Push(v)
	}
	for _, s := range []string{"relay", "go", "laravel", "api"} {
		min.Push(s)
	}
	slices.Sort(all)
	slices.Reverse(all)
	for i, want := range all {
		if got, _ := max.Pop(); got != want {
			t.Fatalf("pop n°%d = %d ; attendu %d (file max sur 500 entiers)", i, got, want)
		}
	}
	var words []string
	for min.Len() > 0 {
		w, _ := min.Pop()
		words = append(words, w)
	}
	if !slices.Equal(words, []string{"api", "go", "laravel", "relay"}) {
		t.Fatalf("file min de strings : %v", words)
	}
}

func TestM1Logarithmic(t *testing.T) {
	calls := 0
	q := NewPriorityQueue(func(a, b int) bool { calls++; return a < b })
	const n = 1 << 14
	for i := n; i > 0; i-- {
		q.Push(i)
	}
	for q.Len() > 0 {
		q.Pop()
	}
	// Un tas binaire fait de l'ordre de 3 n log2(n) comparaisons ; une file triée par insertion en fait ~n²/2.
	if limit := 4 * n * 14; calls > limit {
		t.Fatalf("%d comparaisons pour %d Push et Pop ; attendu moins de %d (O(log n) par opération)", calls, n, limit)
	}
}

// ---- Jalon 2 ----

func TestM2GroupBy(t *testing.T) {
	g := GroupBy(jobs(), func(j Job) string { return j.Queue })
	if len(g) != 3 {
		t.Fatalf("%d groupes ; attendu 3", len(g))
	}
	if !slices.Equal(ids(g["mail"]), []string{"a", "c", "d"}) || !slices.Equal(ids(g["pdf"]), []string{"b", "e"}) || !slices.Equal(ids(g["sms"]), []string{"f"}) {
		t.Fatalf("groupes : %v", g)
	}
	byPrio := GroupBy(jobs(), func(j Job) int { return j.Priority })
	if !slices.Equal(ids(byPrio[1]), []string{"b", "d"}) {
		t.Fatalf("groupe de priorité 1 : %v", ids(byPrio[1]))
	}
	if empty := GroupBy([]Job(nil), func(j Job) string { return j.Queue }); empty == nil || len(empty) != 0 {
		t.Fatalf("GroupBy d'une liste vide doit renvoyer une map vide utilisable, pas %v", empty)
	}
}

func TestM2Partition(t *testing.T) {
	urgent, rest := Partition(jobs(), func(j Job) bool { return j.Priority <= 2 })
	if !slices.Equal(ids(urgent), []string{"b", "c", "d", "f"}) || !slices.Equal(ids(rest), []string{"a", "e"}) {
		t.Fatalf("Partition = %v / %v", ids(urgent), ids(rest))
	}
	evens, odds := Partition([]int{1, 2, 3, 4}, func(n int) bool { return n%2 == 0 })
	if !slices.Equal(evens, []int{2, 4}) || !slices.Equal(odds, []int{1, 3}) {
		t.Fatalf("Partition d'entiers = %v / %v", evens, odds)
	}
}

func TestM2Batch(t *testing.T) {
	xs := []int{1, 2, 3, 4, 5, 6, 7}
	got := Batch(xs, 3)
	if len(got) != 3 || !slices.Equal(got[0], []int{1, 2, 3}) || !slices.Equal(got[2], []int{7}) {
		t.Fatalf("Batch(7 éléments, 3) = %v", got)
	}
	got[0] = append(got[0], 99) // ne doit pas écraser xs[3]
	got[1][0] = -1
	if !slices.Equal(xs, []int{1, 2, 3, 4, 5, 6, 7}) {
		t.Fatalf("modifier un paquet a modifié l'entrée : %v", xs)
	}
	if got := Batch(xs, 0); len(got) != 7 {
		t.Fatalf("Batch(…, 0) doit faire des paquets de 1, pas %v", got)
	}
	if got := Batch([]string(nil), 2); len(got) != 0 {
		t.Fatalf("Batch d'une liste vide = %v", got)
	}
}

// ---- Jalon 3 ----

func TestM3DrainBreak(t *testing.T) {
	q := NewPriorityQueue(byUrgency)
	for _, j := range jobs() {
		q.Push(j)
	}
	var got []string
	for j := range q.Drain() {
		got = append(got, j.ID)
		if len(got) == 2 {
			break
		}
	}
	if !slices.Equal(got, []string{"b", "d"}) || q.Len() != 4 {
		t.Fatalf("Drain avec break après 2 : %v, Len %d ; attendu [b d] et 4 restants", got, q.Len())
	}
	got = nil
	for j := range q.Drain() {
		got = append(got, j.ID)
	}
	if !slices.Equal(got, []string{"c", "f", "a", "e"}) || q.Len() != 0 {
		t.Fatalf("second Drain : %v, Len %d", got, q.Len())
	}
}

func counting(n int, read *int) iter.Seq[int] {
	return func(yield func(int) bool) {
		for i := 1; i <= n; i++ {
			*read++
			if !yield(i) {
				return
			}
		}
	}
}

func TestM3Batches(t *testing.T) {
	read := 0
	var got [][]int
	for b := range Batches(counting(7, &read), 3) {
		got = append(got, b)
	}
	if len(got) != 3 || !slices.Equal(got[0], []int{1, 2, 3}) || !slices.Equal(got[1], []int{4, 5, 6}) || !slices.Equal(got[2], []int{7}) {
		t.Fatalf("Batches(1..7, 3) = %v", got)
	}
	got[0][0] = 100
	if got[1][0] != 4 {
		t.Fatal("les paquets partagent leur mémoire : chaque paquet doit être un nouveau slice")
	}
	read = 0
	for b := range Batches(counting(1000, &read), 4) {
		if b[0] == 5 {
			break
		}
	}
	if read != 8 {
		t.Fatalf("%d valeurs lues pour 2 paquets de 4 ; attendu 8 (paresseux)", read)
	}
}

func TestM3Pipeline(t *testing.T) {
	q := NewPriorityQueue(byUrgency)
	for _, j := range jobs() {
		q.Push(j)
	}
	var sent [][]string
	defer func() {
		if p := recover(); p != nil {
			t.Fatalf("break dans Batches(q.Drain()) a paniqué : %v", p)
		}
	}()
	for b := range Batches(q.Drain(), 4) {
		sent = append(sent, ids(b))
		break
	}
	if len(sent) != 1 || !slices.Equal(sent[0], []string{"b", "d", "c", "f"}) || q.Len() != 2 {
		t.Fatalf("premier paquet %v, Len %d ; attendu [b d c f] et 2 restants", sent, q.Len())
	}
	if got := slices.Collect(Batches(slices.Values([]int{}), 3)); len(got) != 0 {
		t.Fatalf("Batches d'une séquence vide = %v ; attendu aucun paquet", got)
	}
}
