// Package pairing implementa o emparelhamento entre Bindnets: um no emite o
// pedido, o outro aceita ou recusa, e so emparelhamentos ativos trocam
// rotas, tuneis e acessos aos servicos expostos. Cada lado decide o que
// oferece ao outro (e por quanto tempo) e qualquer lado revoga quando quiser.
//
// Os dois nos trocam chaves X25519 no pedido e na aceitacao; da chave
// partilhada saem a assinatura HMAC dos pedidos entre os nos (descoberta,
// estado, revogacao) e o token que o tunel envia ao nginx do outro no.
package pairing

import (
	"crypto/ecdh"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"
)

// Cabecalhos dos pedidos assinados entre nos e do token HTTP do tunel.
const (
	HeaderPairingID = "X-Bindnet-Pairing-Id"
	HeaderTimestamp = "X-Bindnet-Timestamp"
	HeaderSignature = "X-Bindnet-Signature"
	HeaderToken     = "X-Bindnet-Pairing"
	signatureWindow = 5 * time.Minute
)

func newKeyPair() (privateHex, publicHex string, err error) {
	key, err := ecdh.X25519().GenerateKey(rand.Reader)
	if err != nil {
		return "", "", err
	}
	return hex.EncodeToString(key.Bytes()), hex.EncodeToString(key.PublicKey().Bytes()), nil
}

// deriveSharedKey combina a chave privada deste no com a publica do outro.
func deriveSharedKey(privateHex, peerPublicHex string) (string, error) {
	privateBytes, err := hex.DecodeString(privateHex)
	if err != nil {
		return "", err
	}
	peerBytes, err := hex.DecodeString(peerPublicHex)
	if err != nil {
		return "", errors.New("chave pública do outro Bindnet inválida")
	}
	private, err := ecdh.X25519().NewPrivateKey(privateBytes)
	if err != nil {
		return "", err
	}
	public, err := ecdh.X25519().NewPublicKey(peerBytes)
	if err != nil {
		return "", errors.New("chave pública do outro Bindnet inválida")
	}
	secret, err := private.ECDH(public)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(append([]byte("bindnet-pairing-v1:"), secret...))
	return hex.EncodeToString(sum[:]), nil
}

func mac(keyHex string, parts ...string) string {
	key, _ := hex.DecodeString(keyHex)
	h := hmac.New(sha256.New, key)
	h.Write([]byte(strings.Join(parts, "\n")))
	return hex.EncodeToString(h.Sum(nil))
}

// responseMethod separa a assinatura de uma resposta da de um pedido.
const responseMethod = "RESPONSE"

// Sign assina um pedido entre nos (metodo, caminho, instante e corpo).
func Sign(keyHex, method, path string, timestamp int64, body []byte) string {
	sum := sha256.Sum256(body)
	return mac(keyHex, method, path, strconv.FormatInt(timestamp, 10), hex.EncodeToString(sum[:]))
}

// Verify confere a assinatura e a janela de tempo (contra repeticoes antigas).
func Verify(keyHex, method, path, timestampRaw, signature string, body []byte, now time.Time) error {
	timestamp, err := strconv.ParseInt(timestampRaw, 10, 64)
	if err != nil {
		return errors.New("instante da assinatura inválido")
	}
	if delta := now.Sub(time.Unix(timestamp, 0)); delta > signatureWindow || delta < -signatureWindow {
		return errors.New("assinatura fora da janela de tempo (relógios desacertados?)")
	}
	if !hmac.Equal([]byte(Sign(keyHex, method, path, timestamp, body)), []byte(signature)) {
		return errors.New("assinatura inválida")
	}
	return nil
}

// Token e o valor do cabecalho X-Bindnet-Pairing que o tunel envia ao outro
// no (sempre sobre TLS): <id>.<mac>. Nunca passa em HTTP simples.
func Token(id, sharedKey string) string {
	return id + "." + mac(sharedKey, "http-token", id)[:48]
}

// VerificationCode e o codigo mostrado nos dois paineis para confirmar que
// as chaves sao as mesmas dos dois lados (sem intermediario).
func VerificationCode(publicA, publicB string) string {
	keys := []string{publicA, publicB}
	sort.Strings(keys)
	sum := sha256.Sum256([]byte(strings.Join(keys, ":")))
	value := (uint32(sum[0])<<16 | uint32(sum[1])<<8 | uint32(sum[2])) % 1000000
	return fmt.Sprintf("%03d %03d", value/1000, value%1000)
}
