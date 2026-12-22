package lan

import (
	"bytes"
	"fmt"
	"log"
	"net"
	"strings"
)

// magicPacket monta o pacote Wake-on-LAN: 6 bytes 0xFF seguidos do MAC
// repetido 16 vezes.
func magicPacket(mac net.HardwareAddr) []byte {
	packet := bytes.Repeat([]byte{0xff}, 6)
	for i := 0; i < 16; i++ {
		packet = append(packet, mac...)
	}
	return packet
}

// Wake envia o pacote para o broadcast global e para o broadcast dirigido
// de cada interface IPv4 ativa do host (LAN e hotspot). Basta um destino
// funcionar; erro so quando nenhum envio saiu.
func Wake(rawMAC string) (int, error) {
	mac, err := net.ParseMAC(strings.TrimSpace(rawMAC))
	if err != nil || len(mac) != 6 {
		return 0, fmt.Errorf("MAC invalido")
	}
	packet := magicPacket(mac)
	sent := 0
	for _, target := range broadcastTargets() {
		conn, err := net.Dial("udp4", net.JoinHostPort(target, "9"))
		if err != nil {
			log.Printf("[worker] wake-on-lan: falha ao abrir %s: %v", target, err)
			continue
		}
		if _, err := conn.Write(packet); err == nil {
			sent++
		}
		conn.Close()
	}
	if sent == 0 {
		return 0, fmt.Errorf("nenhum pacote Wake-on-LAN pode ser enviado")
	}
	log.Printf("[worker] wake-on-lan enviado para %s (%d destinos)", mac, sent)
	return sent, nil
}

func broadcastTargets() []string {
	targets := []string{"255.255.255.255"}
	interfaces, err := net.Interfaces()
	if err != nil {
		return targets
	}
	for _, iface := range interfaces {
		if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagBroadcast == 0 || skipInterface(iface.Name) {
			continue
		}
		addrs, _ := iface.Addrs()
		for _, addr := range addrs {
			ipNet, ok := addr.(*net.IPNet)
			if !ok || ipNet.IP.To4() == nil {
				continue
			}
			targets = append(targets, directedBroadcast(ipNet).String())
		}
	}
	return targets
}

func directedBroadcast(ipNet *net.IPNet) net.IP {
	ip := ipNet.IP.To4()
	mask := net.IP(ipNet.Mask).To4()
	if mask == nil {
		mask = net.IP(ipNet.Mask[len(ipNet.Mask)-4:])
	}
	broadcast := make(net.IP, 4)
	for i := range ip {
		broadcast[i] = ip[i] | ^mask[i]
	}
	return broadcast
}
