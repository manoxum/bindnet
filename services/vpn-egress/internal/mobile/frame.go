// Package mobile liga celulares (app Android) ao pool de tuneis: cada um chega
// por um canal com pacotes IP, recebe um endereco proprio deste contentor e sai
// pelo encaminhamento por origem do pacote forward, como um cliente do hotspot.
package mobile

import (
	"encoding/binary"
	"fmt"
	"io"
)

// Moldura do canal: tamanho (2 bytes, so do conteudo), tipo (1 byte), conteudo.
const (
	framePacket = 0 // um pacote IPv4
	frameStatus = 1 // JSON com o estado do tunel (servidor -> celular)
	framePing   = 2 // o outro lado devolve-a; mantem o canal vivo

	headerSize = 3
	maxPayload = 2048
)

func encodeFrame(kind byte, payload []byte) []byte {
	frame := make([]byte, headerSize+len(payload))
	binary.BigEndian.PutUint16(frame, uint16(len(payload)))
	frame[2] = kind
	copy(frame[headerSize:], payload)
	return frame
}

// readFrame le para buffer (>= maxPayload) e devolve o tipo e o conteudo.
func readFrame(r io.Reader, buffer []byte) (byte, []byte, error) {
	var header [headerSize]byte
	if _, err := io.ReadFull(r, header[:]); err != nil {
		return 0, nil, err
	}
	size := int(binary.BigEndian.Uint16(header[:]))
	if size > maxPayload || size > len(buffer) {
		return 0, nil, fmt.Errorf("moldura demasiado grande: %d", size)
	}
	_, err := io.ReadFull(r, buffer[:size])
	return header[2], buffer[:size], err
}
