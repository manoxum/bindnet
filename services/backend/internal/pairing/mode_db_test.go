package pairing

import (
	"context"
	"testing"
)

func setMeshMode(t *testing.T, s *Service, mode string) {
	if _, err := s.db.Exec(`INSERT INTO dns_config (key, value) VALUES ('MESH_MODE', $1) ON CONFLICT (key) DO UPDATE SET value = EXCLUDED.value`, mode); err != nil {
		t.Fatal(err)
	}
	s.modes = modeCache{}
	s.auth.clear()
}

// Sem envio (so a receber, ou desligada) o outro Bindnet deixa de usar os
// servicos deste e ve a oferta vazia; a oferta guardada volta ao religar.
func TestMeshModeStopsSending(t *testing.T) {
	a, b, id, _ := pairedNodes(t)
	ctx := context.Background()
	pb, _ := getPairing(ctx, b.db, id)
	token := Token(pb.ID, pb.SharedKey)
	t.Cleanup(func() { setMeshMode(t, a, "both") })

	for _, mode := range []string{"receive", "off"} {
		setMeshMode(t, a, mode)
		if authorizeAs(a, token, "flowcore.a.bnet.com", "10.0.0.5") {
			t.Fatalf("modo %s: o token do outro continua a passar", mode)
		}
		b.syncOnce(ctx)
		if got, _ := getPairing(ctx, b.db, id); got.PeerOfferEnabled || len(got.PeerOfferServices) != 0 {
			t.Fatalf("modo %s: o outro ainda ve oferta %v", mode, got.PeerOfferServices)
		}
	}
	setMeshMode(t, a, "send")
	if !authorizeAs(a, token, "flowcore.a.bnet.com", "10.0.0.5") {
		t.Fatal("modo send: devia voltar a passar")
	}
	b.syncOnce(ctx)
	if got, _ := getPairing(ctx, b.db, id); !got.PeerOfferEnabled || len(got.PeerOfferServices) != 1 {
		t.Fatalf("modo send: oferta nao voltou: %v", got.PeerOfferServices)
	}
}
