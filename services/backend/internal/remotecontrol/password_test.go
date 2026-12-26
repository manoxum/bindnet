package remotecontrol

import (
	"encoding/hex"
	"testing"
)

// O app Android tem o mesmo vetor: se isto mudar, muda tambem la.
func TestAccessProofVector(t *testing.T) {
	key := accessKey("senha-do-ensaio", "11111111-2222-4333-8444-555555555555")
	t.Log(hex.EncodeToString(key), proofOf(key, "000102030405060708090a0b0c0d0e0f"))
	if proofOf(key, "a") == proofOf(key, "b") || hex.EncodeToString(accessKey("outra-senha", "x")) == hex.EncodeToString(key) {
		t.Fatal("a prova tem de depender da senha e do pedido")
	}
}
