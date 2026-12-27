package peers

import (
	"crypto/sha256"
	"encoding/hex"
	"io"
	"log"
	"net/http"
	"strconv"
	"time"

	"bindnet/backend/internal/files/naming"
	"bindnet/backend/internal/files/peers/channel"
	"bindnet/backend/internal/files/peers/mailbox"
	"bindnet/backend/internal/files/reply"
	"bindnet/backend/internal/files/storage"
	"bindnet/backend/internal/pairing"
)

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
	pr, ok := p.PeerAuth(w, r)
	if !ok {
		return
	}
	name, to := naming.CleanName(r.URL.Query().Get("name")), r.URL.Query().Get("to")
	size, _ := strconv.ParseInt(r.URL.Query().Get("size"), 10, 64)
	if name == "" || size <= 0 || size > storage.MaxFileSize || r.ContentLength != size {
		http.Error(w, "ficheiro inválido (nome, tamanho conhecido e até 128 MB)", http.StatusBadRequest)
		return
	}
	if _, loaded := p.busy.LoadOrStore(pr.ID, true); loaded {
		http.Error(w, "já há um envio seu em curso", http.StatusTooManyRequests)
		return
	}
	defer p.busy.Delete(pr.ID)
	count, total, err := mailbox.PendingUsage(r.Context(), p.Store.DB, pr.ID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if count >= mailbox.MaxInboxPerPairing || total+size > mailbox.MaxInboxBytes {
		http.Error(w, "há ficheiros pendentes demais neste Bindnet: o operador tem de aceitar ou descartar", http.StatusInsufficientStorage)
		return
	}
	key := "peers/" + time.Now().UTC().Format("2006/01/02/") + naming.NewToken()
	hasher := sha256.New()
	counted := &countReader{r: io.LimitReader(io.TeeReader(r.Body, hasher), size+1)}
	if err := p.Store.Blobs.Put(storage.Bucket, key, counted); err != nil {
		_ = p.Store.Blobs.Delete(storage.Bucket, key)
		http.Error(w, "envio interrompido", http.StatusBadRequest)
		return
	}
	digest := hex.EncodeToString(hasher.Sum(nil))
	sigErr := pairing.SignedAt(pr, r.Method, r.URL.Path, r.Header.Get(pairing.HeaderTimestamp), r.Header.Get(pairing.HeaderSignature), channel.Canonical(name, size, digest, to), started)
	if counted.n != size || sigErr != nil {
		_ = p.Store.Blobs.Delete(storage.Bucket, key)
		http.Error(w, "assinatura ou tamanho inválidos", http.StatusUnauthorized)
		return
	}
	contentType := naming.ContentTypeOf(name)
	if to != "" {
		p.relay(w, r, pr, to, storage.File{Name: name, SizeBytes: size, ContentType: contentType, ObjectKey: key})
		return
	}
	rec, err := mailbox.InsertReceived(r.Context(), p.Store.DB, mailbox.Received{PairingID: pr.ID, PeerName: pr.PeerName, Name: name, SizeBytes: size, ContentType: contentType, ObjectKey: key})
	if err != nil {
		_ = p.Store.Blobs.Delete(storage.Bucket, key)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	log.Printf("[backend] ficheiros: %q (%d bytes) recebido de %q, a aguardar aceitação", name, size, pr.PeerName)
	p.Store.Emit("📨 Ficheiro de "+pr.PeerName, name+" ("+naming.HumanSize(size)+") aguarda a sua aceitação.", "/files#receive")
	reply.JSONStatus(w, map[string]string{"id": rec.ID}, nil, http.StatusInternalServerError)
}
