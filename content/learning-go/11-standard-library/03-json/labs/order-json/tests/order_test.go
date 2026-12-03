package lab

import (
	"bytes"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"
)

var cet = time.FixedZone("", 3600)

func sample() Order {
	return Order{
		ID:          "o-1",
		DateOrdered: time.Date(2026, 12, 3, 14, 5, 0, 0, cet),
		CustomerID:  "c-3",
		Items:       []Item{{ID: "x1", Name: "Thing 1", Qty: 2}},
		internalTag: "secret",
	}
}

func TestMarshal(t *testing.T) {
	b, err := json.Marshal(sample())
	if err != nil {
		t.Fatal(err)
	}
	want := `{"id":"o-1","date_ordered":"03 Dec 26 14:05 +0100","customer_id":"c-3","items":[{"id":"x1","name":"Thing 1","qty":2}]}`
	if !sameJSON(t, b, want) {
		t.Fatalf("Marshal =\n%s\nattendu (dans n'importe quel ordre)\n%s", b, want)
	}
	o := sample()
	o.Items = nil
	o.Note = "fragile"
	o.CancelledAt = time.Date(2026, 12, 4, 8, 0, 0, 0, time.UTC)
	b, _ = json.Marshal(o)
	for _, part := range []string{`"items":[]`, `"note":"fragile"`, `"cancelled_at":"2026-12-04T08:00:00Z"`} {
		if !strings.Contains(string(b), part) {
			t.Errorf("Marshal = %s ; attendu %s", b, part)
		}
	}
	if strings.Contains(string(b), "secret") {
		t.Error("un champ non exporté ne doit pas apparaître")
	}
}

func sameJSON(t *testing.T, got []byte, want string) bool {
	t.Helper()
	var a, b any
	if err := json.Unmarshal(got, &a); err != nil {
		t.Fatalf("JSON invalide : %s", got)
	}
	json.Unmarshal([]byte(want), &b)
	ja, _ := json.Marshal(a) // les clés des maps sont triées : l'ordre d'origine ne compte plus
	jb, _ := json.Marshal(b)
	return string(ja) == string(jb)
}

func TestUnmarshal(t *testing.T) {
	in := `{"id":"o-2","date_ordered":"01 Jan 27 09:30 -0500","customer_id":"c-9","items":[{"id":"a","name":"A","qty":1},{"id":"b","name":"B","qty":3}],"extra":"ignored"}`
	var o Order
	if err := json.Unmarshal([]byte(in), &o); err != nil {
		t.Fatal(err)
	}
	if o.ID != "o-2" || o.CustomerID != "c-9" || len(o.Items) != 2 || o.Items[1].Qty != 3 {
		t.Fatalf("Unmarshal = %+v", o)
	}
	if !o.DateOrdered.Equal(time.Date(2027, 1, 1, 14, 30, 0, 0, time.UTC)) {
		t.Fatalf("DateOrdered = %v", o.DateOrdered)
	}
	var z Order
	if err := json.Unmarshal([]byte(`{"id":"o-3","date_ordered":null}`), &z); err != nil || !z.DateOrdered.IsZero() || z.ID != "o-3" {
		t.Fatalf("date null : %+v, %v", z, err)
	}
	err := json.Unmarshal([]byte(`{"id":"o-4","date_ordered":"2026-12-03"}`), &z)
	if err == nil || !strings.Contains(err.Error(), "date_ordered") {
		t.Fatalf("date invalide : err = %v ; attendu une erreur qui cite date_ordered", err)
	}
}

func TestRoundTrip(t *testing.T) {
	o := sample()
	o.Note = "n"
	o.CancelledAt = time.Date(2026, 12, 4, 8, 0, 0, 0, time.UTC)
	b, _ := json.Marshal(o)
	var back Order
	if err := json.Unmarshal(b, &back); err != nil {
		t.Fatal(err)
	}
	if back.ID != o.ID || !back.DateOrdered.Equal(o.DateOrdered) || !back.CancelledAt.Equal(o.CancelledAt) || back.Note != "n" || len(back.Items) != 1 {
		t.Fatalf("aller-retour : %+v", back)
	}
}

func TestStreams(t *testing.T) {
	orders := []Order{sample(), sample()}
	orders[1].ID = "o-2"
	var buf bytes.Buffer
	if err := EncodeStream(&buf, orders); err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSuffix(buf.String(), "\n"), "\n")
	if len(lines) != 2 || !strings.Contains(lines[1], `"id":"o-2"`) || !strings.Contains(lines[1], `"date_ordered":"03 Dec 26 14:05 +0100"`) {
		t.Fatalf("EncodeStream = %q ; attendu une commande JSON par ligne", buf.String())
	}
	var ids []string
	n, err := DecodeStream(&buf, func(o Order) error { ids = append(ids, o.ID); return nil })
	if err != nil || n != 2 || strings.Join(ids, ",") != "o-1,o-2" {
		t.Fatalf("DecodeStream = %d, %v, %v", n, err, ids)
	}
	bad := `{"id":"a","date_ordered":null}
{"id":"b","date_ordered":null}
{"id":"c","date_ordered":"hier"}
{"id":"d","date_ordered":null}`
	n, err = DecodeStream(strings.NewReader(bad), func(Order) error { return nil })
	if n != 2 || err == nil || !strings.HasPrefix(err.Error(), "order 3: ") {
		t.Fatalf("DecodeStream(mauvaise date) = %d, %v ; attendu 2 et \"order 3: …\"", n, err)
	}
	stop := errors.New("quota reached")
	n, err = DecodeStream(strings.NewReader(bad), func(o Order) error {
		if o.ID == "b" {
			return stop
		}
		return nil
	})
	if n != 1 || !errors.Is(err, stop) || !strings.HasPrefix(err.Error(), "order 2 (b): ") {
		t.Fatalf("DecodeStream(fn en erreur) = %d, %v", n, err)
	}
	n, err = DecodeStream(strings.NewReader(`{"id":"a"} {"id":`), func(Order) error { return nil })
	if n != 1 || err == nil || !strings.HasPrefix(err.Error(), "order 2: ") {
		t.Fatalf("DecodeStream(JSON tronqué) = %d, %v", n, err)
	}
	if n, err := DecodeStream(strings.NewReader(""), nil); n != 0 || err != nil {
		t.Fatalf("flux vide : %d, %v", n, err)
	}
}
