package domains

import (
	"context"
	"fmt"

	"bindnet/backend/internal/pangolin/api"
	"bindnet/backend/internal/pangolin/publication"
)

func ValidateDomain(ctx context.Context, c *api.Client, input publication.ResourceRequest) error {
	if input.Mode != "http" {
		return nil
	}
	domains, err := c.Domains(ctx)
	if err != nil {
		return err
	}
	for _, domain := range domains {
		if domain.DomainID != input.DomainID {
			continue
		}
		if domain.Type == "cname" && input.Subdomain != "" {
			return fmt.Errorf("domínios CNAME não aceitam subdomínio")
		}
		return nil
	}
	if input.Subdomain != "" {
		options, err := domainOptions(ctx, c, input.Subdomain)
		if err != nil {
			return err
		}
		for _, option := range options.Options {
			if option.DomainID == input.DomainID {
				return nil
			}
		}
		return fmt.Errorf("o domínio gratuito selecionado não está disponível; consulte as opções novamente")
	}
	return fmt.Errorf("domínio não encontrado nesta organização; selecione um domínio próprio ou uma opção gratuita disponível")
}
