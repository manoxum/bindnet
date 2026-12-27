package channel

import (
	"context"
	"io"
	"mime"
	"net/http"
	"net/url"
	"time"

	"bindnet/backend/internal/files/reply"
	"bindnet/backend/internal/files/storage"
)

// ListShared pede ao par a lista do que ele partilha com os pares.
func (p *Channel) ListShared(ctx context.Context, pairingID string) ([]storage.File, error) {
	pr, err := p.Pairing.LiveByID(ctx, pairingID)
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	resp, err := p.PeerRequest(ctx, pr, http.MethodGet, "/"+pr.ID+"/files/shared", nil, nil, nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		return nil, refused(resp)
	}
	var out struct {
		Files []storage.File `json:"files"`
	}
	if err := reply.Decode(io.LimitReader(resp.Body, 1<<20), &out); err != nil {
		return nil, err
	}
	for i := range out.Files {
		out.Files[i].ShareToken, out.Files[i].BoxID, out.Files[i].PeerVisible = "", "", false
	}
	return out.Files, nil
}

// Fetch copia um ficheiro partilhado por um par para a lista local.
func (p *Channel) Fetch(ctx context.Context, pairingID, fileID string) (storage.File, error) {
	ctx, cancel := context.WithTimeout(ctx, peerTransferTimeout)
	defer cancel()
	resp, err := p.OpenShared(ctx, pairingID, fileID)
	if err != nil {
		return storage.File{}, err
	}
	defer resp.Body.Close()
	_, params, _ := mime.ParseMediaType(resp.Header.Get("Content-Disposition"))
	return p.Store.Store(ctx, params["filename"], resp.ContentLength, resp.Body, "")
}

// OpenShared abre um ficheiro partilhado por um par; quem chama fecha o corpo.
func (p *Channel) OpenShared(ctx context.Context, pairingID, fileID string) (*http.Response, error) {
	pr, err := p.Pairing.LiveByID(ctx, pairingID)
	if err != nil {
		return nil, err
	}
	resp, err := p.PeerRequest(ctx, pr, http.MethodGet, "/"+pr.ID+"/files/shared/"+url.PathEscape(fileID), nil, nil, nil)
	if err == nil && resp.StatusCode >= 300 {
		err = refused(resp)
		resp.Body.Close()
	}
	if err != nil {
		return nil, err
	}
	return resp, nil
}
