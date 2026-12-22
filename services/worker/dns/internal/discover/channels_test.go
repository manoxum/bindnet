package discover

import (
	"errors"
	"testing"
	"time"
)

func TestChooseChannelsOnePerServerFastestFirst(t *testing.T) {
	previous := map[string]string{}
	probes := []channelProbe{
		{Address: "10.234.2.140:8531", Fingerprint: "33d9", Latency: 30 * time.Millisecond},
		{Address: "192.168.15.1:8531", Fingerprint: "33d9", Latency: 5 * time.Millisecond},
		{Address: "10.234.2.115:8531", Fingerprint: "e656", Latency: 10 * time.Millisecond},
		{Address: "10.0.0.9:8531", Err: errors.New("timeout")},
	}
	chosen := chooseChannels(probes, previous)
	if len(chosen) != 2 {
		t.Fatalf("esperava 1 canal por servidor (2), veio %d", len(chosen))
	}
	if previous["fingerprint:33d9"] != "192.168.15.1:8531" {
		t.Fatalf("esperava o canal mais rapido, veio %q", previous["fingerprint:33d9"])
	}
}

func TestChooseChannelsIsStickyAndFailsOver(t *testing.T) {
	previous := map[string]string{"fingerprint:33d9": "10.234.2.140:8531"}
	probes := []channelProbe{
		{Address: "10.234.2.140:8531", Fingerprint: "33d9", Latency: 30 * time.Millisecond},
		{Address: "192.168.15.1:8531", Fingerprint: "33d9", Latency: 5 * time.Millisecond},
	}
	chooseChannels(probes, previous)
	if previous["fingerprint:33d9"] != "10.234.2.140:8531" {
		t.Fatalf("canal atual que responde deve ser mantido, veio %q", previous["fingerprint:33d9"])
	}

	probes[0].Err = errors.New("sem rota")
	chosen := chooseChannels(probes, previous)
	if len(chosen) != 1 || chosen[0].Address != "192.168.15.1:8531" {
		t.Fatalf("esperava failover para 192.168.15.1, veio %+v", chosen)
	}
}
