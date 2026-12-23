package vpn

import (
	"bindnet/backend/internal/vpn/jantit"
	"context"
	"fmt"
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
	err := r.egress.Call(ctx, "POST", "/vpn/profiles", map[string]string{
		"name": name, "profile": profile.Raw, "username": session.Account(), "password": session.Password,
	}, &result)
	if err != nil {
		return nil, err
	}
	if result.Profile["id"] == nil {
		return nil, fmt.Errorf("resposta de importação inválida")
	}
	return result, nil
}
