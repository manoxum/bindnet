package vpngate

import (
	"bindnet/vpn-egress/internal/vpngate/relaytest"
	"encoding/base64"
	"net/netip"
	"testing"
)

func TestParseSurvivesStrayQuotesAndTerminatorLine(t *testing.T) {
	profile := base64.StdEncoding.EncodeToString([]byte(relaytest.ValidProfile(t)))
	header := "*vpn_servers\r\n#HostName,IP,Score,Ping,Speed,CountryLong,CountryShort,NumVpnSessions,Uptime,TotalUsers,TotalTraffic,LogType,Operator,Message,OpenVPN_ConfigData_Base64\r\n"
	good := "host1,8.8.8.8,900,10,5000,Japan,JP,1,1,1,1,none,op,hi," + profile + "\r\n"
	// aspas soltas num campo livre: antes rebentava a lista inteira ("invalid VPN Gate CSV")
	bad := "host2,1.1.1.1,800,10,5000,Japan,JP,1,1,1,1,none,Mr \"X\" ops,say \"hi,," + "\r\n"
	servers, err := Parse(header + bad + good + "*\r\n")
	if err != nil || len(servers) != 1 || servers[0].IP != "8.8.8.8" {
		t.Fatalf("%+v %v", servers, err)
	}
}

func TestOfficialFeedOnlyMakesCandidatesAndDeduplicates(t *testing.T) {
	raw := relaytest.ValidProfile(t)
	row := "fixture,8.8.8.8,100,20,10000000,Country,CC,0,0,0,0,0,operator,message," + base64.StdEncoding.EncodeToString([]byte(raw)) + "\n"
	feed := "*vpn_servers\n#HostName,IP,Score,Ping,Speed,CountryLong,CountryShort,NumVpnSessions,Uptime,TotalUsers,TotalTraffic,LogType,Operator,Message,OpenVPN_ConfigData_Base64\n" + row + row + "*\n"
	servers, err := Parse(feed)
	if err != nil || len(servers) != 1 || servers[0].IP != "8.8.8.8" {
		t.Fatal(servers, err)
	}
	if _, err := Parse("<html>challenge</html>"); err == nil {
		t.Fatal("HTML accepted as official list")
	}
	for _, address := range []string{"127.0.0.1", "10.0.0.1", "169.254.169.254", "100.64.0.1", "::1", "fc00::1", "198.18.0.1"} {
		if Public(netip.MustParseAddr(address)) {
			t.Fatal("unsafe address", address)
		}
	}
}
