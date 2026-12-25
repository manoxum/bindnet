package files

import (
	"crypto/sha256"
	"encoding/hex"
	"io"
	"log"
	"mime"
	"net/http"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"bindnet/backend/internal/pairing"
)

// Peers troca ficheiros com os Bindnets emparelhados. Os pedidos entre nos
// levam o id do emparelhamento e uma assinatura HMAC (chave partilhada) e so
// valem com o emparelhamento ativo e dentro da validade. Caminho canonico:
// /api/mesh/pairing/{id}/files/... (o gateway reescreve /_bindnet/pairing/).
type Peers struct {
	svc     *Service
	pairing *pairing.Service
	busy    sync.Map // um envio de cada vez por emparelhamento
	phones  phoneCache
}

func NewPeers(svc *Service, p *pairing.Service) *Peers { return &Peers{svc: svc, pairing: p} }

// canonical e o que a assinatura cobre de um envio: o corpo e um fluxo, por
// isso assina-se o nome, o tamanho e o SHA-256 do conteudo. O destino (to) so
// entra quando existe, para continuar igual ao que as versoes antigas assinam.
func canonical(name string, size int64, digest, to string) []byte {
	text := name + "\n" + strconv.FormatInt(size, 10) + "\n" + digest
	if to != "" {
		text += "\n" + to
	}
	return []byte(text)
}

// peerAuth devolve o emparelhamento ativo a que o pedido diz pertencer, ou
// responde 404/401. A assinatura confere-se depois (o envio so a fecha no fim).
func (p *Peers) peerAuth(w http.ResponseWriter, r *http.Request) (pairing.Pairing, bool) {
	id := r.PathValue("id")
	pr, err := p.pairing.LiveByID(r.Context(), id)
	if err != nil {
		http.Error(w, "emparelhamento desconhecido", http.StatusNotFound)
		return pr, false
	}
	if r.Header.Get(pairing.HeaderPairingID) != id {
		http.Error(w, "emparelhamento inválido", http.StatusUnauthorized)
		return pr, false
	}
	if _, live := p.pairing.MobileLive(r.Context(), id); pr.Mobile && !live {
		http.Error(w, pairing.ErrMeshOff.Error(), http.StatusForbidden)
		return pr, false
	}
	return pr, true
}

func (p *Peers) verifyEmpty(w http.ResponseWriter, r *http.Request, pr pairing.Pairing) bool {
	err := pairing.SignedAt(pr, r.Method, r.URL.Path, r.Header.Get(pairing.HeaderTimestamp), r.Header.Get(pairing.HeaderSignature), nil, time.Now())
	if err != nil {
		http.Error(w, "assinatura inválida", http.StatusUnauthorized)
	}
	return err == nil
}

// RegisterPeerRoutes regista os pedidos que o outro Bindnet faz a este.
func (p *Peers) RegisterPeerRoutes(mux *http.ServeMux) {
	base := "/api/mesh/pairing/{id}/files/"
	mux.HandleFunc("PUT "+base+"inbox", p.receive)
	p.registerMeshRoutes(mux, base)
	mux.HandleFunc("GET "+base+"shared", func(w http.ResponseWriter, r *http.Request) {
		pr, ok := p.peerAuth(w, r)
		if !ok || !p.verifyEmpty(w, r, pr) {
			return
		}
		if pr.Mobile {
			list, err := listForPhone(r.Context(), p.svc.db, pr.ID)
			respond(w, map[string]any{"files": list}, err)
			return
		}
		list, err := listPeerVisible(r.Context(), p.svc.db)
		respond(w, map[string]any{"files": list}, err)
	})
	mux.HandleFunc("GET "+base+"shared/{fileId}", func(w http.ResponseWriter, r *http.Request) {
		pr, ok := p.peerAuth(w, r)
		if !ok || !p.verifyEmpty(w, r, pr) {
			return
		}
		file, err := fileByID(r.Context(), p.svc.db, r.PathValue("fileId"))
		sent := err == nil && pr.Mobile && sentToPhone(r.Context(), p.svc.db, pr.ID, file.ID)
		if err != nil || (!file.PeerVisible && !sent) {
			http.Error(w, "ficheiro não disponível para os pares", http.StatusNotFound)
			return
		}
		if err := p.svc.Serve(r.Context(), w, file); err != nil {
			log.Printf("[backend] ficheiros: falha a servir %s a um par: %v", file.ID, err)
			return
		}
		if sent {
			markFetched(r.Context(), p.svc.db, pr.ID, file.ID)
		}
	})
}

type countReader struct {
	r io.Reader
	n int64
}

func (c *countReader) Read(b []byte) (int, error) {
	n, err := c.r.Read(b)
	c.n += int64(n)
	return n, err
}

// receive guarda um ficheiro enviado por um par como pendente: so passa para a
// lista de ficheiros quando o operador o aceita.
func (p *Peers) receive(w http.ResponseWriter, r *http.Request) {
	started := time.Now()
	pr, ok := p.peerAuth(w, r)
	if !ok {
		return
	}
	name, to := cleanName(r.URL.Query().Get("name")), r.URL.Query().Get("to")
	size, _ := strconv.ParseInt(r.URL.Query().Get("size"), 10, 64)
	if name == "" || size <= 0 || size > maxFileSize || r.ContentLength != size {
		http.Error(w, "ficheiro inválido (nome, tamanho conhecido e até 128 MB)", http.StatusBadRequest)
		return
	}
	if _, loaded := p.busy.LoadOrStore(pr.ID, true); loaded {
		http.Error(w, "já há um envio seu em curso", http.StatusTooManyRequests)
		return
	}
	defer p.busy.Delete(pr.ID)
	count, total, err := pendingUsage(r.Context(), p.svc.db, pr.ID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if count >= maxInboxPerPairing || total+size > maxInboxBytes {
		http.Error(w, "há ficheiros pendentes demais neste Bindnet: o operador tem de aceitar ou descartar", http.StatusInsufficientStorage)
		return
	}
	key := "peers/" + time.Now().UTC().Format("2006/01/02/") + newToken()
	hasher := sha256.New()
	counted := &countReader{r: io.LimitReader(io.TeeReader(r.Body, hasher), size+1)}
	if err := p.svc.blobs.Put(bucket, key, counted); err != nil {
		_ = p.svc.blobs.Delete(bucket, key)
		http.Error(w, "envio interrompido", http.StatusBadRequest)
		return
	}
	digest := hex.EncodeToString(hasher.Sum(nil))
	sigErr := pairing.SignedAt(pr, r.Method, r.URL.Path, r.Header.Get(pairing.HeaderTimestamp), r.Header.Get(pairing.HeaderSignature), canonical(name, size, digest, to), started)
	if counted.n != size || sigErr != nil {
		_ = p.svc.blobs.Delete(bucket, key)
		http.Error(w, "assinatura ou tamanho inválidos", http.StatusUnauthorized)
		return
	}
	contentType := contentTypeOf(name)
	if to != "" {
		p.relay(w, r, pr, to, File{Name: name, SizeBytes: size, ContentType: contentType, objectKey: key})
		return
	}
	rec, err := insertReceived(r.Context(), p.svc.db, Received{PairingID: pr.ID, PeerName: pr.PeerName, Name: name, SizeBytes: size, ContentType: contentType, objectKey: key})
	if err != nil {
		_ = p.svc.blobs.Delete(bucket, key)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	log.Printf("[backend] ficheiros: %q (%d bytes) recebido de %q, a aguardar aceitação", name, size, pr.PeerName)
	p.svc.emit("📨 Ficheiro de "+pr.PeerName, name+" ("+humanSize(size)+") aguarda a sua aceitação.", "/files#receive")
	respondStatus(w, map[string]string{"id": rec.ID}, nil, http.StatusInternalServerError)
}

func contentTypeOf(name string) string {
	if kind := mime.TypeByExtension(strings.ToLower(filepath.Ext(name))); kind != "" {
		return kind
	}
	return "application/octet-stream"
}
