package core

import "testing"

// O mesmo vetor esta em services/backend/internal/pairing/crypto_test.go:
// backend e dns-provider tem de assinar igual.
func TestSignRequestKnownVector(t *testing.T) {
	got := SignRequest("00112233445566778899aabbccddeeff00112233445566778899aabbccddeeff", "GET", "/discover/routes", 1700000000, nil)
	if got != "996b156d9617b248172fc0c4a69c5f05886bc2d1d1c4e2736da44c7156a24d51" {
		t.Fatalf("SignRequest = %s", got)
	}
}
