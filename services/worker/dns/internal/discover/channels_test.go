package discover

import (
	"errors"
	"reflect"
	"testing"
	"time"
)

func TestChooseChannelsOnePerServerWithAllChannels(t *testing.T) {
	previous, known := map[string]string{}, map[string]string{}
	probes := []channelProbe{
		{Address: "10.234.2.140:8531", Fingerprint: "33d9", Latency: 30 * time.Millisecond},
		{Address: "192.168.15.1:8531", Fingerprint: "33d9", Latency: 5 * time.Millisecond},
		{Address: "10.234.2.115:8531", Fingerprint: "e656", Latency: 10 * time.Millisecond},
		{Address: "10.0.0.9:8531", Err: errors.New("timeout")},
	}
	choices := chooseChannels(probes, previous, known)
	if len(choices) != 2 {
		t.Fatalf("esperava 1 escolha por servidor (2), veio %d", len(choices))
	}
	for _, choice := range choices {
		if choice.Fingerprint != "33d9" {
			continue
		}
		if choice.Address != "192.168.15.1:8531" {
			t.Fatalf("principal devia ser o mais rapido, veio %s", choice.Address)
		}
		if want := []string{"192.168.15.1", "10.234.2.140"}; !reflect.DeepEqual(choice.Hops, want) {
			t.Fatalf("canais = %v, esperava %v", choice.Hops, want)
		}
	}
}

func TestChooseChannelsKeepsFailedChannelAsLastResort(t *testing.T) {
	previous := map[string]string{"fingerprint:33d9": "10.234.2.140:8531"}
	known := map[string]string{}
	probes := []channelProbe{
		{Address: "10.234.2.140:8531", Fingerprint: "33d9", Latency: 30 * time.Millisecond},
		{Address: "192.168.15.1:8531", Fingerprint: "33d9", Latency: 5 * time.Millisecond},
	}
	choices := chooseChannels(probes, previous, known)
	if choices[0].Address != "10.234.2.140:8531" {
		t.Fatalf("principal que responde deve ser mantido, veio %s", choices[0].Address)
	}

	probes[0] = channelProbe{Address: "10.234.2.140:8531", Err: errors.New("sem rota")}
	choices = chooseChannels(probes, previous, known)
	if len(choices) != 1 || choices[0].Address != "192.168.15.1:8531" {
		t.Fatalf("esperava failover para 192.168.15.1, veio %+v", choices)
	}
	if want := []string{"192.168.15.1", "10.234.2.140"}; !reflect.DeepEqual(choices[0].Hops, want) {
		t.Fatalf("canal em falha devia ficar no fim, veio %v", choices[0].Hops)
	}
}
