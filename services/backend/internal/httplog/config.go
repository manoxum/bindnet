// Package httplog e o inspetor de pedidos HTTP do nginx de borda. Ligado,
// escreve conf.d/bindnet-request-log.conf (log_format em JSON + access_log
// ao nivel http). Assim cobre todos os sites que nao definem o seu proprio
// access_log: os gerados pelo Bindnet e os publicados pelo KaxaFirme no
// mesmo nginx. Desligado, o ficheiro e o log sao apagados.
package httplog

import (
	"context"
	"errors"
	"log"
	"os"
	"path/filepath"
	"time"
)

const (
	confName = "conf.d/bindnet-request-log.conf"
	logDir   = "bindnet-logs"
	logName  = "requests.jsonl"
	// maxLogBytes: acima disto o ficheiro e truncado (o nginx escreve com
	// O_APPEND, por isso continua a escrever no inicio sem reabrir).
	maxLogBytes = 50 << 20
)

// Caminho visto pelo nginx (o volume nginx_config e o /etc/nginx dele).
const nginxLogPath = "/etc/nginx/" + logDir + "/" + logName

// Sem cabecalhos nem corpos (privacidade e tamanho): so a linha de pedido,
// estado, tempos, upstream, referer e user-agent.
const confBody = `# Gerado pelo Bindnet (Desenvolvimento -> Pedidos HTTP). Nao editar.
log_format bindnet_requests escape=json '{"t":"$time_iso8601","c":"$remote_addr","sch":"$scheme","h":"$host",'
    '"m":"$request_method","u":"$request_uri","s":"$status","b":"$body_bytes_sent","rt":"$request_time",'
    '"ut":"$upstream_response_time","up":"$upstream_addr","r":"$http_referer","a":"$http_user_agent"}';
access_log ` + nginxLogPath + ` bindnet_requests buffer=16k flush=1s;
`

// Reloader valida e recarrega o nginx de borda.
type Reloader interface {
	Reload(ctx context.Context) error
}

type Service struct {
	root   string // raiz do volume nginx_config no backend
	reload Reloader
}

func NewService(root string, reload Reloader) *Service {
	return &Service{root: root, reload: reload}
}

func (s *Service) confPath() string { return filepath.Join(s.root, confName) }
func (s *Service) logPath() string  { return filepath.Join(s.root, logDir, logName) }

func (s *Service) Enabled() bool {
	_, err := os.Stat(s.confPath())
	return err == nil
}

// SetEnabled liga/desliga. Se o nginx recusar a configuracao, desfaz.
func (s *Service) SetEnabled(ctx context.Context, enabled bool) error {
	if enabled {
		for _, dir := range []string{logDir, filepath.Dir(confName)} {
			if err := os.MkdirAll(filepath.Join(s.root, dir), 0o755); err != nil {
				return err
			}
		}
		if err := os.WriteFile(s.confPath(), []byte(confBody), 0o644); err != nil {
			return err
		}
		if err := s.reload.Reload(ctx); err != nil {
			_ = os.Remove(s.confPath())
			_ = s.reload.Reload(ctx)
			return errors.Join(errors.New("o nginx recusou o log de pedidos; nada foi alterado"), err)
		}
		return nil
	}
	if err := os.Remove(s.confPath()); err != nil && !os.IsNotExist(err) {
		return err
	}
	err := s.reload.Reload(ctx)
	_ = os.Remove(s.logPath())
	return err
}

// Clear esvazia o log sem desligar.
func (s *Service) Clear() error {
	err := os.Truncate(s.logPath(), 0)
	if os.IsNotExist(err) {
		return nil
	}
	return err
}

// enforceLimit trunca o log quando passa do limite.
func (s *Service) enforceLimit() {
	if info, err := os.Stat(s.logPath()); err == nil && info.Size() > maxLogBytes {
		if err := os.Truncate(s.logPath(), 0); err != nil {
			log.Printf("[backend] log de pedidos HTTP passou de 50 MB e nao foi truncado: %v", err)
		}
	}
}

// RunSizeLimit aplica o limite mesmo com a pagina fechada.
func (s *Service) RunSizeLimit(ctx context.Context, tick time.Duration) {
	ticker := time.NewTicker(tick)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			s.enforceLimit()
		}
	}
}
