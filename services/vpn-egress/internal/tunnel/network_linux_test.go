package tunnel

import (
	"context"
	"errors"
	"net"
	"net/netip"
	"testing"
)

func TestDNSPreservesTCPFallbackInsideTunnel(t *testing.T) {
	if dnsNetwork("tcp") != "tcp4" || dnsNetwork("tcp4") != "tcp4" || dnsNetwork("udp") != "udp4" {
		t.Fatal("resolver TCP fallback was forced to UDP")
	}
}

func TestPublicDialTriesAlternateAddressButRejectsMixedPrivateAnswers(t *testing.T) {
	first, second := netip.MustParseAddr("1.1.1.1"), netip.MustParseAddr("1.0.0.1")
	calls := 0
	client, server := net.Pipe()
	defer client.Close()
	defer server.Close()
	dial := func(ctx context.Context, network, address string) (net.Conn, error) {
		calls++
		if network != "tcp4" {
			t.Fatal("unbound alternate transport")
		}
		if address == "1.1.1.1:443" {
			return nil, errors.New("first public address unreachable")
		}
		return client, nil
	}
	conn, err := dialPublic(context.Background(), []netip.Addr{first, second}, "443", dial)
	if err != nil || conn != client || calls != 2 {
		t.Fatal("did not try alternate public address", err, calls)
	}
	_, err = dialPublic(context.Background(), []netip.Addr{first, netip.MustParseAddr("127.0.0.1")}, "443", dial)
	if err == nil || calls != 2 {
		t.Fatal("mixed private DNS answer caused a dial")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err = dialPublic(ctx, []netip.Addr{first}, "443", dial)
	if !errors.Is(err, context.Canceled) || calls != 2 {
		t.Fatal("cancelled dial reached network")
	}
}
