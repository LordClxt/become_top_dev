package ch16_test

import (
	"errors"
	"math"
	"reflect"
	"testing"
	"unsafe"

	"relay/ch16"
)

func noPanic(t *testing.T, name string, f func()) {
	t.Helper()
	defer func() {
		if r := recover(); r != nil {
			t.Errorf("%s : panique %q", name, r)
		}
	}()
	f()
}

// ---------- Exercice 1 ----------

type Kind string

type Signup struct {
	Name     string `minStrlen:"3"`
	Email    string `minStrlen:"5"`
	Nick     string
	Age      int    `minStrlen:"10"`
	Plan     Kind   `minStrlen:"4"`
	password string `minStrlen:"8"`
	Bio      string `minStrlen:"0"`
}

func lengthErrors(t *testing.T, err error) map[string]ch16.LengthError {
	t.Helper()
	out := map[string]ch16.LengthError{}
	if err == nil {
		return out
	}
	u, ok := err.(interface{ Unwrap() []error })
	if !ok {
		t.Fatalf("err = %v (%T) : réunis les erreurs avec errors.Join", err, err)
	}
	for _, e := range u.Unwrap() {
		var le *ch16.LengthError
		if !errors.As(e, &le) {
			t.Fatalf("erreur inattendue dans le Join : %v (%T), want *ch16.LengthError", e, e)
		}
		out[le.Field] = *le
	}
	return out
}

func TestValidateOK(t *testing.T) {
	s := Signup{Name: "Ana", Email: "a@b.c", Plan: "free", password: "12345678"}
	noPanic(t, "Validate", func() {
		if err := ch16.ValidateStringLength(s); err != nil {
			t.Errorf("structure valide : err = %v, want nil", err)
		}
		if err := ch16.ValidateStringLength(&s); err != nil {
			t.Errorf("pointeur vers structure valide : err = %v, want nil", err)
		}
	})
}

func TestValidateAllErrors(t *testing.T) {
	s := Signup{Name: "Al", Email: "", Nick: "", Age: 1, Plan: "pro", password: "short"}
	var err error
	noPanic(t, "Validate", func() { err = ch16.ValidateStringLength(s) })
	got := lengthErrors(t, err)
	want := map[string]ch16.LengthError{
		"Name":     {Field: "Name", Min: 3, Got: 2},
		"Email":    {Field: "Email", Min: 5, Got: 0},
		"Plan":     {Field: "Plan", Min: 4, Got: 3},
		"password": {Field: "password", Min: 8, Got: 5},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("erreurs = %+v\nwant %+v\n(tous les champs de texte étiquetés, types nommés et champs non exportés compris ; Age n'est pas du texte)", got, want)
	}
}

func TestValidateUnicodeLength(t *testing.T) {
	type S struct {
		City string `minStrlen:"6"`
	}
	// La longueur d'une chaîne Go est en octets : « Évry » fait 5 octets.
	err := ch16.ValidateStringLength(S{City: "Évry"})
	got := lengthErrors(t, err)
	if got["City"].Got != 5 {
		t.Errorf("Got = %d, want 5 (len d'une chaîne = octets, comme Value.Len)", got["City"].Got)
	}
}

func TestValidateBadInput(t *testing.T) {
	var nilPtr *Signup
	for name, v := range map[string]any{"nil": nil, "int": 3, "string": "abc", "pointeur nil": nilPtr, "slice": []Signup{}} {
		noPanic(t, "Validate("+name+")", func() {
			if err := ch16.ValidateStringLength(v); !errors.Is(err, ch16.ErrNotStruct) {
				t.Errorf("Validate(%s) err = %v, want ErrNotStruct", name, err)
			}
		})
	}
	type BadTag struct {
		A string `minStrlen:"trois"`
		B string `minStrlen:"-1"`
		C string `minStrlen:"2"`
	}
	var err error
	noPanic(t, "Validate(BadTag)", func() { err = ch16.ValidateStringLength(BadTag{}) })
	var te *ch16.TagError
	if !errors.As(err, &te) || te.Field != "A" {
		t.Errorf("étiquette invalide : err = %v, want une *ch16.TagError pour A", err)
	}
	u, ok := err.(interface{ Unwrap() []error })
	if !ok || len(u.Unwrap()) != 3 {
		t.Errorf("want 3 erreurs réunies (TagError A, TagError B, LengthError C), got %v", err)
	}
}

// ---------- Exercice 2 ----------

func TestLayoutOrderInfo(t *testing.T) {
	var o ch16.OrderInfo
	r, ok := ch16.Layout(o)
	if !ok {
		t.Fatal("Layout(OrderInfo{}) : ok = false")
	}
	want := ch16.Report{
		Size: unsafe.Sizeof(o),
		Fields: []ch16.FieldLayout{
			{"OrderCode", unsafe.Offsetof(o.OrderCode), unsafe.Sizeof(o.OrderCode)},
			{"Amount", unsafe.Offsetof(o.Amount), unsafe.Sizeof(o.Amount)},
			{"OrderNumber", unsafe.Offsetof(o.OrderNumber), unsafe.Sizeof(o.OrderNumber)},
			{"Items", unsafe.Offsetof(o.Items), unsafe.Sizeof(o.Items)},
			{"IsReady", unsafe.Offsetof(o.IsReady), unsafe.Sizeof(o.IsReady)},
		},
		Padding: 56 - (4 + 8 + 2 + 24 + 1),
	}
	if !reflect.DeepEqual(r, want) {
		t.Errorf("Layout(OrderInfo) = %+v\nwant %+v", r, want)
	}
	if r2, ok := ch16.Layout(&o); !ok || !reflect.DeepEqual(r2, want) {
		t.Errorf("Layout(&OrderInfo) doit donner le même rapport, got %+v %v", r2, ok)
	}
	for name, v := range map[string]any{"nil": nil, "int": 1, "*int": new(int)} {
		if _, ok := ch16.Layout(v); ok {
			t.Errorf("Layout(%s) : ok = true, want false", name)
		}
	}
}

func TestSmallOrderInfo(t *testing.T) {
	fields := func(t reflect.Type) map[string]reflect.Type {
		m := map[string]reflect.Type{}
		for i := range t.NumField() {
			m[t.Field(i).Name] = t.Field(i).Type
		}
		return m
	}
	if a, b := fields(reflect.TypeFor[ch16.OrderInfo]()), fields(reflect.TypeFor[ch16.SmallOrderInfo]()); !reflect.DeepEqual(a, b) {
		t.Fatalf("SmallOrderInfo doit avoir les mêmes champs qu'OrderInfo :\n%v\n%v", a, b)
	}
	if got := unsafe.Sizeof(ch16.SmallOrderInfo{}); got != 40 {
		t.Errorf("unsafe.Sizeof(SmallOrderInfo{}) = %d, want 40, le minimum pour ces champs", got)
	}
	if r, _ := ch16.Layout(ch16.SmallOrderInfo{}); r.Padding != 1 {
		t.Errorf("SmallOrderInfo : Padding = %d, want 1", r.Padding)
	}
}

// ---------- Exercice 3 ----------

func TestApply(t *testing.T) {
	cases := []struct {
		op   byte
		a, b float64
		want float64
		err  error
	}{
		{'+', 2, 3, 5, nil}, {'-', 2, 3, -1, nil}, {'*', 2.5, 4, 10, nil}, {'/', 7, 2, 3.5, nil},
		{'/', 1, 0, 0, ch16.ErrDivByZero}, {'%', 1, 2, 0, ch16.ErrUnknownOp}, {0, 1, 2, 0, ch16.ErrUnknownOp},
	}
	for _, c := range cases {
		got, err := ch16.Apply(c.op, c.a, c.b)
		if !errors.Is(err, c.err) || got != c.want {
			t.Errorf("Apply(%q, %v, %v) = %v, %v ; want %v, %v", c.op, c.a, c.b, got, err, c.want, c.err)
		}
	}
}

func TestSum(t *testing.T) {
	if got := ch16.Sum(nil); got != 0 {
		t.Errorf("Sum(nil) = %v, want 0", got)
	}
	xs := make([]float64, 10000)
	want := 0.0
	for i := range xs {
		xs[i] = float64(i) / 4
		want += xs[i]
	}
	if got := ch16.Sum(xs); math.Abs(got-want) > 1e-9 {
		t.Errorf("Sum = %v, want %v", got, want)
	}
	if got := ch16.Sum(xs[100:104]); got != 25+25.25+25.5+25.75 {
		t.Errorf("Sum(sous-slice) = %v, want 101.5", got)
	}
	if n := testing.AllocsPerRun(50, func() { _ = ch16.Sum(xs) }); n != 0 {
		t.Errorf("Sum alloue %.0f fois par appel : passe la slice sans la copier", n)
	}
}
