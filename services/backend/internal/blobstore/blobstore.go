// Package blobstore guarda conteudo (ficheiros partilhados, copias de
// seguranca) em disco, num volume Docker normal. Cada "bucket" e uma
// pasta e cada chave um caminho relativo dentro dela.
package blobstore

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

type Store struct{ root string }

func New(root string) *Store { return &Store{root: root} }

// path resolve bucket/key e recusa qualquer caminho que saia da raiz.
func (s *Store) path(bucket, key string) (string, error) {
	full := filepath.Join(s.root, bucket, filepath.FromSlash(key))
	if !strings.HasPrefix(full, filepath.Join(s.root, bucket)+string(os.PathSeparator)) {
		return "", fmt.Errorf("chave invalida: %q", key)
	}
	return full, nil
}

// Put grava o corpo num ficheiro temporario e renomeia no fim, para uma
// falha a meio nunca deixar um objeto truncado visivel.
func (s *Store) Put(bucket, key string, body io.Reader) error {
	full, err := s.path(bucket, key)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(full), 0o750); err != nil {
		return fmt.Errorf("armazenamento indisponivel: %w", err)
	}
	tmp, err := os.CreateTemp(filepath.Dir(full), ".upload-*")
	if err != nil {
		return fmt.Errorf("armazenamento indisponivel: %w", err)
	}
	defer os.Remove(tmp.Name())
	if _, err := io.Copy(tmp, body); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), full)
}

// Open abre um objeto para leitura; o chamador fecha o ficheiro.
func (s *Store) Open(bucket, key string) (*os.File, error) {
	full, err := s.path(bucket, key)
	if err != nil {
		return nil, err
	}
	return os.Open(full)
}

// Delete remove um objeto; apagar um que ja nao existe nao e erro.
func (s *Store) Delete(bucket, key string) error {
	full, err := s.path(bucket, key)
	if err != nil {
		return err
	}
	if err := os.Remove(full); err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}
