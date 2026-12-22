// Package audit escreve uma trilha minima de auditoria das acoes do painel
// (login/logout, mudancas de config, emissao/revogacao de certificado,
// start/stop de hotspot/dns) numa colecao CloverDB dedicada - NUNCA persiste
// logs de containers (isso continua sendo so streaming ao vivo via worker,
// ver internal/workerapi / LogsPanel.tsx).
package audit

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/ostafen/clover"

	"bindnet/backend/internal/platform/config"
)

const collection = "audit_log"

// Client e dono da CloverDB embutida: o mesmo banco serve a auditoria e o
// trace de credito (ver DB e hotspot/store.OpenCreditTrace).
type Client struct {
	db *clover.DB
}

// Open abre (ou cria) a CloverDB no diretorio CLOVER_DIR, que fica num
// volume Docker proprio do backend.
func Open() (*Client, error) {
	db, err := clover.Open(config.Getenv("CLOVER_DIR", "/clover"))
	if err != nil {
		return nil, fmt.Errorf("abrir CloverDB: %w", err)
	}
	if exists, err := db.HasCollection(collection); err != nil {
		return nil, err
	} else if !exists {
		if err := db.CreateCollection(collection); err != nil {
			return nil, err
		}
	}
	return &Client{db: db}, nil
}

// DB expoe a CloverDB subjacente - usada por internal/hotspot/store para
// guardar o trace de credito no mesmo banco (ver OpenCreditTrace).
func (a *Client) DB() *clover.DB {
	return a.db
}

// Record nunca propaga erro - falha ao gravar auditoria nao pode derrubar a
// acao principal do usuario, so loga o problema.
func (a *Client) Record(ctx context.Context, eventType, username string, details map[string]any) {
	doc := clover.NewDocument()
	doc.Set("type", eventType)
	doc.Set("username", username)
	doc.Set("details", details)
	doc.Set("createdAt", time.Now().UnixMilli())
	if _, err := a.db.InsertOne(collection, doc); err != nil {
		log.Printf("[backend] erro ao registrar auditoria (%s): %v", eventType, err)
	}
}

func (a *Client) Disconnect(ctx context.Context) {
	_ = a.db.Close()
}

// Ping verifica se a CloverDB continua utilizavel - usado pelo checklist
// de status do assistente de configuracao inicial.
func (a *Client) Ping(ctx context.Context) error {
	_, err := a.db.HasCollection(collection)
	return err
}
