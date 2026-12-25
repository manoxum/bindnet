package files

import (
	"context"
	"database/sql"
	"errors"
	"log"
	"net/http"
	"strings"

	"bindnet/backend/internal/pairing"
)

var (
	errMeshNotAllowed = errors.New("o dono deste computador não libertou a malha para este celular (Bindnets → este celular → Tudo)")
	errPhoneHidden    = errors.New("esse celular não está a receber ficheiros da malha")
	errPhoneFull      = errors.New("esse celular tem ficheiros demais por receber")
)

// deliver encaminha um ficheiro ja guardado (em objectKey) para um destino de
// nodes(). Devolve o id do ficheiro quando o conteudo fica neste computador, a
// espera de um celular o vir buscar; vazio quando ja nao e preciso.
func (p *Peers) deliver(ctx context.Context, to string, f File, from sender) (keptID string, err error) {
	id, phone, _ := strings.Cut(to, ":")
	pr, err := p.pairing.LiveByID(ctx, id)
	if err != nil {
		return "", err
	}
	if !pr.Mobile {
		return "", p.sendToComputer(ctx, pr, phone, f)
	}
	if from.pairingID != "" { // vem da malha e nao do painel
		if !p.reachable(ctx, pr) {
			return "", errPhoneHidden
		}
		if err := phoneHasRoom(ctx, p.svc.db, pr.ID, from.pairingID, f.SizeBytes); err != nil {
			return "", err
		}
	}
	stored, err := insertFile(ctx, p.svc.db, f)
	if err != nil {
		return "", err
	}
	return stored.ID, queueForPhone(ctx, p.svc.db, pr.ID, stored.ID, from)
}

// phoneHasRoom aplica por remetente os limites da caixa entre computadores.
func phoneHasRoom(ctx context.Context, db *sql.DB, phoneID, fromID string, size int64) error {
	var count int
	var total int64
	err := db.QueryRowContext(ctx, `SELECT count(*), coalesce(sum(f.size_bytes), 0) FROM phone_files_out o JOIN shared_files f ON f.id = o.file_id
		WHERE o.pairing_id = $1 AND o.from_pairing = $2 AND o.fetched_at IS NULL`, phoneID, fromID).Scan(&count, &total)
	if err == nil && (count >= maxInboxPerPairing || total+size > maxInboxBytes) {
		return errPhoneFull
	}
	return err
}

// relay entrega o que um celular deste computador, ou outro no, enviou com
// destino. A recusa vai como 4xx: e a resposta final, nao se tenta outro canal.
func (p *Peers) relay(w http.ResponseWriter, r *http.Request, pr pairing.Pairing, to string, f File) {
	kept, err := "", errMeshNotAllowed
	// Um celular chega a toda a malha; outro computador, so aos celulares daqui.
	if usesMesh(pr) || (!pr.Mobile && p.isPhone(r.Context(), to)) {
		kept, err = p.deliver(r.Context(), to, f, sender{pr.ID, pr.PeerName})
	} else if !pr.Mobile {
		err = errPhoneHidden
	}
	if kept == "" {
		_ = p.svc.blobs.Delete(bucket, f.objectKey)
	}
	if err != nil {
		log.Printf("[backend] ficheiros: %q de %q para %s falhou: %v", f.Name, pr.PeerName, to, err)
	} else {
		log.Printf("[backend] ficheiros: %q (%d bytes) de %q encaminhado para %s", f.Name, f.SizeBytes, pr.PeerName, to)
	}
	respondStatus(w, map[string]string{"to": to}, err, http.StatusFailedDependency)
}

func (p *Peers) isPhone(ctx context.Context, id string) bool {
	_, live := p.pairing.MobileLive(ctx, id)
	return live
}

// upload guarda o ficheiro escolhido no painel e entrega-o logo ao destino, sem
// o deixar na lista de ficheiros quando vai para outro computador.
func (p *Peers) upload(r *http.Request) (File, error) {
	name := cleanName(r.URL.Query().Get("name"))
	if name == "" || r.ContentLength <= 0 || r.ContentLength > maxFileSize {
		return File{}, errors.New("ficheiro inválido (nome, tamanho conhecido e até 128 MB)")
	}
	f := File{Name: name, SizeBytes: r.ContentLength, ContentType: contentTypeOf(name), objectKey: "peers/" + newToken()}
	err := p.svc.blobs.Put(bucket, f.objectKey, r.Body)
	if err == nil {
		f.ID, err = p.deliver(r.Context(), r.PathValue("pid"), f, sender{})
	}
	if f.ID == "" {
		_ = p.svc.blobs.Delete(bucket, f.objectKey)
	}
	return f, err
}
