package publication

import (
	"context"
	"sync"
	"time"
)

type Progress struct {
	State      string    `json:"state"`
	Stage      string    `json:"stage"`
	Message    string    `json:"message"`
	StartedAt  time.Time `json:"startedAt"`
	UpdatedAt  time.Time `json:"updatedAt"`
	SiteID     int       `json:"siteId,omitempty"`
	ResourceID int       `json:"resourceId,omitempty"`
}
type Tracker struct {
	mutex    sync.RWMutex
	accounts map[string]Progress
}

func (p *Tracker) Stage(account, stage, message string, siteID, resourceID int) {
	p.mutex.Lock()
	defer p.mutex.Unlock()
	if p.accounts == nil {
		p.accounts = map[string]Progress{}
	}
	value := p.accounts[account]
	if stage == "validating" {
		value = Progress{StartedAt: time.Now()}
	}
	value.State = "running"
	value.Stage = stage
	value.Message = message
	value.UpdatedAt = time.Now()
	if siteID > 0 {
		value.SiteID = siteID
	}
	if resourceID > 0 {
		value.ResourceID = resourceID
	}
	p.accounts[account] = value
}
func (p *Tracker) Finish(account string, err error) {
	p.mutex.Lock()
	defer p.mutex.Unlock()
	value := p.accounts[account]
	value.State = "complete"
	value.Stage = "complete"
	value.Message = "Publicação concluída"
	if err != nil {
		value.State = "failed"
		value.Stage = "failed"
		value.Message = err.Error()
	}
	value.UpdatedAt = time.Now()
	p.accounts[account] = value
}

// Status devolve o progresso da ultima publicacao da conta.
func (p *Tracker) Status(account string) Progress {
	p.mutex.RLock()
	value, ok := p.accounts[account]
	p.mutex.RUnlock()
	if !ok {
		value = Progress{State: "idle", Message: "Nenhuma publicação em andamento neste processo"}
	}
	return value
}

// Chave de contexto permite que as etapas internas atualizem o mesmo progresso.
type ProgressKey struct{}
type ProgressCallback func(string, string, int, int)

func ReportProgress(ctx context.Context, stage, message string, siteID, resourceID int) {
	if fn, ok := ctx.Value(ProgressKey{}).(ProgressCallback); ok {
		fn(stage, message, siteID, resourceID)
	}
}
