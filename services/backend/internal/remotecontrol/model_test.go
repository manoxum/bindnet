package remotecontrol

import (
	"slices"
	"testing"
	"time"

	"bindnet/backend/internal/pairing"
)

func TestTermsOnlyNarrow(t *testing.T) {
	asked := Terms{Mode: ModeBoth, Minutes: 60}
	for name, c := range map[string]struct {
		terms Terms
		ok    bool
	}{
		"igual":           {asked, true},
		"menos tempo":     {Terms{Mode: ModeSend, Minutes: 15}, true},
		"mais tempo":      {Terms{Mode: ModeSend, Minutes: 61}, false},
		"sem prazo":       {Terms{Mode: ModeBoth}, false},
		"ecra não pedido": {Terms{Mode: ModeBoth, Minutes: 60, Screen: true}, false},
	} {
		if c.terms.within(asked) != c.ok {
			t.Errorf("%s: devia ser %v", name, c.ok)
		}
	}
	if (Terms{Mode: ModeReceive}).within(Terms{Mode: ModeSend}) {
		t.Error("o sentido não pode inverter")
	}
}

func TestLayoutValidate(t *testing.T) {
	if err := (Layout{Side: "left", ADBSerial: "192.168.1.5:5555"}).validate(); err != nil {
		t.Fatal(err)
	}
	for _, bad := range []Layout{{Side: "meio"}, {Position: -1}, {ADBSerial: "-H"}, {ADBSerial: "a b"}} {
		if bad.validate() == nil {
			t.Errorf("devia ser recusado: %+v", bad)
		}
	}
}

// Vale a menor das validades: a do controle ou a do emparelhamento.
func TestValidity(t *testing.T) {
	now := time.Now()
	at := func(hours int) *time.Time { v := now.Add(time.Duration(hours) * time.Hour); return &v }
	for name, c := range map[string]struct{ pairing, control, until *time.Time }{
		"sem prazo":            {nil, nil, nil},
		"controle acaba antes": {at(5), at(1), at(1)},
		"emparelhamento antes": {at(1), at(5), at(1)},
		"controle expirado":    {nil, at(-1), at(-1)},
		"ambos expirados":      {at(-1), nil, at(-1)},
	} {
		p := pairing.Pairing{State: pairing.StateActive, ExpiresAt: c.pairing}
		node := newNode(p, Grant{State: StateActive, ExpiresAt: c.control}, now)
		live := c.until == nil || c.until.After(now)
		if (node.State == StateActive) != live || (node.ExpiresAt == nil) != (c.until == nil) || (c.until != nil && !node.ExpiresAt.Equal(*c.until)) {
			t.Errorf("%s: %s até %v", name, node.State, node.ExpiresAt)
		}
	}
	if newNode(pairing.Pairing{State: pairing.StateRevokedRemote}, Grant{State: StateActive}, now).State == StateActive {
		t.Error("revogado não pode controlar")
	}
}

func TestHostsLeaveGatewayOut(t *testing.T) {
	p := pairing.Pairing{Channels: []string{"10.0.0.2:8531", "https://casa.exemplo.com"}, ManualChannels: []string{"10.0.0.2:80", "[fe80::1]:8531"}}
	if got := hosts(p); !slices.Equal(got, []string{"10.0.0.2", "fe80::1"}) {
		t.Fatal(got)
	}
}

// O app Android tem de derivar o mesmo valor, e um acordo novo muda a chave.
func TestControlKeyVector(t *testing.T) {
	const shared, grant = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa", "00112233445566778899aabbccddeeff"
	if got := controlKey(shared, grant); got != "0038d00282c611f0ca25a1b687067c850df6fdd36ee6ce98e185cdad88413873" {
		t.Fatal(got)
	}
	if controlKey(shared, grant) == controlKey(shared, "outro") {
		t.Fatal("a chave não depende do acordo")
	}
}
