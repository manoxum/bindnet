package naming

import (
	"crypto/rand"
	"encoding/hex"
	"regexp"
)

var TokenPattern = regexp.MustCompile(`^[0-9a-f]{48}$`)

// NewToken gera 24 bytes aleatorios (48 hex): impossivel de adivinhar.
func NewToken() string {
	b := make([]byte, 24)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}
