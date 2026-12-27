package policy

import (
	"testing"

	"bindnet/backend/internal/hotspot/store/commstore"
)

func TestIsolationDefaultDenyEverything(t *testing.T) {
	got := CompilePairs(isolationTestClients, isolationTestProfiles, map[string]bool{}, nil)
	assertAllowed(t, got)
}

func TestIsolationInternalProfileOnly(t *testing.T) {
	got := CompilePairs(isolationTestClients, isolationTestProfiles,
		map[string]bool{"profile-a": true}, nil)
	assertAllowed(t, got,
		"aa:aa:aa:aa:aa:01>192.168.12.12",
		"aa:aa:aa:aa:aa:02>192.168.12.11")
}

func TestIsolationSameProfileRuleActsAsInternal(t *testing.T) {
	rules := []commstore.CommRule{
		commRule(commstore.CommEndpointProfile, "profile-a", commstore.CommEndpointProfile, ref("profile-a"), commstore.CommDirectionBoth, commstore.CommActionAllow),
	}
	got := CompilePairs(isolationTestClients, isolationTestProfiles, map[string]bool{}, rules)
	assertAllowed(t, got,
		"aa:aa:aa:aa:aa:01>192.168.12.12",
		"aa:aa:aa:aa:aa:02>192.168.12.11")
}

func TestIsolationFullyIsolatedDeviceBeatsInternalAllow(t *testing.T) {
	rules := []commstore.CommRule{
		commRule(commstore.CommEndpointDevice, "aa:aa:aa:aa:aa:01", commstore.CommEndpointAny, nil, commstore.CommDirectionBoth, commstore.CommActionDeny),
	}
	got := CompilePairs(isolationTestClients, isolationTestProfiles,
		map[string]bool{"profile-a": true}, rules)
	// A1 nunca aparece como origem permitida; os demais pares de A ficam
	// so entre A2 e ninguem (A2<->A1 bloqueado pela regra de A1).
	assertAllowed(t, got)
}

func TestIsolationDeviceToDeviceAllowBeatsAnyDeny(t *testing.T) {
	rules := []commstore.CommRule{
		commRule(commstore.CommEndpointDevice, "aa:aa:aa:aa:aa:01", commstore.CommEndpointAny, nil, commstore.CommDirectionBoth, commstore.CommActionDeny),
		commRule(commstore.CommEndpointDevice, "aa:aa:aa:aa:aa:01", commstore.CommEndpointDevice, ref("bb:bb:bb:bb:bb:01"), commstore.CommDirectionBoth, commstore.CommActionAllow),
	}
	got := CompilePairs(isolationTestClients, isolationTestProfiles, map[string]bool{}, rules)
	assertAllowed(t, got,
		"aa:aa:aa:aa:aa:01>192.168.12.21",
		"bb:bb:bb:bb:bb:01>192.168.12.11")
}

func TestIsolationProfileToProfileOneWay(t *testing.T) {
	rules := []commstore.CommRule{
		commRule(commstore.CommEndpointProfile, "profile-a", commstore.CommEndpointProfile, ref("profile-b"), commstore.CommDirectionTo, commstore.CommActionAllow),
	}
	got := CompilePairs(isolationTestClients, isolationTestProfiles, map[string]bool{}, rules)
	assertAllowed(t, got,
		"aa:aa:aa:aa:aa:01>192.168.12.21",
		"aa:aa:aa:aa:aa:02>192.168.12.21")
}

func TestIsolationCombinedModalities(t *testing.T) {
	rules := []commstore.CommRule{
		commRule(commstore.CommEndpointProfile, "profile-a", commstore.CommEndpointProfile, ref("profile-b"), commstore.CommDirectionBoth, commstore.CommActionAllow),
		commRule(commstore.CommEndpointDevice, "aa:aa:aa:aa:aa:02", commstore.CommEndpointProfile, ref("profile-b"), commstore.CommDirectionBoth, commstore.CommActionDeny),
	}
	got := CompilePairs(isolationTestClients, isolationTestProfiles,
		map[string]bool{"profile-a": true}, rules)
	assertAllowed(t, got,
		"aa:aa:aa:aa:aa:01>192.168.12.12",
		"aa:aa:aa:aa:aa:02>192.168.12.11",
		"aa:aa:aa:aa:aa:01>192.168.12.21",
		"bb:bb:bb:bb:bb:01>192.168.12.11")
}

func TestIsolationTieSameSpecificityDenyWins(t *testing.T) {
	rules := []commstore.CommRule{
		commRule(commstore.CommEndpointProfile, "profile-a", commstore.CommEndpointProfile, ref("profile-b"), commstore.CommDirectionBoth, commstore.CommActionAllow),
		commRule(commstore.CommEndpointProfile, "profile-a", commstore.CommEndpointProfile, ref("profile-b"), commstore.CommDirectionBoth, commstore.CommActionDeny),
	}
	got := CompilePairs(isolationTestClients, isolationTestProfiles, map[string]bool{}, rules)
	assertAllowed(t, got)
}

func TestIsolationDisabledRuleIgnored(t *testing.T) {
	rule := commRule(commstore.CommEndpointProfile, "profile-a", commstore.CommEndpointProfile, ref("profile-b"), commstore.CommDirectionBoth, commstore.CommActionAllow)
	rule.Enabled = false
	got := CompilePairs(isolationTestClients, isolationTestProfiles, map[string]bool{}, []commstore.CommRule{rule})
	assertAllowed(t, got)
}
