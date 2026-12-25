package files

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"bindnet/backend/internal/pairing"
)

// Sem tempo-limite global (um ficheiro de 128 MB demora): o contexto manda.
var peerHTTP = &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}

const peerTransferTimeout = 30 * time.Minute

// peerRequest assina e envia um pedido ao outro no, tentando os canais por
// ordem. Uma resposta 4xx encerra a tentativa (os outros canais levam ao
// mesmo no); um erro de rede ou 5xx passa ao canal seguinte.
func (p *Peers) peerRequest(ctx context.Context, pr pairing.Pairing, method, suffix string, query url.Values, sigBody []byte, open func() (io.Reader, int64, error)) (*http.Response, error) {
	bases := p.pairing.PeerBases(pr)
	if len(bases) == 0 {
		return nil, errors.New("nenhum canal conhecido para o outro Bindnet")
	}
	var failures []string
	for _, base := range bases {
		var body io.Reader
		var size int64
		if open != nil {
			var err error
			if body, size, err = open(); err != nil {
				return nil, err
			}
		}
		target := base + suffix
		if len(query) > 0 {
			target += "?" + query.Encode()
		}
		req, err := http.NewRequestWithContext(ctx, method, target, body)
		if err != nil {
			return nil, err
		}
		pairing.ApplyHost(req)
		if open != nil {
			req.ContentLength = size
			req.Header.Set("Content-Type", "application/octet-stream")
		}
		ts := time.Now().Unix()
		req.Header.Set(pairing.HeaderPairingID, pr.ID)
		req.Header.Set(pairing.HeaderTimestamp, strconv.FormatInt(ts, 10))
		req.Header.Set(pairing.HeaderSignature, pairing.Sign(pr.SharedKey, method, "/api/mesh/pairing"+suffix, ts, sigBody))
		resp, err := peerHTTP.Do(req)
		if err != nil {
			failures = append(failures, err.Error())
			continue
		}
		if resp.StatusCode >= 500 {
			failures = append(failures, fmt.Sprintf("respondeu %d", resp.StatusCode))
			resp.Body.Close()
			continue
		}
		return resp, nil
	}
	return nil, fmt.Errorf("o outro Bindnet não respondeu (%s)", strings.Join(failures, "; "))
}

func refused(resp *http.Response) error {
	data, _ := io.ReadAll(io.LimitReader(resp.Body, 2048))
	return fmt.Errorf("o outro Bindnet recusou (%d): %s", resp.StatusCode, strings.TrimSpace(string(data)))
}

// Send envia um ficheiro da lista local a um destino de nodes(). Um celular
// deste computador nao recebe ligacoes: fica na fila e vem ele busca-lo.
func (p *Peers) Send(ctx context.Context, to string, f File) error {
	id, phone, _ := strings.Cut(to, ":")
	pr, err := p.pairing.LiveByID(ctx, id)
	if err != nil {
		return err
	}
	if pr.Mobile {
		return queueForPhone(ctx, p.svc.db, pr.ID, f.ID, sender{})
	}
	return p.sendToComputer(ctx, pr, phone, f)
}

// sendToComputer passa duas vezes pelo ficheiro: a primeira calcula o SHA-256
// que a assinatura cobre, a segunda envia-o. phone e um celular desse
// computador; vazio para a caixa dele.
func (p *Peers) sendToComputer(ctx context.Context, pr pairing.Pairing, phone string, f File) error {
	src, err := p.svc.blobs.Open(bucket, f.objectKey)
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
		file, err := p.svc.blobs.Open(bucket, f.objectKey)
		return file, f.SizeBytes, err
	}
	query := url.Values{"name": {f.Name}, "size": {strconv.FormatInt(f.SizeBytes, 10)}}
	if phone != "" {
		query.Set("to", phone)
	}
	resp, err := p.peerRequest(ctx, pr, http.MethodPut, "/"+pr.ID+"/files/inbox", query, canonical(f.Name, f.SizeBytes, digest, phone), open)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		return refused(resp)
	}
	return nil
}

// ListShared pede ao par a lista do que ele partilha com os pares.
func (p *Peers) ListShared(ctx context.Context, pairingID string) ([]File, error) {
	pr, err := p.pairing.LiveByID(ctx, pairingID)
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	resp, err := p.peerRequest(ctx, pr, http.MethodGet, "/"+pr.ID+"/files/shared", nil, nil, nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		return nil, refused(resp)
	}
	var out struct {
		Files []File `json:"files"`
	}
	if err := decodeJSON(io.LimitReader(resp.Body, 1<<20), &out); err != nil {
		return nil, err
	}
	for i := range out.Files {
		out.Files[i].ShareToken, out.Files[i].BoxID, out.Files[i].PeerVisible = "", "", false
	}
	return out.Files, nil
}

// Fetch copia um ficheiro partilhado por um par para a lista local.
func (p *Peers) Fetch(ctx context.Context, pairingID, fileID string) (File, error) {
	ctx, cancel := context.WithTimeout(ctx, peerTransferTimeout)
	defer cancel()
	resp, err := p.openShared(ctx, pairingID, fileID)
	if err != nil {
		return File{}, err
	}
	defer resp.Body.Close()
	_, params, _ := mime.ParseMediaType(resp.Header.Get("Content-Disposition"))
	return p.svc.Store(ctx, params["filename"], resp.ContentLength, resp.Body, "")
}

// openShared abre um ficheiro partilhado por um par; quem chama fecha o corpo.
func (p *Peers) openShared(ctx context.Context, pairingID, fileID string) (*http.Response, error) {
	pr, err := p.pairing.LiveByID(ctx, pairingID)
	if err != nil {
		return nil, err
	}
	resp, err := p.peerRequest(ctx, pr, http.MethodGet, "/"+pr.ID+"/files/shared/"+url.PathEscape(fileID), nil, nil, nil)
	if err == nil && resp.StatusCode >= 300 {
		err = refused(resp)
		resp.Body.Close()
	}
	if err != nil {
		return nil, err
	}
	return resp, nil
}
