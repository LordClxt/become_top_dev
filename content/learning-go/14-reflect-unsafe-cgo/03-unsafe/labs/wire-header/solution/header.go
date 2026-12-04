package wire

import (
	"encoding/binary"
	"errors"
	"math/bits"
	"unsafe"
)

// Header est l'en-tête de 16 octets qui précède chaque trame sur le réseau.
// Tous les entiers sont en big-endian (ordre réseau) :
//
//	octets 0-1   Magic   uint16
//	octet  2     Version uint8
//	octet  3     Flags   uint8
//	octets 4-7   Length  uint32
//	octets 8-15  ID      uint64
type Header struct {
	Magic   uint16
	Version uint8
	Flags   uint8
	Length  uint32
	ID      uint64
}

// HeaderSize est la taille de l'en-tête, en mémoire comme sur le réseau.
const HeaderSize = unsafe.Sizeof(Header{})

// ErrShort : moins de HeaderSize octets.
var ErrShort = errors.New("wire: short header")

// isLE vaut true si la machine range les entiers octet de poids faible en premier.
var isLE = binary.NativeEndian.Uint16([]byte{0x00, 0xFF}) == 0xFF00

// ParseHeader lit un en-tête avec encoding/binary, sans unsafe.
func ParseHeader(b []byte) (Header, error) {
	if len(b) < int(HeaderSize) {
		return Header{}, ErrShort
	}
	return Header{
		Magic:   binary.BigEndian.Uint16(b[0:2]),
		Version: b[2],
		Flags:   b[3],
		Length:  binary.BigEndian.Uint32(b[4:8]),
		ID:      binary.BigEndian.Uint64(b[8:16]),
	}, nil
}

// ParseHeaderUnsafe lit le même en-tête en copiant les 16 octets d'un coup
// dans une Header, puis en remettant les entiers dans l'ordre de la machine.
func ParseHeaderUnsafe(b []byte) (Header, error) {
	if len(b) < int(HeaderSize) {
		return Header{}, ErrShort
	}
	h := *(*Header)(unsafe.Pointer(unsafe.SliceData(b)))
	if isLE {
		h.Magic = bits.ReverseBytes16(h.Magic)
		h.Length = bits.ReverseBytes32(h.Length)
		h.ID = bits.ReverseBytes64(h.ID)
	}
	return h, nil
}

// AppendHeader ajoute à dst les 16 octets de h, au format réseau.
func AppendHeader(dst []byte, h Header) []byte {
	dst = binary.BigEndian.AppendUint16(dst, h.Magic)
	dst = append(dst, h.Version, h.Flags)
	dst = binary.BigEndian.AppendUint32(dst, h.Length)
	return binary.BigEndian.AppendUint64(dst, h.ID)
}
