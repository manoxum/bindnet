package settings

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
)

// KeyAreas guarda as areas de trabalho ativas do painel (lista separada por
// virgula). Vazio significa "todas": instalacoes anteriores a esta chave
// continuam a ver o painel inteiro ate o operador escolher outra coisa.
const KeyAreas = "PANEL_AREAS"

// KnownAreas e a lista fechada de areas que o painel sabe mostrar/esconder.
// O frontend usa os mesmos IDs em nav-items.ts.
var KnownAreas = []string{"network", "content", "dev", "mesh", "services"}

// Areas devolve as areas ativas; lista vazia = todas ativas.
func Areas(ctx context.Context, db *sql.DB) []string {
	value, err := Get(ctx, db, KeyAreas)
	if err != nil || value == "" {
		return []string{}
	}
	return splitAreas(value)
}

// NormalizeAreas valida e ordena as areas pedidas pelo painel, rejeitando
// qualquer ID desconhecido.
func NormalizeAreas(areas []string) (string, error) {
	selected := map[string]bool{}
	for _, area := range areas {
		area = strings.TrimSpace(area)
		if !isKnownArea(area) {
			return "", fmt.Errorf("area desconhecida: %q", area)
		}
		selected[area] = true
	}
	ordered := make([]string, 0, len(selected))
	for _, area := range KnownAreas {
		if selected[area] {
			ordered = append(ordered, area)
		}
	}
	return strings.Join(ordered, ","), nil
}

func isKnownArea(area string) bool {
	for _, known := range KnownAreas {
		if known == area {
			return true
		}
	}
	return false
}

func splitAreas(value string) []string {
	areas := []string{}
	for _, area := range strings.Split(value, ",") {
		if area = strings.TrimSpace(area); isKnownArea(area) {
			areas = append(areas, area)
		}
	}
	return areas
}
