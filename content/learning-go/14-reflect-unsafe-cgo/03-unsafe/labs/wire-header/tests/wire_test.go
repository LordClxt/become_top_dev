package wire

import (
	"bytes"
	"errors"
	"math/rand/v2"
	"os"
	"reflect"
	"strconv"
	"strings"
	"testing"
	"unsafe"
)

func fieldSet(t reflect.Type) map[string]reflect.Type {
	m := map[string]reflect.Type{}
	for i := range t.NumField() {
		m[t.Field(i).Name] = t.Field(i).Type
	}
	return m
}

func TestPackedFrameSameFields(t *testing.T) {
	a, b := fieldSet(reflect.TypeFor[Frame]()), fieldSet(reflect.TypeFor[PackedFrame]())
	if !reflect.DeepEqual(a, b) {
		t.Fatalf("PackedFrame doit avoir exactement les champs de Frame :\n Frame       %v\n PackedFrame %v", a, b)
	}
}

func TestPackedFrameSize(t *testing.T) {
	if got := unsafe.Sizeof(Frame{}); got != 48 {
		t.Fatalf("Frame a été modifiée : Sizeof = %d, want 48", got)
	}
	got := unsafe.Sizeof(PackedFrame{})
	if got != 32 {
		pt := reflect.TypeFor[PackedFrame]()
		var b strings.Builder
		for i := range pt.NumField() {
			f := pt.Field(i)
			b.WriteString(f.Name + "@" + strconv.Itoa(int(f.Offset)) + " ")
		}
		t.Errorf("unsafe.Sizeof(PackedFrame{}) = %d, want 32 (le minimum pour ces champs). Positions : %s", got, b.String())
	}
}

var sample = []byte{0xCA, 0xFE, 2, 0x81, 0, 0, 0x01, 0x00, 0, 0, 0, 0, 0, 0x01, 0xE2, 0x40}
var sampleHeader = Header{Magic: 0xCAFE, Version: 2, Flags: 0x81, Length: 256, ID: 123456}

func TestSample(t *testing.T) {
	for name, parse := range map[string]func([]byte) (Header, error){"ParseHeader": ParseHeader, "ParseHeaderUnsafe": ParseHeaderUnsafe} {
		h, err := parse(sample)
		if err != nil || h != sampleHeader {
			t.Errorf("%s(sample) = %+v, %v ; want %+v (entiers en big-endian)", name, h, err, sampleHeader)
		}
	}
	if got := AppendHeader(nil, sampleHeader); !bytes.Equal(got, sample) {
		t.Errorf("AppendHeader = % x\nwant           % x", got, sample)
	}
	prefix := []byte("ab")
	if got := AppendHeader(prefix, sampleHeader); !bytes.Equal(got, append([]byte("ab"), sample...)) {
		t.Errorf("AppendHeader doit ajouter après le contenu de dst : % x", got)
	}
}

func TestShort(t *testing.T) {
	for _, n := range []int{0, 1, 15} {
		b := sample[:n]
		if _, err := ParseHeader(b); !errors.Is(err, ErrShort) {
			t.Errorf("ParseHeader(%d octets) err = %v, want ErrShort", n, err)
		}
		if _, err := ParseHeaderUnsafe(b); !errors.Is(err, ErrShort) {
			t.Errorf("ParseHeaderUnsafe(%d octets) err = %v, want ErrShort : sans ce test, unsafe lit au-delà de la slice", n, err)
		}
	}
	if _, err := ParseHeaderUnsafe(nil); !errors.Is(err, ErrShort) {
		t.Errorf("ParseHeaderUnsafe(nil) err = %v, want ErrShort", err)
	}
}

func TestRandomAgree(t *testing.T) {
	r := rand.New(rand.NewPCG(1, 2))
	buf := make([]byte, 64)
	for i := range 20000 {
		for j := range buf {
			buf[j] = byte(r.Uint32())
		}
		off := r.IntN(8) // aussi des adresses non alignées
		n := 16 + r.IntN(16)
		b := buf[off : off+n]
		h1, err1 := ParseHeader(b)
		h2, err2 := ParseHeaderUnsafe(b)
		if err1 != nil || err2 != nil || h1 != h2 {
			t.Fatalf("essai %d : ParseHeader = %+v, %v ; ParseHeaderUnsafe = %+v, %v", i, h1, err1, h2, err2)
		}
		if out := AppendHeader(nil, h1); !bytes.Equal(out, b[:16]) {
			t.Fatalf("essai %d : aller-retour AppendHeader(ParseHeader(b)) = % x, want % x", i, out, b[:16])
		}
	}
}

func TestNoAllocs(t *testing.T) {
	dst := make([]byte, 0, 16)
	for name, f := range map[string]func(){
		"ParseHeader":       func() { _, _ = ParseHeader(sample) },
		"ParseHeaderUnsafe": func() { _, _ = ParseHeaderUnsafe(sample) },
		"AppendHeader":      func() { _ = AppendHeader(dst[:0], sampleHeader) },
	} {
		if n := testing.AllocsPerRun(100, f); n != 0 {
			t.Errorf("%s : %.0f allocation(s) par appel, want 0", name, n)
		}
	}
}

func TestUnsafeReallyUsesUnsafe(t *testing.T) {
	src, err := os.ReadFile("header.go")
	if err != nil {
		t.Fatal(err)
	}
	s := string(src)
	i := strings.Index(s, "func ParseHeaderUnsafe")
	if i < 0 {
		t.Fatal("ParseHeaderUnsafe introuvable dans header.go")
	}
	body := s[i:]
	if j := strings.Index(body[1:], "\nfunc "); j >= 0 {
		body = body[:j+1]
	}
	if !strings.Contains(body, "unsafe.Pointer") || strings.Contains(body, "binary.BigEndian") || strings.Contains(body, "ParseHeader(") {
		t.Error("ParseHeaderUnsafe doit convertir les octets avec unsafe.Pointer, sans encoding/binary ni appel à ParseHeader")
	}
}
