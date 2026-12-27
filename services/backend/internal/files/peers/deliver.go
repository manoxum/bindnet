package peers

import (
	"context"
	"errors"
	"log"
	"net/http"
	"strings"

	"bindnet/backend/internal/files/naming"
	"bindnet/backend/internal/files/peers/mailbox"
	"bindnet/backend/internal/files/peers/mesh"
	"bindnet/backend/internal/files/reply"
	"bindnet/backend/internal/files/storage"
	"bindnet/backend/internal/pairing"
)

var (
	errMeshNotAllowed = errors.New("o dono deste computador não libertou a malha para este celular (Bindnets → este celular → Tudo)")
	errPhoneHidden    = errors.New("esse celular não está a receber ficheiros da malha")
)

// deliver encaminha um ficheiro ja guardado (em objectKey) para um destino de
// nodes(). Devolve o id do ficheiro quando o conteudo fica neste computador, a
// espera de um celular o vir buscar; vazio quando ja nao e preciso.
func (p *Peers) deliver(ctx context.Context, to string, f storage.File, from mailbox.Sender) (keptID string, err error) {
	id, phone, _ := strings.Cut(to, ":")
	pr, err := p.Pairing.LiveByID(ctx, id)
	if err != nil {
		return "", err
	}
	if !pr.Mobile {
		return "", p.SendToComputer(ctx, pr, phone, f)
	}
	if from.PairingID != "" { // vem da malha e nao do painel
		if !p.Reachable(ctx, pr) {
			return "", errPhoneHidden
		}
		if err := mailbox.PhoneHasRoom(ctx, p.Store.DB, pr.ID, from.PairingID, f.SizeBytes); err != nil {
			return "", err
		}
	}
	stored, err := storage.InsertFile(ctx, p.Store.DB, f)
	if err != nil {
		return "", err
	}
	return stored.ID, mailbox.QueueForPhone(ctx, p.Store.DB, pr.ID, stored.ID, from)
}

// relay entrega o que um celular deste computador, ou outro no, enviou com
// destino. A recusa vai como 4xx: e a resposta final, nao se tenta outro canal.
func (p *Peers) relay(w http.ResponseWriter, r *http.Request, pr pairing.Pairing, to string, f storage.File) {
	kept, err := "", errMeshNotAllowed
	// Um celular chega a toda a malha; outro computador, so aos celulares daqui.
	if mesh.UsesMesh(pr) || (!pr.Mobile && p.isPhone(r.Context(), to)) {
		kept, err = p.deliver(r.Context(), to, f, mailbox.Sender{PairingID: pr.ID, Name: pr.PeerName})
	} else if !pr.Mobile {
		err = errPhoneHidden
	}
	if kept == "" {
		_ = p.Store.Blobs.Delete(storage.Bucket, f.ObjectKey)
	}
	if err != nil {
		log.Printf("[backend] ficheiros: %q de %q para %s falhou: %v", f.Name, pr.PeerName, to, err)
	} else {
		log.Printf("[backend] ficheiros: %q (%d bytes) de %q encaminhado para %s", f.Name, f.SizeBytes, pr.PeerName, to)
	}
	reply.JSONStatus(w, map[string]string{"to": to}, err, http.StatusFailedDependency)
}

func (p *Peers) isPhone(ctx context.Context, id string) bool {
	_, live := p.Pairing.MobileLive(ctx, id)
	return live
}

// upload guarda o ficheiro escolhido no painel e entrega-o logo ao destino, sem
// o deixar na lista de ficheiros quando vai para outro computador.
func (p *Peers) upload(r *http.Request) (storage.File, error) {
	name := naming.CleanName(r.URL.Query().Get("name"))
	if name == "" || r.ContentLength <= 0 || r.ContentLength > storage.MaxFileSize {
		return storage.File{}, errors.New("ficheiro inválido (nome, tamanho conhecido e até 128 MB)")
	}
	f := storage.File{Name: name, SizeBytes: r.ContentLength, ContentType: naming.ContentTypeOf(name), ObjectKey: "peers/" + naming.NewToken()}
	err := p.Store.Blobs.Put(storage.Bucket, f.ObjectKey, r.Body)
	if err == nil {
		f.ID, err = p.deliver(r.Context(), r.PathValue("pid"), f, mailbox.Sender{})
	}
	if f.ID == "" {
		_ = p.Store.Blobs.Delete(storage.Bucket, f.ObjectKey)
	}
	return f, err
}

// Send envia um ficheiro da lista local a um destino de nodes(). Um celular
// deste computador nao recebe ligacoes: fica na fila e vem ele busca-lo.
func (p *Peers) Send(ctx context.Context, to string, f storage.File) error {
	id, phone, _ := strings.Cut(to, ":")
	pr, err := p.Pairing.LiveByID(ctx, id)
	if err != nil {
		return err
	}
	if pr.Mobile {
		return mailbox.QueueForPhone(ctx, p.Store.DB, pr.ID, f.ID, mailbox.Sender{})
	}
	return p.SendToComputer(ctx, pr, phone, f)
}
