package mobile

import (
	"encoding/binary"
	"net/netip"
)

const (
	protoTCP = 6
	protoUDP = 17
)

// validIPv4 confere que o pacote e IPv4 e tem o tamanho que anuncia.
func validIPv4(p []byte) bool {
	if len(p) < 20 || p[0]>>4 != 4 {
		return false
	}
	header := int(p[0]&0x0f) * 4
	return header >= 20 && header <= len(p) && int(binary.BigEndian.Uint16(p[2:])) == len(p)
}

func sourceOf(p []byte) netip.Addr      { return netip.AddrFrom4([4]byte(p[12:16])) }
func destinationOf(p []byte) netip.Addr { return netip.AddrFrom4([4]byte(p[16:20])) }

func setSource(p []byte, to netip.Addr)      { replaceAddress(p, 12, to) }
func setDestination(p []byte, to netip.Addr) { replaceAddress(p, 16, to) }

// replaceAddress troca um endereco e ajusta as somas do IP e do TCP/UDP pela
// diferenca (RFC 1624). Um fragmento que nao e o primeiro nao tem cabecalho de
// transporte; o primeiro leva a soma do datagrama inteiro, que a diferenca
// tambem corrige.
func replaceAddress(p []byte, at int, to netip.Addr) {
	var before [4]byte
	copy(before[:], p[at:at+4])
	after := to.As4()
	copy(p[at:], after[:])
	adjust(p[10:12], before, after)
	header := int(p[0]&0x0f) * 4
	if binary.BigEndian.Uint16(p[6:])&0x1fff != 0 {
		return
	}
	switch p[9] {
	case protoTCP:
		if len(p) >= header+18 {
			adjust(p[header+16:header+18], before, after)
		}
	case protoUDP:
		// Zero em UDP quer dizer «sem soma»: fica assim.
		if len(p) >= header+8 && binary.BigEndian.Uint16(p[header+6:]) != 0 {
			adjust(p[header+6:header+8], before, after)
			if binary.BigEndian.Uint16(p[header+6:]) == 0 {
				binary.BigEndian.PutUint16(p[header+6:], 0xffff)
			}
		}
	}
}

func adjust(field []byte, before, after [4]byte) {
	sum := uint32(^binary.BigEndian.Uint16(field))
	for i := 0; i < 4; i += 2 {
		sum += uint32(^binary.BigEndian.Uint16(before[i:])) + uint32(binary.BigEndian.Uint16(after[i:]))
	}
	for sum>>16 != 0 {
		sum = sum&0xffff + sum>>16
	}
	binary.BigEndian.PutUint16(field, ^uint16(sum))
}
