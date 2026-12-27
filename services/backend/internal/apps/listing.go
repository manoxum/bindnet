package apps

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"bindnet/backend/internal/apps/catalog"
)

// Scanned e o que o worker devolve de GET /edge/apps.
type Scanned struct {
	App       string `json:"app"`
	Container string `json:"container"`
	Project   string `json:"project"`
	Service   string `json:"service"`
	Port      string `json:"port"`
	Pair      string `json:"pair"`
	Subdomain string `json:"subdomain"`
	Running   bool   `json:"running"`
	Image     string `json:"image"`
}

// View e a linha mostrada no separador Aplicacoes.
type View struct {
	catalog.Entry
	Status    string `json:"status"`
	Container string `json:"container,omitempty"`
	Project   string `json:"project,omitempty"`
	Running   bool   `json:"running"`
	Domain    string `json:"domain,omitempty"`
	URL       string `json:"url,omitempty"`
	LastError string `json:"lastError,omitempty"`
	// ReplacedSites sao os sites manuais desativados por esta integracao.
	ReplacedSites []string   `json:"replacedSites,omitempty"`
	IntegratedAt  *time.Time `json:"integratedAt,omitempty"`
}

func (s *Service) scan(ctx context.Context) ([]Scanned, error) {
	var scanned []Scanned
	err := s.worker.Call(ctx, http.MethodGet, "/edge/apps", nil, &scanned)
	return scanned, err
}

// pickInstance escolhe o container de uma aplicacao (o em execucao primeiro).
func pickInstance(scanned []Scanned, appID string) (Scanned, bool) {
	var found *Scanned
	for i := range scanned {
		if scanned[i].App != appID {
			continue
		}
		if found == nil || (!found.Running && scanned[i].Running) {
			found = &scanned[i]
		}
	}
	if found == nil {
		return Scanned{}, false
	}
	return *found, true
}

// List cruza catalogo, varrimento e integracoes gravadas.
func (s *Service) List(ctx context.Context) ([]View, error) {
	scanned, err := s.scan(ctx)
	if err != nil {
		return nil, fmt.Errorf("varrimento das aplicações: %w", err)
	}
	records, err := s.records(ctx)
	if err != nil {
		return nil, err
	}
	views := make([]View, 0, len(catalog.All))
	for _, entry := range catalog.All {
		view := View{Entry: entry, Status: StatusNotInstalled}
		if instance, ok := pickInstance(scanned, entry.ID); ok {
			view.Status = StatusAvailable
			view.Container, view.Project, view.Running = instance.Container, instance.Project, instance.Running
		}
		if r, ok := records[entry.ID]; ok {
			view.Status = r.Status
			view.Domain = r.Domain
			view.URL = "https://" + r.Domain
			view.LastError = r.LastError
			view.ReplacedSites = r.ReplacedSites
			updated := r.UpdatedAt
			view.IntegratedAt = &updated
			if view.Container == "" {
				view.Container = r.Container
			}
		}
		views = append(views, view)
	}
	return views, nil
}
