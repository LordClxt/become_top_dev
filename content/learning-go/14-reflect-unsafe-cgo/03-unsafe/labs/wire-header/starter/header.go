package wire

import (
	"errors"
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

// ParseHeader lit un en-tête avec encoding/binary, sans unsafe.
func ParseHeader(b []byte) (Header, error) {
	// TODO
	return Header{}, nil
}

// ParseHeaderUnsafe lit le même en-tête en copiant les 16 octets d'un coup
// dans une Header, puis en remettant les entiers dans l'ordre de la machine.
func ParseHeaderUnsafe(b []byte) (Header, error) {
	// TODO
	return Header{}, nil
}

// AppendHeader ajoute à dst les 16 octets de h, au format réseau.
func AppendHeader(dst []byte, h Header) []byte {
	// TODO
	return dst
}
