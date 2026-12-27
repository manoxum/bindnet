package gateway

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"strings"

	"golang.org/x/crypto/scrypt"
	"golang.org/x/crypto/ssh"
)

// --- senhas: scrypt com sal, sem dependencias alem de x/crypto.

func SignerFromPEM(value string) (ssh.Signer, error) {
	return ssh.ParsePrivateKey([]byte(value))
}

// AuthorizedKeyLine e a linha que o dono acrescenta ao authorized_keys do
// utilizador do host para o gateway poder entrar como ele.
func AuthorizedKeyLine(clientKeyPEM string) (string, error) {
	signer, err := SignerFromPEM(clientKeyPEM)
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(ssh.MarshalAuthorizedKey(signer.PublicKey()))) + " bindnet-gateway", nil
}

func HashPassword(password string) (string, error) {
	salt := make([]byte, 16)
	if _, err := rand.Read(salt); err != nil {
		return "", err
	}
	key, err := scrypt.Key([]byte(password), salt, 1<<15, 8, 1, 32)
	if err != nil {
		return "", err
	}
	return "scrypt$" + base64.RawStdEncoding.EncodeToString(salt) + "$" + base64.RawStdEncoding.EncodeToString(key), nil
}

func checkSSHPassword(hash, password string) bool {
	parts := strings.Split(hash, "$")
	if len(parts) != 3 || parts[0] != "scrypt" {
		return false
	}
	salt, err1 := base64.RawStdEncoding.DecodeString(parts[1])
	want, err2 := base64.RawStdEncoding.DecodeString(parts[2])
	if err1 != nil || err2 != nil {
		return false
	}
	got, err := scrypt.Key([]byte(password), salt, 1<<15, 8, 1, 32)
	return err == nil && subtle.ConstantTimeCompare(got, want) == 1
}

// NewPassword gera uma senha forte (160 bits) para o utilizador dedicado.
func NewPassword() (string, error) {
	raw := make([]byte, 20)
	if _, err := rand.Read(raw); err != nil {
		return "", err
	}
	text := strings.ToLower(base64.RawURLEncoding.EncodeToString(raw))
	return text[:8] + "-" + text[8:16] + "-" + text[16:24] + "-" + hex.EncodeToString(raw[:2]), nil
}
