package pairing

import (
	"strconv"
	"strings"
	"testing"
	"time"
)

// O mesmo vetor esta em services/worker/dns/internal/core/pairing_test.go.
func TestSignKnownVector(t *testing.T) {
	got := Sign("00112233445566778899aabbccddeeff00112233445566778899aabbccddeeff", "GET", "/discover/routes", 1700000000, nil)
	if got != "996b156d9617b248172fc0c4a69c5f05886bc2d1d1c4e2736da44c7156a24d51" {
		t.Fatalf("Sign = %s", got)
	}
}

func TestKeyExchangeAndToken(t *testing.T) {
	privA, pubA, _ := newKeyPair()
	privB, pubB, _ := newKeyPair()
	sharedA, err := deriveSharedKey(privA, pubB)
	if err != nil {
		t.Fatal(err)
	}
	sharedB, _ := deriveSharedKey(privB, pubA)
	if sharedA != sharedB || len(sharedA) != 64 {
		t.Fatalf("chaves partilhadas diferentes: %s %s", sharedA, sharedB)
	}
	if VerificationCode(pubA, pubB) != VerificationCode(pubB, pubA) {
		t.Fatal("o código de verificação tem de ser igual nos dois lados")
	}
	token := Token("id-1", sharedA)
	if !strings.HasPrefix(token, "id-1.") || token == Token("id-1", strings.Repeat("0", 64)) {
		t.Fatalf("token inesperado: %s", token)
	}
	now := time.Now()
	signature := Sign(sharedA, "POST", "/api/mesh/pairing/x/revoke", now.Unix(), []byte("{}"))
	if err := Verify(sharedB, "POST", "/api/mesh/pairing/x/revoke", strconv.FormatInt(now.Unix(), 10), signature, []byte("{}"), now); err != nil {
		t.Fatal(err)
	}
	if err := Verify(sharedB, "POST", "/api/mesh/pairing/x/revoke", strconv.FormatInt(now.Add(-10*time.Minute).Unix(), 10), signature, []byte("{}"), now); err == nil {
		t.Fatal("assinatura antiga aceite")
	}
}
