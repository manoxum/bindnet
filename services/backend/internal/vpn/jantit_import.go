package vpn

import (
	"context"
	"fmt"
	"os"
	"strconv"
	"time"

	"bindnet/backend/internal/vpn/jantit"
)

// O nome inclui o utilizador gerado da sessão. Consultá-lo antes de importar
// recupera uma resposta perdida sem duplicar um perfil já gravado no egress.
func (r *routes) importJantit(ctx context.Context, session *jantit.Session, profile jantit.Profile) (any, error) {
	name := "VPN Jantit · " + session.Server + " · " + session.Username
	var existing struct {
		Profiles []map[string]any `json:"profiles"`
	}
	if err := r.egress.Call(ctx, "GET", "/vpn/profiles", nil, &existing); err != nil {
		return nil, err
	}
	for _, row := range existing.Profiles {
		if row["name"] == name {
			return map[string]any{"profile": row}, nil
		}
	}
	var result struct {
		Profile map[string]any `json:"profile"`
	}
	// A conta gratuita expira: o vpn-egress remove o perfil sozinho nessa altura.
	err := r.egress.Call(ctx, "POST", "/vpn/profiles", map[string]string{
		"name": name, "profile": profile.Raw, "username": session.Account(), "password": session.Password,
		"country": session.Country, "expiresAt": time.Now().Add(accountLifetime()).UTC().Format(time.RFC3339),
	}, &result)
	if err != nil {
		return nil, err
	}
	if result.Profile["id"] == nil {
		return nil, fmt.Errorf("resposta de importação inválida")
	}
	return result, nil
}

// accountLifetime é a validade de uma conta gratuita do Jantit (JANTIT_ACCOUNT_DAYS,
// 7 por omissão); passado esse prazo o perfil é removido automaticamente.
func accountLifetime() time.Duration {
	if days, err := strconv.Atoi(os.Getenv("JANTIT_ACCOUNT_DAYS")); err == nil && days > 0 && days <= 365 {
		return time.Duration(days) * 24 * time.Hour
	}
	return 7 * 24 * time.Hour
}
