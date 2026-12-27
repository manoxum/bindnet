package pairing

import (
	"context"
	"strings"
	"testing"
)

// O dono decide por servico se o consumidor pode repartilhar: so entra o que
// esta na oferta, e o outro lado le-o pela sincronizacao assinada.
func TestOwnerDecidesReshare(t *testing.T) {
	a, b, id, _ := pairedNodes(t)
	ctx := context.Background()

	if _, err := a.UpdateOffer(ctx, id, []string{"flowcore.a.bnet.com"}, []string{"flowcore.a.bnet.com", "fora.da.oferta.com"}, false, nil); err != nil {
		t.Fatal(err)
	}
	pa, _ := getPairing(ctx, a.db, id)
	if strings.Join(pa.OfferReshare, ",") != "flowcore.a.bnet.com" {
		t.Fatalf("repartilha fora da oferta foi guardada: %v", pa.OfferReshare)
	}
	b.syncOnce(ctx)
	pb, _ := getPairing(ctx, b.db, id)
	if !PeerReshares(pb, "x.flowcore.a.bnet.com") || PeerReshares(pb, "outro.a.bnet.com") {
		t.Fatalf("B le repartilha %v", pb.PeerOfferReshare)
	}

	if _, err := a.UpdateOffer(ctx, id, []string{"flowcore.a.bnet.com"}, nil, false, nil); err != nil {
		t.Fatal(err)
	}
	b.syncOnce(ctx)
	if pb, _ = getPairing(ctx, b.db, id); PeerReshares(pb, "flowcore.a.bnet.com") {
		t.Fatal("retirar a repartilha nao chegou a B")
	}
}
