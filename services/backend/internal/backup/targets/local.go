package targets

import (
	"bytes"
	"context"
	"io"

	"bindnet/backend/internal/blobstore"
)

const localBucket = "bindnet-backups"

// Local guarda num volume do stack (protege de erros no painel e
// de um banco corrompido, nao da perda do disco: use tambem um remoto).
type Local struct{ Blobs *blobstore.Store }

func (Local) Name() string { return "local" }

func (d Local) Upload(ctx context.Context, fileName string, data []byte) (string, error) {
	if err := d.Blobs.Put(localBucket, fileName, bytes.NewReader(data)); err != nil {
		return "", err
	}
	return fileName, nil
}

func (d Local) Remove(ctx context.Context, ref string) error {
	return d.Blobs.Delete(localBucket, ref)
}

// Read devolve uma copia guardada em disco (restauro a partir da lista).
func (d Local) Read(ctx context.Context, ref string) ([]byte, error) {
	file, err := d.Blobs.Open(localBucket, ref)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	return io.ReadAll(io.LimitReader(file, MaxBytes))
}
