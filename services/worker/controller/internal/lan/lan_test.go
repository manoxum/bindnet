package lan

import (
	"bytes"
	"net"
	"strings"
	"testing"
)

func TestParseARPTableKeepsCompleteEntries(t *testing.T) {
	table := `IP address       HW type     Flags       HW address            Mask     Device
192.168.1.10     0x1         0x2         AA:BB:CC:DD:EE:FF     *        wlan0
192.168.1.11     0x1         0x0         00:00:00:00:00:00     *        wlan0
172.17.0.2       0x1         0x2         02:42:ac:11:00:02     *        docker0
10.0.0.5         0x1         0x2         11:22:33:44:55:66     *        ap0
`
	neighbors, err := parseARPTable(strings.NewReader(table))
	if err != nil {
		t.Fatal(err)
	}
	if len(neighbors) != 2 {
		t.Fatalf("esperava 2 vizinhos, veio %d: %+v", len(neighbors), neighbors)
	}
	if neighbors[0].MAC != "aa:bb:cc:dd:ee:ff" || neighbors[1].Interface != "ap0" {
		t.Fatalf("vizinhos inesperados: %+v", neighbors)
	}
}

func TestMagicPacketLayout(t *testing.T) {
	mac, _ := net.ParseMAC("01:02:03:04:05:06")
	packet := magicPacket(mac)
	if len(packet) != 102 || !bytes.Equal(packet[:6], bytes.Repeat([]byte{0xff}, 6)) {
		t.Fatalf("pacote invalido: %d bytes", len(packet))
	}
	if !bytes.Equal(packet[96:], mac) {
		t.Fatal("ultima repeticao do MAC ausente")
	}
}

func TestDirectedBroadcast(t *testing.T) {
	_, ipNet, _ := net.ParseCIDR("192.168.15.7/24")
	ipNet.IP = net.ParseIP("192.168.15.7")
	if got := directedBroadcast(ipNet).String(); got != "192.168.15.255" {
		t.Fatalf("broadcast = %s", got)
	}
}

func TestWakeRejectsInvalidMAC(t *testing.T) {
	if _, err := Wake("nao-e-mac"); err == nil {
		t.Fatal("esperava erro")
	}
}
