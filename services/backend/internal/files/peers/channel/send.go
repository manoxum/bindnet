package channel

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"bindnet/backend/internal/files/storage"
	"bindnet/backend/internal/pairing"
)

const peerTransferTimeout = 30 * time.Minute

// SendToComputer passa duas vezes pelo ficheiro: a primeira calcula o SHA-256
// que a assinatura cobre, a segunda envia-o. phone e um celular desse
// computador; vazio para a caixa dele.
func (p *Channel) SendToComputer(ctx context.Context, pr pairing.Pairing, phone string, f storage.File) error {
	src, err := p.Store.Blobs.Open(storage.Bucket, f.ObjectKey)
	if err != nil {
		return err
	}
	hasher := sha256.New()
	_, err = io.Copy(hasher, src)
	src.Close()
	if err != nil {
		return err
	}
	digest := hex.EncodeToString(hasher.Sum(nil))
	ctx, cancel := context.WithTimeout(ctx, peerTransferTimeout)
	defer cancel()
	open := func() (io.Reader, int64, error) {
		file, err := p.Store.Blobs.Open(storage.Bucket, f.ObjectKey)
		return file, f.SizeBytes, err
	}
	query := url.Values{"name": {f.Name}, "size": {strconv.FormatInt(f.SizeBytes, 10)}}
	if phone != "" {
		query.Set("to", phone)
	}
	resp, err := p.PeerRequest(ctx, pr, http.MethodPut, "/"+pr.ID+"/files/inbox", query, Canonical(f.Name, f.SizeBytes, digest, phone), open)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		return refused(resp)
	}
	return nil
}
