package boxes

import (
	"context"
	"log"

	"bindnet/backend/internal/files/hostdir"
	"bindnet/backend/internal/files/storage"
)

// validHostFolder valida a pasta de destino escolhida ao criar uma caixa:
// "" = so no painel; senao tem de existir dentro da pasta do host.
func (s *Service) validHostFolder(rel string) (string, error) {
	if rel == "" {
		return "", nil
	}
	if !s.host.Available() {
		return "", hostdir.ErrUnavailable
	}
	clean, err := hostdir.CleanFolder(rel)
	if err != nil {
		return "", err
	}
	if _, err := s.host.Resolve(clean); err != nil {
		return "", err
	}
	if clean == "" {
		return ".", nil
	}
	return clean, nil
}

// copyToHost copia um ficheiro recebido numa caixa para a pasta do host da
// caixa. Uma falha so fica no log: o ficheiro continua no painel.
func (s *Service) copyToHost(ctx context.Context, box DropBox, f storage.File) {
	if box.HostFolder == "" {
		return
	}
	body, err := s.Blobs.Open(storage.Bucket, f.ObjectKey)
	if err != nil {
		log.Printf("[backend] ficheiros: falha ao reler %q para a pasta do host: %v", f.Name, err)
		return
	}
	defer body.Close()
	path, err := s.host.Write(box.HostFolder, f.Name, body)
	if err != nil {
		log.Printf("[backend] ficheiros: falha ao copiar %q para a pasta %q do host: %v", f.Name, box.HostFolder, err)
		return
	}
	log.Printf("[backend] ficheiro %q copiado para %s", f.Name, path)
}
