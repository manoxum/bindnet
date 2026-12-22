package apps

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
	"time"
)

// Integrate executa a integracao completa (idempotente: repetir refaz o
// site, renova o token e volta a entregá-lo). Se outro site ja serve o
// dominio, devolve *ConflictError; com replace, desativa esses sites (ficam
// guardados e voltam quando a integracao e removida) e segue.
func (s *Service) Integrate(ctx context.Context, appID string, replace bool) (View, error) {
	entry, ok := catalogEntry(appID)
	if !ok {
		return View{}, ErrNotFound
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	scanned, err := s.scan(ctx)
	if err != nil {
		return View{}, fmt.Errorf("varrimento das aplicações: %w", err)
	}
	instance, ok := pickInstance(scanned, appID)
	if !ok {
		return View{}, fmt.Errorf("%w: %s não tem deploy ligado à rede wnet", ErrInvalid, entry.Name)
	}
	if !instance.Running {
		return View{}, fmt.Errorf("%w: o container %s está parado", ErrInvalid, instance.Container)
	}
	zone, err := s.primaryZone(ctx)
	if err != nil {
		return View{}, err
	}
	subdomain := instance.Subdomain
	if subdomain == "" {
		subdomain = entry.Subdomain
	}
	domain := subdomain + "." + zone
	conflicts, err := s.conflictingSites(domain, appID)
	if err != nil {
		return View{}, err
	}
	if len(conflicts) > 0 && !replace {
		return View{}, &ConflictError{Domain: domain, Sites: conflicts}
	}
	records, err := s.records(ctx)
	if err != nil {
		return View{}, err
	}
	previous := records[appID]
	replaced, err := s.replaceSites(ctx, conflicts)
	if err != nil {
		return View{}, err
	}
	if err := s.publish(ctx, appID, domain, instance); err != nil {
		_ = s.restoreSites(ctx, replaced)
		return View{}, err
	}

	r := record{AppID: appID, Container: instance.Container, Domain: domain, TokenID: previous.TokenID, Status: StatusIntegrated,
		ReplacedSites: mergeNames(previous.ReplacedSites, replaced)}
	if entry.UsesToken && instance.Pair != "" {
		tokenID, token, err := s.issueToken(ctx, entry.Name+" (integração automática)")
		if err != nil {
			return View{}, fmt.Errorf("token de integração: %w", err)
		}
		if err := s.pair(ctx, domain, instance.Pair, token); err != nil {
			_ = s.revoke(ctx, tokenID)
			r.Status, r.LastError = StatusPairFailed, err.Error()
			log.Printf("[backend] entrega do token a %s falhou: %v", appID, err)
		} else {
			if previous.TokenID != "" && previous.TokenID != tokenID {
				_ = s.revoke(ctx, previous.TokenID)
			}
			r.TokenID = tokenID
		}
	}
	if err := s.save(ctx, r); err != nil {
		return View{}, err
	}
	views, err := s.List(ctx)
	if err != nil {
		return View{}, err
	}
	for _, view := range views {
		if view.ID == appID {
			return view, nil
		}
	}
	return View{}, ErrNotFound
}

// publish emite o certificado e grava/ativa o site da aplicacao.
func (s *Service) publish(ctx context.Context, appID, domain string, instance Scanned) error {
	if err := s.ensureCert(domain, []string{domain}); err != nil {
		return fmt.Errorf("certificado de %s: %w", domain, err)
	}
	if err := s.sites.Save(ctx, domain, siteContent(appID, domain, instance.Container, instance.Port), true); err != nil {
		return fmt.Errorf("site de %s: %w", domain, err)
	}
	log.Printf("[backend] aplicação %s publicada em https://%s -> %s:%s", appID, domain, instance.Container, instance.Port)
	return nil
}

// pair entrega o token a aplicacao pelo dominio novo (valida o site
// inteiro: DNS do nginx, certificado da CA e proxy ate ao container).
func (s *Service) pair(ctx context.Context, domain, path, token string) error {
	body, _ := json.Marshal(map[string]string{"url": AdminURL, "token": token, "caPem": s.caPEM, "domain": domain})
	var lastErr error
	// O nginx acabou de recarregar e a aplicacao pode ainda estar a subir.
	for attempt := 0; attempt < 5; attempt++ {
		if attempt > 0 {
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(time.Duration(attempt) * 2 * time.Second):
			}
		}
		request, err := http.NewRequestWithContext(ctx, http.MethodPost, "https://"+domain+path, bytes.NewReader(body))
		if err != nil {
			return err
		}
		request.Header.Set("Content-Type", "application/json")
		response, err := s.client.Do(request)
		if err != nil {
			lastErr = err
			continue
		}
		message, _ := io.ReadAll(io.LimitReader(response.Body, 4096))
		response.Body.Close()
		if response.StatusCode < 300 {
			return nil
		}
		lastErr = fmt.Errorf("%s respondeu %d: %s", domain, response.StatusCode, strings.TrimSpace(string(message)))
		if response.StatusCode < 500 && response.StatusCode != http.StatusTooManyRequests {
			return lastErr
		}
	}
	return lastErr
}
