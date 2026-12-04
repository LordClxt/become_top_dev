package csvx_test

import (
	"encoding/csv"
	"errors"
	"reflect"
	"strconv"
	"strings"
	"testing"

	"relay/csvx"
)

type MyData struct {
	Name   string `csv:"name"`
	Age    int    `csv:"age"`
	HasPet bool   `csv:"has_pet"`
}

type Level string

type JobReport struct {
	ID       uint64  `csv:"id"`
	Queue    string  `csv:"queue"`
	Attempts int8    `csv:"attempts"`
	Duration float64 `csv:"duration_s"`
	Level    Level   `csv:"level"`
	Worker   *string `csv:"worker"`
	Retry    *int    `csv:"retry_in"`
	Region   string  // pas d'étiquette : colonne "Region"
	Internal string  `csv:"-"`
	secret   string  `csv:"secret"`
	Ratio    float32 `csv:"ratio"`
}

func ptr[T any](v T) *T { return &v }

func noPanic(t *testing.T, name string, f func()) {
	t.Helper()
	defer func() {
		if r := recover(); r != nil {
			t.Errorf("%s : panique %q", name, r)
		}
	}()
	f()
}

func TestBookExample(t *testing.T) {
	data := "name,age,has_pet\nJon,\"100\",true\n\"Fred \"\"The Hammer\"\" Smith\",42,false\nMartha,37,\"true\"\n"
	rows, err := csv.NewReader(strings.NewReader(data)).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	var got []MyData
	if err := csvx.Unmarshal(rows, &got); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}
	want := []MyData{{"Jon", 100, true}, {`Fred "The Hammer" Smith`, 42, false}, {"Martha", 37, true}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v\nwant %+v", got, want)
	}
	out, err := csvx.Marshal(got)
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}
	if !reflect.DeepEqual(out, rows) {
		t.Errorf("Marshal = %q\nwant %q", out, rows)
	}
}

func TestMarshalAllKinds(t *testing.T) {
	in := []JobReport{
		{ID: 18446744073709551615, Queue: "mail", Attempts: -3, Duration: 0.25, Level: "warn", Worker: ptr("w-1"), Retry: ptr(30), Region: "eu", Internal: "x", secret: "y", Ratio: 0.1},
		{ID: 2, Queue: "sms"},
	}
	var out [][]string
	noPanic(t, "Marshal", func() {
		var err error
		out, err = csvx.Marshal(in)
		if err != nil {
			t.Fatalf("Marshal: %v", err)
		}
	})
	want := [][]string{
		{"id", "queue", "attempts", "duration_s", "level", "worker", "retry_in", "Region", "ratio"},
		{"18446744073709551615", "mail", "-3", "0.25", "warn", "w-1", "30", "eu", "0.1"},
		{"2", "sms", "0", "0", "", "", "", "", "0"},
	}
	if !reflect.DeepEqual(out, want) {
		t.Errorf("Marshal =\n%q\nwant\n%q", out, want)
	}
}

func TestMarshalEmptyAndBadTargets(t *testing.T) {
	noPanic(t, "Marshal(vide)", func() {
		out, err := csvx.Marshal([]MyData{})
		if err != nil || !reflect.DeepEqual(out, [][]string{{"name", "age", "has_pet"}}) {
			t.Errorf("Marshal([]MyData{}) = %q, %v ; want l'en-tête seul", out, err)
		}
	})
	for name, v := range map[string]any{"nil": nil, "struct": MyData{}, "[]int": []int{1}, "*[]MyData": &[]MyData{}} {
		noPanic(t, "Marshal("+name+")", func() {
			if _, err := csvx.Marshal(v); !errors.Is(err, csvx.ErrBadTarget) {
				t.Errorf("Marshal(%s) err = %v, want ErrBadTarget", name, err)
			}
		})
	}
	type Bad struct {
		Tags []string `csv:"tags"`
	}
	noPanic(t, "Marshal([]Bad)", func() {
		if _, err := csvx.Marshal([]Bad{{}}); !errors.Is(err, csvx.ErrUnsupported) {
			t.Errorf("champ []string : err = %v, want ErrUnsupported", err)
		}
	})
}

func TestUnmarshalAnyOrderAndPointers(t *testing.T) {
	rows := [][]string{
		{"ratio", "worker", "queue", "unknown", "id", "attempts", "Region", "level", "retry_in", "duration_s", "secret", "Internal"},
		{"0.5", "w-9", "mail", "zzz", "7", "-2", "us", "info", "", "1.5", "s", "i"},
		{"0", "", "sms", "", "8", "0", "", "", "15", "0", "", ""},
	}
	var got []JobReport
	noPanic(t, "Unmarshal", func() {
		if err := csvx.Unmarshal(rows, &got); err != nil {
			t.Fatalf("Unmarshal: %v", err)
		}
	})
	want := []JobReport{
		{ID: 7, Queue: "mail", Attempts: -2, Duration: 1.5, Level: "info", Worker: ptr("w-9"), Region: "us", Ratio: 0.5},
		{ID: 8, Queue: "sms", Retry: ptr(15)},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got  %+v\nwant %+v\n(colonnes dans n'importe quel ordre, colonne inconnue ignorée, cellule vide = pointeur nil, csv:\"-\" et champ non exporté ignorés)", got, want)
	}
}

func TestUnmarshalReplacesAndMissingColumns(t *testing.T) {
	got := []MyData{{"old", 1, true}}
	noPanic(t, "Unmarshal", func() {
		if err := csvx.Unmarshal([][]string{{"name"}, {"Ana"}}, &got); err != nil {
			t.Fatalf("Unmarshal: %v", err)
		}
	})
	if !reflect.DeepEqual(got, []MyData{{Name: "Ana"}}) {
		t.Errorf("got %+v, want [{Name:Ana}] : l'ancien contenu est remplacé, les colonnes absentes restent à zéro", got)
	}
	noPanic(t, "Unmarshal(en-tête seul)", func() {
		if err := csvx.Unmarshal([][]string{{"name"}}, &got); err != nil || len(got) != 0 {
			t.Errorf("en-tête seul : got %+v, %v ; want une slice vide", got, err)
		}
	})
}

func TestUnmarshalErrors(t *testing.T) {
	var got []JobReport
	noPanic(t, "Unmarshal(nil rows)", func() {
		if err := csvx.Unmarshal(nil, &got); !errors.Is(err, csvx.ErrNoHeader) {
			t.Errorf("aucune ligne : err = %v, want ErrNoHeader", err)
		}
	})
	var nilSlicePtr *[]MyData
	for name, v := range map[string]any{"nil": nil, "slice": []MyData{}, "*MyData": &MyData{}, "*[]int": &[]int{}, "pointeur nil": nilSlicePtr} {
		noPanic(t, "Unmarshal("+name+")", func() {
			if err := csvx.Unmarshal([][]string{{"name"}}, v); !errors.Is(err, csvx.ErrBadTarget) {
				t.Errorf("Unmarshal dans %s : err = %v, want ErrBadTarget", name, err)
			}
		})
	}
	cases := []struct {
		name   string
		rows   [][]string
		line   int
		column string
		target error
	}{
		{"ligne courte", [][]string{{"id", "queue"}, {"1", "a"}, {"2"}}, 3, "", csvx.ErrFieldCount},
		{"ligne longue", [][]string{{"id"}, {"1", "x"}}, 2, "", csvx.ErrFieldCount},
		{"entier invalide", [][]string{{"queue", "id"}, {"a", "1"}, {"b", "deux"}}, 3, "id", strconv.ErrSyntax},
		{"int8 trop grand", [][]string{{"attempts"}, {"300"}}, 2, "attempts", strconv.ErrRange},
		{"uint négatif", [][]string{{"id"}, {"-1"}}, 2, "id", strconv.ErrSyntax},
		{"pointeur invalide", [][]string{{"retry_in"}, {"soon"}}, 2, "retry_in", strconv.ErrSyntax},
		{"float invalide", [][]string{{"duration_s"}, {"1,5"}}, 2, "duration_s", strconv.ErrSyntax},
	}
	for _, c := range cases {
		noPanic(t, c.name, func() {
			err := csvx.Unmarshal(c.rows, &got)
			var pe *csvx.ParseError
			if !errors.As(err, &pe) {
				t.Errorf("%s : err = %v, want *csvx.ParseError", c.name, err)
				return
			}
			if pe.Line != c.line || pe.Column != c.column || !errors.Is(err, c.target) {
				t.Errorf("%s : ParseError{Line:%d Column:%q Err:%v}, want Line %d, Column %q, Err qui enveloppe %v", c.name, pe.Line, pe.Column, pe.Err, c.line, c.column, c.target)
			}
		})
	}
}

func TestRoundTrip(t *testing.T) {
	in := []JobReport{
		{ID: 1, Queue: "a,b", Attempts: 127, Duration: 1e-9, Level: "x", Worker: ptr(""), Region: "r", Ratio: 3.25},
		{ID: 3, Duration: 123456.789, Retry: ptr(-5)},
	}
	var rows [][]string
	var back []JobReport
	noPanic(t, "aller-retour", func() {
		var err error
		if rows, err = csvx.Marshal(in); err != nil {
			t.Fatal(err)
		}
		if err = csvx.Unmarshal(rows, &back); err != nil {
			t.Fatal(err)
		}
	})
	in[0].Worker = nil // une chaîne vide pointée s'écrit "" et se relit nil : limite assumée du format
	if !reflect.DeepEqual(back, in) {
		t.Errorf("aller-retour :\n got %+v\nwant %+v", back, in)
	}
}
