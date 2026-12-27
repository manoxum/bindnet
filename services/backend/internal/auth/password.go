package auth

import (
	"crypto/hmac"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
)

const passwordIterations = 200_000

// derivePassword deriva uma chave a partir da senha usando HMAC-SHA256
// iterado, sem adicionar dependencias fora da biblioteca padrao.
func derivePassword(password string, salt []byte) []byte {
	key := append([]byte{}, salt...)
	for i := 0; i < passwordIterations; i++ {
		mac := hmac.New(sha256.New, []byte(password))
		mac.Write(key)
		key = mac.Sum(nil)
	}
	return key
}

func (a *Administrator) validPassword(password string) bool {
	salt, err := hex.DecodeString(a.SaltHex)
	if err != nil {
		return false
	}
	expectedHash, err := hex.DecodeString(a.HashHex)
	if err != nil {
		return false
	}
	receivedHash := derivePassword(password, salt)
	return subtle.ConstantTimeCompare(receivedHash, expectedHash) == 1
}

func (a *Administrator) secret() []byte {
	secret, _ := hex.DecodeString(a.SecretHex)
	return secret
}
