package vpn

import (
	"bindnet/vpn-egress/internal/selection"
	"bufio"
	"context"
	"fmt"
	"io"
	"net"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestConnectPreservesNativeTLSBytesAndChosenPolicyUntilClose(t *testing.T) {
	closed := make(chan struct{})
	g := &gate{dial: func(_ context.Context, p selection.Policy, target string) (net.Conn, error) {
		if target != "cdn.example:443" || p.Mode != "countries" || p.Countries[0] != "JP" {
			t.Fatal("wrong socket target/policy", target, p)
		}
		broker, origin := net.Pipe()
		go func() { defer close(closed); defer origin.Close(); _, _ = io.Copy(origin, origin) }()
		return broker, nil
	}}
	server := httptest.NewServer(New(g, nil))
	defer server.Close()
	client, err := net.Dial("tcp", strings.TrimPrefix(server.URL, "http://"))
	if err != nil {
		t.Fatal(err)
	}
	_, err = fmt.Fprintf(client, "CONNECT /vpn/connect HTTP/1.1\r\nHost: broker\r\nX-Bindnet-Client-Key: fixture\r\nX-Bindnet-Vpn-Target: cdn.example:443\r\nX-Bindnet-Vpn-Policy: {\"mode\":\"countries\",\"countries\":[\"jp\"]}\r\n\r\n")
	if err != nil {
		t.Fatal(err)
	}
	reader := bufio.NewReader(client)
	status, err := reader.ReadString('\n')
	if err != nil || !strings.Contains(status, "200") {
		t.Fatal("CONNECT failed", status, err)
	}
	for {
		line, err := reader.ReadString('\n')
		if err != nil {
			t.Fatal(err)
		}
		if line == "\r\n" {
			break
		}
	}
	payload := []byte{0x16, 0x03, 0x01, 0x00, 0x01, 0xff}
	if _, err = client.Write(payload); err != nil {
		t.Fatal(err)
	}
	got := make([]byte, len(payload))
	if _, err = io.ReadFull(reader, got); err != nil || string(got) != string(payload) {
		t.Fatal("native bytes corrupted", got, err)
	}
	client.Close()
	<-closed
}
