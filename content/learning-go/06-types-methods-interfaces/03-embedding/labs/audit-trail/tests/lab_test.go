package lab

import (
	"reflect"
	"testing"
)

func TestTouchRecordsHistory(t *testing.T) {
	var d Document
	d.Touch("ana")
	d.Touch("bob")
	d.Touch("bob")
	if d.CreatedBy != "ana" || d.UpdatedBy != "bob" || d.Version != 3 {
		t.Fatalf("après trois Touch : CreatedBy=%q UpdatedBy=%q Version=%d ; attendu ana, bob, 3", d.CreatedBy, d.UpdatedBy, d.Version)
	}
}

func TestDescribeOnValue(t *testing.T) {
	var d Document
	d.Touch("ana")
	d.Touch("bob")
	var desc Describer = d // une valeur Document doit suffire
	if got := desc.Describe(); got != "v2 by bob" {
		t.Fatalf("Describe() = %q, attendu %q", got, "v2 by bob")
	}
}

func TestInvoiceKeepsItsOwnVersion(t *testing.T) {
	inv := Invoice{Number: "F-12", Version: "2024-A"}
	inv.Touch("ana")
	if inv.Version != "2024-A" {
		t.Errorf("Invoice.Version = %q : Touch ne doit pas toucher à la version du modèle", inv.Version)
	}
	if inv.Audit.Version != 1 || inv.UpdatedBy != "ana" {
		t.Errorf("Audit.Version=%d UpdatedBy=%q, attendu 1 et ana", inv.Audit.Version, inv.UpdatedBy)
	}
}

func TestTouchAll(t *testing.T) {
	d := Document{Title: "Spec"}
	inv := Invoice{Number: "F-1"}
	TouchAll([]Toucher{&d, &inv}, "zoe")
	TouchAll([]Toucher{&d}, "max")
	if d.Version != 2 || d.CreatedBy != "zoe" || d.UpdatedBy != "max" {
		t.Errorf("document : %+v", d.Audit)
	}
	if inv.Audit.Version != 1 || inv.CreatedBy != "zoe" {
		t.Errorf("facture : %+v", inv.Audit)
	}
}

func TestBaseNotifier(t *testing.T) {
	b := &Base{}
	b.Notify("hello")
	if got := b.Sent(); !reflect.DeepEqual(got, []string{"[base] hello"}) {
		t.Fatalf("Base : Sent() = %q", got)
	}
}

func TestSlackNotifier(t *testing.T) {
	s := NewSlack()
	s.Notify("deploy done")
	s.Notify("rollback")
	want := []string{":rocket: deploy done", ":rocket: rollback"}
	if got := s.Sent(); !reflect.DeepEqual(got, want) {
		t.Fatalf("Slack : Sent() = %q, attendu %q", got, want)
	}
	if got := s.Format("x"); got != ":rocket: x" {
		t.Fatalf("Slack.Format = %q", got)
	}
}

func TestSlackStillEmbedsBase(t *testing.T) {
	f, ok := reflect.TypeOf(Slack{}).FieldByName("Base")
	if !ok || !f.Anonymous {
		t.Fatal("Slack doit embarquer Base")
	}
}
