package archive

import (
	"bytes"
	"compress/gzip"
	"crypto/aes"
	"crypto/cipher"
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"io"
)

// Formato do ficheiro .bnbk: linha de cabecalho JSON + "\n" + AES-256-GCM
// do JSON do Snapshot comprimido com gzip. O cabecalho entra como dados
// autenticados: alterar iteracoes/sal invalida o ficheiro.
const (
	magic          = "bindnet-backup"
	kdfIterations  = 600_000
	MinPassphrase  = 12
	maxHeaderBytes = 1024
)

type header struct {
	Magic      string `json:"magic"`
	Version    int    `json:"version"`
	KDF        string `json:"kdf"`
	Iterations int    `json:"iterations"`
	Salt       []byte `json:"salt"`
	Nonce      []byte `json:"nonce"`
}

var ErrPassphrase = errors.New("frase-passe errada ou ficheiro corrompido")

func Seal(passphrase string, snap Snapshot) ([]byte, error) {
	if len(passphrase) < MinPassphrase {
		return nil, errors.New("a frase-passe precisa de pelo menos 12 caracteres")
	}
	plain, err := json.Marshal(snap)
	if err != nil {
		return nil, err
	}
	var zipped bytes.Buffer
	zw := gzip.NewWriter(&zipped)
	if _, err := zw.Write(plain); err != nil {
		return nil, err
	}
	if err := zw.Close(); err != nil {
		return nil, err
	}
	h := header{Magic: magic, Version: 1, KDF: "pbkdf2-sha256", Iterations: kdfIterations, Salt: random(16), Nonce: random(12)}
	aead, err := newAEAD(passphrase, h)
	if err != nil {
		return nil, err
	}
	head, _ := json.Marshal(h)
	out := append(head, '\n')
	return aead.Seal(out, h.Nonce, zipped.Bytes(), head), nil
}

func Open(passphrase string, data []byte) (Snapshot, error) {
	newline := bytes.IndexByte(data, '\n')
	if newline < 0 || newline > maxHeaderBytes {
		return Snapshot{}, errors.New("ficheiro nao e uma copia do Bindnet")
	}
	head := data[:newline]
	var h header
	if err := json.Unmarshal(head, &h); err != nil || h.Magic != magic || h.Version != 1 || h.KDF != "pbkdf2-sha256" ||
		h.Iterations < 100_000 || h.Iterations > 10_000_000 || len(h.Salt) != 16 || len(h.Nonce) != 12 {
		return Snapshot{}, errors.New("ficheiro nao e uma copia do Bindnet (ou versao desconhecida)")
	}
	aead, err := newAEAD(passphrase, h)
	if err != nil {
		return Snapshot{}, err
	}
	zipped, err := aead.Open(nil, h.Nonce, data[newline+1:], head)
	if err != nil {
		return Snapshot{}, ErrPassphrase
	}
	zr, err := gzip.NewReader(bytes.NewReader(zipped))
	if err != nil {
		return Snapshot{}, err
	}
	plain, err := io.ReadAll(io.LimitReader(zr, 512<<20))
	if err != nil {
		return Snapshot{}, err
	}
	var snap Snapshot
	return snap, json.Unmarshal(plain, &snap)
}

func newAEAD(passphrase string, h header) (cipher.AEAD, error) {
	key, err := pbkdf2.Key(sha256.New, passphrase, h.Salt, h.Iterations, 32)
	if err != nil {
		return nil, err
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	return cipher.NewGCM(block)
}

func random(n int) []byte {
	b := make([]byte, n)
	_, _ = rand.Read(b)
	return b
}
