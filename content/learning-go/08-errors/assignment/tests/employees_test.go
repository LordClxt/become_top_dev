package lab

import (
	"encoding/csv"
	"errors"
	"slices"
	"strings"
	"testing"
)

func TestSentinelAndType(t *testing.T) {
	if ErrInvalidID == nil || ErrInvalidID.Error() != "invalid ID" {
		t.Fatalf("ErrInvalidID = %v ; attendu une sentinelle de message \"invalid ID\"", ErrInvalidID)
	}
	var err error = &EmptyFieldError{Field: "Title"}
	if err.Error() != "empty field Title" {
		t.Fatalf("EmptyFieldError.Error() = %q ; attendu \"empty field Title\"", err.Error())
	}
}

func TestValidateAll(t *testing.T) {
	if err := ValidateEmployee(Employee{"ab12-345", "Ana", "Lopez", "Dev"}); err != nil {
		t.Fatalf("salarié valide : %v (%T) ; attendu nil", err, err)
	}
	err := ValidateEmployee(Employee{ID: "nope", LastName: "Lopez"})
	if err == nil {
		t.Fatal("salarié invalide : nil")
	}
	if !errors.Is(err, ErrInvalidID) {
		t.Error("errors.Is(err, ErrInvalidID) doit être vrai pour l'ID \"nope\"")
	}
	if !strings.Contains(err.Error(), `invalid ID: "nope"`) {
		t.Errorf("le message doit citer l'ID fautif : %q", err.Error())
	}
	fe, ok := errors.AsType[*EmptyFieldError](err)
	if !ok || fe.Field != "FirstName" {
		t.Errorf("la première *EmptyFieldError doit concerner FirstName, pas %+v", fe)
	}
	multi, ok := err.(interface{ Unwrap() []error })
	if !ok || len(multi.Unwrap()) != 3 {
		t.Fatalf("attendu 3 erreurs regroupées (ID, FirstName, Title), obtenu %v", err)
	}
	if empty := ValidateEmployee(Employee{}); !errors.As(empty, new(*EmptyFieldError)) || errors.Is(empty, ErrInvalidID) {
		t.Errorf("un ID vide est un champ vide, pas un ID invalide : %v", empty)
	}
}

func TestReport(t *testing.T) {
	cases := []struct {
		e    Employee
		want []string
	}{
		{Employee{"ab12-345", "Ana", "Lopez", "Dev"}, []string{"ab12-345: ok"}},
		{Employee{ID: "x-1", FirstName: "Bob", LastName: "Li"}, []string{"x-1: invalid ID", "x-1: missing Title"}},
		{Employee{Title: "Ops"}, []string{": missing ID", ": missing FirstName", ": missing LastName"}},
	}
	for _, c := range cases {
		if got := Report(c.e); !slices.Equal(got, c.want) {
			t.Errorf("Report(%+v) = %q ; attendu %q", c.e, got, c.want)
		}
	}
}

func TestLoadCSV(t *testing.T) {
	ok := "id,first,last,title\nab12-345,Ana,Lopez,Dev\ncd34-678,Bob,Li,Ops\n"
	emps, err := LoadCSV(strings.NewReader(ok))
	if err != nil || len(emps) != 2 || emps[1].Title != "Ops" {
		t.Fatalf("LoadCSV valide = %+v, %v", emps, err)
	}
	if emps, err := LoadCSV(strings.NewReader("")); err != nil || len(emps) != 0 {
		t.Fatalf("fichier vide = %+v, %v ; attendu aucun salarié et nil", emps, err)
	}
	bad := "id,first,last,title\nab12-345,Ana,Lopez,Dev\ncd34-678,Bob\n"
	emps, err = LoadCSV(strings.NewReader(bad))
	if err == nil {
		t.Fatal("un enregistrement incomplet doit renvoyer une erreur")
	}
	if emps != nil {
		t.Errorf("en cas d'erreur, LoadCSV renvoie nil, pas %+v", emps)
	}
	if !errors.Is(err, csv.ErrFieldCount) {
		t.Errorf("errors.Is(err, csv.ErrFieldCount) doit être vrai : %v", err)
	}
	if !strings.HasPrefix(err.Error(), "record 3: ") {
		t.Errorf("le message doit commencer par \"record 3: \" : %q", err.Error())
	}
}
