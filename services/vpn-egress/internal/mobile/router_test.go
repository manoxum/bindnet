package mobile

import (
	"bindnet/vpn-egress/internal/forward"
	"bufio"
	"context"
	"encoding/binary"
	"io"
	"net"
	"net/http/httptest"
	"net/netip"
	"strings"
	"testing"
	"time"
)

type fakeApplier struct{ clients chan []forward.Client }

func (f fakeApplier) Apply(_ context.Context, clients []forward.Client) ([]forward.Result, error) {
	select {
	case f.clients <- clients:
	default:
	}
	results := make([]forward.Result, len(clients))
	for i, c := range clients {
		results[i] = forward.Result{IP: c.IP, Ready: true, Country: "PT", ExitIP: "9.9.9.9"}
	}
	return results, nil
}

func checksum(parts ...[]byte) uint16 {
	var sum uint32
	for _, p := range parts {
		for i := 0; i < len(p); i += 2 {
			if i+1 < len(p) {
				sum += uint32(binary.BigEndian.Uint16(p[i:]))
			} else {
				sum += uint32(p[i]) << 8
			}
		}
	}
	for sum>>16 != 0 {
		sum = sum&0xffff + sum>>16
	}
	return ^uint16(sum)
}

func packet(proto byte, from, to string, body string) []byte {
	offset, header := 16, 20
	if proto == protoUDP {
		offset, header = 6, 8
	}
	p := make([]byte, 20+header+len(body))
	p[0], p[8], p[9] = 0x45, 64, proto
	binary.BigEndian.PutUint16(p[2:], uint16(len(p)))
	a, b := netip.MustParseAddr(from).As4(), netip.MustParseAddr(to).As4()
	copy(p[12:], a[:])
	copy(p[16:], b[:])
	copy(p[20+header:], body)
	binary.BigEndian.PutUint16(p[10:], checksum(p[:20]))
	binary.BigEndian.PutUint16(p[20+offset:], checksum(p[12:20], []byte{0, proto, 0, byte(header + len(body))}, p[20:]))
	return p
}

func valid(p []byte) bool {
	return checksum(p[:20]) == 0 && checksum(p[12:20], []byte{0, p[9], 0, byte(len(p) - 20)}, p[20:]) == 0
}

func TestAddressesChangeWithValidChecksums(t *testing.T) {
	for _, proto := range []byte{protoTCP, protoUDP} {
		p := packet(proto, "198.18.0.1", "1.1.1.1", "ola mundo")
		if !valid(p) {
			t.Fatal("pacote de teste invalido")
		}
		setSource(p, netip.MustParseAddr("10.98.0.7"))
		setDestination(p, netip.MustParseAddr("8.8.4.4"))
		if !valid(p) || sourceOf(p).String() != "10.98.0.7" || destinationOf(p).String() != "8.8.4.4" {
			t.Fatalf("protocolo %d: soma ou endereco errado", proto)
		}
	}
}

func TestPhoneChannel(t *testing.T) {
	near, far := net.Pipe() // far faz de interface do contentor
	applier := fakeApplier{clients: make(chan []forward.Client, 8)}
	router := newRouter(applier, func(context.Context) (io.ReadWriteCloser, error) { return near, nil })
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go router.Run(ctx)
	server := httptest.NewServer(router.Handler())
	defer server.Close()

	conn, err := net.Dial("tcp", strings.TrimPrefix(server.URL, "http://"))
	if err != nil {
		t.Fatal(err)
	}
	_ = conn.SetDeadline(time.Now().Add(5 * time.Second))
	_, _ = conn.Write([]byte("GET /vpn/mobile HTTP/1.1\r\nHost: x\r\nConnection: Upgrade\r\nUpgrade: bindnet-vpn\r\nX-Vpn-Policy: {\"mode\":\"countries\",\"countries\":[\"PT\"]}\r\n\r\n"))
	reader := bufio.NewReader(conn)
	for {
		line, err := reader.ReadString('\n')
		if err != nil {
			t.Fatal(err)
		}
		if line == "\r\n" {
			break
		}
	}
	buffer := make([]byte, maxPayload)
	kind, status, err := readFrame(reader, buffer)
	if err != nil || kind != frameStatus || !strings.Contains(string(status), `"country":"PT"`) {
		t.Fatalf("estado = %d %s %v", kind, status, err)
	}

	// Privado e com origem falsa ficam pelo caminho; so o publico passa.
	for _, p := range [][]byte{packet(protoTCP, "198.18.0.1", "10.91.0.30", "x"), packet(protoTCP, "5.5.5.5", "1.1.1.1", "x"), packet(protoUDP, "198.18.0.1", "1.1.1.1", "dns")} {
		_, _ = conn.Write(encodeFrame(framePacket, p))
	}
	_ = far.SetDeadline(time.Now().Add(5 * time.Second))
	n, err := far.Read(buffer)
	if err != nil || !valid(buffer[:n]) || sourceOf(buffer[:n]).String() != "10.98.0.2" || buffer[9] != protoUDP {
		t.Fatalf("saida: %v % x", err, buffer[:n])
	}
	_, _ = far.Write(packet(protoUDP, "1.1.1.1", "10.98.0.2", "resposta"))
	kind, back, err := readFrame(reader, buffer)
	if err != nil || kind != framePacket || !valid(back) || destinationOf(back) != phoneAddress {
		t.Fatalf("resposta: %d %v", kind, err)
	}
	_, _ = conn.Write(encodeFrame(framePing, []byte("ab")))
	if kind, payload, err := readFrame(reader, buffer); err != nil || kind != framePing || string(payload) != "ab" {
		t.Fatalf("ping: %d %q %v", kind, payload, err)
	}

	conn.Close()
	for deadline := time.After(5 * time.Second); ; {
		select {
		case clients := <-applier.clients:
			if len(clients) == 0 {
				return // o tunel e libertado quando o celular sai
			}
		case <-deadline:
			t.Fatal("a reserva nao foi libertada")
		}
	}
}
