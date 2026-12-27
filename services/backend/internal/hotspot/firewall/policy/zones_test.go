package policy

import (
	"testing"

	"bindnet/backend/internal/hotspot/store/commstore"
)

func wanRule(sourceKind, sourceRef, protocol string, dstPorts, dstHost *string, action string) commstore.CommRule {
	return commstore.CommRule{
		Zone:       commstore.CommZoneWAN,
		SourceKind: sourceKind, SourceRef: sourceRef,
		TargetKind: commstore.CommEndpointAny, Direction: commstore.CommDirectionTo,
		Protocol: protocol, DstPorts: dstPorts, DstHost: dstHost, Action: action, Enabled: true,
	}
}

func TestZoneRulesAnySourceNoMACFilter(t *testing.T) {
	rules := []commstore.CommRule{
		wanRule(commstore.CommEndpointAny, "", commstore.CommProtocolTCP, ref("25"), nil, commstore.CommActionDeny),
	}
	got := CompileZones(commstore.CommZoneWAN, isolationTestClients, isolationTestProfiles, rules)
	if len(got) != 1 || got[0].MAC != "" || got[0].Protocol != "tcp" || got[0].DstPorts != "25" || got[0].Action != "deny" {
		t.Fatalf("entrada wan any = %+v, esperado 1 entrada sem MAC, tcp/25 deny", got)
	}
}

func TestZoneRulesProfileExpandsToConnectedMACs(t *testing.T) {
	rules := []commstore.CommRule{
		wanRule(commstore.CommEndpointProfile, "profile-a", commstore.CommProtocolAny, nil, nil, commstore.CommActionDeny),
	}
	got := CompileZones(commstore.CommZoneWAN, isolationTestClients, isolationTestProfiles, rules)
	// profile-a tem dois MACs conectados (A1, A2).
	macs := map[string]bool{}
	for _, entry := range got {
		macs[entry.MAC] = true
	}
	if len(got) != 2 || !macs["aa:aa:aa:aa:aa:01"] || !macs["aa:aa:aa:aa:aa:02"] {
		t.Fatalf("profile-a deveria expandir para A1+A2, veio %+v", got)
	}
}

func TestZoneRulesDeviceEmittedEvenWhenOffline(t *testing.T) {
	rules := []commstore.CommRule{
		wanRule(commstore.CommEndpointDevice, "ff:ff:ff:ff:ff:ff", commstore.CommProtocolAny, nil, nil, commstore.CommActionDeny),
	}
	got := CompileZones(commstore.CommZoneWAN, isolationTestClients, isolationTestProfiles, rules)
	if len(got) != 1 || got[0].MAC != "ff:ff:ff:ff:ff:ff" {
		t.Fatalf("regra de device offline deveria ser emitida, veio %+v", got)
	}
}

func TestZoneRulesOrderedDeviceBeforeAnyAndDenyFirst(t *testing.T) {
	rules := []commstore.CommRule{
		wanRule(commstore.CommEndpointAny, "", commstore.CommProtocolAny, nil, nil, commstore.CommActionDeny),
		wanRule(commstore.CommEndpointDevice, "aa:aa:aa:aa:aa:01", commstore.CommProtocolAny, nil, nil, commstore.CommActionAllow),
	}
	got := CompileZones(commstore.CommZoneWAN, isolationTestClients, isolationTestProfiles, rules)
	// device (spec 2) precede any (spec 0), independentemente da ordem de entrada.
	if got[0].MAC != "aa:aa:aa:aa:aa:01" || got[len(got)-1].MAC != "" {
		t.Fatalf("ordenacao errada: %+v", got)
	}
}

func TestZoneRulesL4SpecificDenyBeforeBroadAllowSameSource(t *testing.T) {
	rules := []commstore.CommRule{
		wanRule(commstore.CommEndpointAny, "", commstore.CommProtocolAny, nil, nil, commstore.CommActionAllow),
		wanRule(commstore.CommEndpointAny, "", commstore.CommProtocolUDP, nil, nil, commstore.CommActionDeny),
	}
	got := CompileZones(commstore.CommZoneWAN, isolationTestClients, isolationTestProfiles, rules)
	if got[0].Protocol != "udp" || got[0].Action != "deny" {
		t.Fatalf("deny udp (L4 especifico) deveria vir primeiro: %+v", got)
	}
}

func TestZoneRulesLocalIgnoresWanRules(t *testing.T) {
	rules := []commstore.CommRule{
		wanRule(commstore.CommEndpointAny, "", commstore.CommProtocolAny, nil, nil, commstore.CommActionDeny),
	}
	got := CompileZones(commstore.CommZoneLocal, isolationTestClients, isolationTestProfiles, rules)
	if len(got) != 0 {
		t.Fatalf("zona local nao deveria ver regras da zona wan: %+v", got)
	}
}

func TestZoneRulesDisabledIgnored(t *testing.T) {
	rule := wanRule(commstore.CommEndpointAny, "", commstore.CommProtocolAny, nil, nil, commstore.CommActionDeny)
	rule.Enabled = false
	got := CompileZones(commstore.CommZoneWAN, isolationTestClients, isolationTestProfiles, []commstore.CommRule{rule})
	if len(got) != 0 {
		t.Fatalf("regra desabilitada nao deveria ser emitida: %+v", got)
	}
}
