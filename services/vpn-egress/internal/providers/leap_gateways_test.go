package providers

import (
	"encoding/json"
	"testing"
)

func TestLEAPGatewaySelectionRejectsPrivateAndUnsupportedTransports(t *testing.T) {
	var service leapService
	raw := `{"locations":{"paris":{"country_code":"FR"}},"gateways":[{"ip_address":"8.8.8.8","location":"paris","capabilities":{"transport":[{"type":"openvpn","ports":["53","1194"],"protocols":["tcp","udp"]},{"type":"obfs4","ports":["443"],"protocols":["tcp"]}]}},{"ip_address":"10.0.0.1","location":"paris","capabilities":{"transport":[{"type":"openvpn","ports":["1194"],"protocols":["udp"]}]}}]}`
	if err := json.Unmarshal([]byte(raw), &service); err != nil {
		t.Fatal(err)
	}
	rows, err := parseLEAPv3(service)
	if err != nil || len(rows) != 2 || rows[0].country != "FR" || rows[0].port != "1194" {
		t.Fatalf("rows=%+v error=%v", rows, err)
	}
	for _, ip := range []string{"127.0.0.1", "10.0.0.1", "169.254.169.254", "100.64.0.1", "::1"} {
		if publicEndpoint(ip, "udp", "1194") {
			t.Fatalf("private address accepted: %s", ip)
		}
	}
}
func TestLEAPv5SkipsUnhealthyOverloadedAndUnknownTransports(t *testing.T) {
	raw := `[{"ip_addr":"8.8.8.8","location":"Paris","healthy":true,"type":"openvpn","transport":"udp","port":1194},{"ip_addr":"8.8.4.4","healthy":false,"type":"openvpn","transport":"udp","port":1194},{"ip_addr":"8.8.4.4","healthy":true,"overloaded":true,"type":"openvpn","transport":"udp","port":1194},{"ip_addr":"8.8.4.4","healthy":true,"type":"obfs4","transport":"tcp","port":443}]`
	rows, err := parseLEAPv5([]byte(raw), map[string]leapLocation{"paris": {Country: "FR"}})
	if err != nil || len(rows) != 1 || rows[0].country != "FR" {
		t.Fatalf("rows=%+v error=%v", rows, err)
	}
	if leapCountry("Unknown", nil) != "" {
		t.Fatal("country guessed without metadata")
	}
}
