package signing

import (
	"testing"
)

// Vetores partilhados com o app Android (services/android/core,
// PairingCryptoTest): se mudarem aqui, o celular deixa de se entender com este
// Bindnet e a mudanca tem de ser avaliada como quebra de compatibilidade.
func TestMobileCryptoVectors(t *testing.T) {
	const (
		private = "77076d0a7318a57d3c16c17251b266452dfa2f2a9c0ae7e4b9e0d7d2e4a7a4a1"
		peer    = "de9edb7d7b7dc1b4d35b61c2ece435373f8343c85b78674dadfc7e146f882b4f"
		id      = "11111111-2222-4333-8444-555555555555"
	)
	shared, err := DeriveSharedKey(private, peer)
	if err != nil {
		t.Fatal(err)
	}
	for name, pair := range map[string][2]string{
		"chave":      {shared, "b5d0a7b306726cc4558e6960bf7fdc59ef7a5724d154e090bf9fb2c894277f51"},
		"assinatura": {Sign(shared, "GET", "/api/mesh/pairing/"+id+"/status", 1766650000, nil), "6d5528f1b4d8d1b73a579a37796f9ef9ca24db1701fcc53bf9a52eebb8b9d1f1"},
		"token":      {Token(id, shared), id + ".f9f161cb233787e0dc60a252ceca776ee2dc005258eb0574"},
		"codigo":     {VerificationCode(peer, "ab"+peer[2:]), "975 972"},
	} {
		if pair[0] != pair[1] {
			t.Errorf("%s = %s, esperado %s", name, pair[0], pair[1])
		}
	}
}
