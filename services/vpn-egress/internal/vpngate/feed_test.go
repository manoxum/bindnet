package vpngate

import (
	"encoding/base64"
	"testing"
)

func TestParseSurvivesStrayQuotesAndTerminatorLine(t *testing.T) {
	profile := base64.StdEncoding.EncodeToString([]byte(validProfile(t)))
	header := "*vpn_servers\r\n#HostName,IP,Score,Ping,Speed,CountryLong,CountryShort,NumVpnSessions,Uptime,TotalUsers,TotalTraffic,LogType,Operator,Message,OpenVPN_ConfigData_Base64\r\n"
	good := "host1,8.8.8.8,900,10,5000,Japan,JP,1,1,1,1,none,op,hi," + profile + "\r\n"
	// aspas soltas num campo livre: antes rebentava a lista inteira ("invalid VPN Gate CSV")
	bad := "host2,1.1.1.1,800,10,5000,Japan,JP,1,1,1,1,none,Mr \"X\" ops,say \"hi,," + "\r\n"
	servers, err := Parse(header + bad + good + "*\r\n")
	if err != nil || len(servers) != 1 || servers[0].IP != "8.8.8.8" {
		t.Fatalf("%+v %v", servers, err)
	}
}
