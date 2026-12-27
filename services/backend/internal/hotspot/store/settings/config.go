// Package settings guarda a configuracao do hotspot (tabela hotspot_config).
package settings

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strconv"
	"strings"
)

func Get(ctx context.Context, db *sql.DB) (map[string]string, error) {
	config := make(map[string]string, len(hotspotConfigKeys))
	for key, value := range hotspotConfigDefaults {
		config[key] = value
	}

	rows, err := db.QueryContext(ctx, `SELECT key, value FROM hotspot_config`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	allowed := hotspotConfigAllowedSet()
	for rows.Next() {
		var key, value string
		if err := rows.Scan(&key, &value); err != nil {
			return nil, err
		}
		if allowed[key] {
			config[key] = value
		}
	}
	return config, rows.Err()
}

func Save(ctx context.Context, db *sql.DB, values map[string]string) error {
	allowed := hotspotConfigAllowedSet()
	clean := make(map[string]string, len(values))
	for key, value := range values {
		if !allowed[key] {
			return fmt.Errorf("chave '%s' nao pode ser alterada na configuracao do hotspot", key)
		}
		clean[key] = strings.TrimSpace(value)
	}
	if open, ok := clean["WIFI_OPEN"]; ok && open != "true" && open != "false" {
		return errors.New("WIFI_OPEN deve ser 'true' ou 'false'")
	}
	if isolation, ok := clean["CLIENT_ISOLATION"]; ok && isolation != "true" && isolation != "false" {
		return errors.New("CLIENT_ISOLATION deve ser 'true' ou 'false'")
	}
	if mode, ok := clean["WIFI_AP_MODE"]; ok && mode != "auto" && mode != "virtual" {
		return errors.New("WIFI_AP_MODE deve ser 'auto' ou 'virtual'")
	}
	// Vazio e valido (sem ancora); qualquer outra coisa tem que ser um
	// canal numerico - o entrypoint usa esse valor direto como "-c" do
	// create_ap quando a rede ancora nao esta visivel.
	if channel, ok := clean["WIFI_ANCHOR_CHANNEL"]; ok && channel != "" {
		if number, err := strconv.Atoi(channel); err != nil || number <= 0 {
			return errors.New("WIFI_ANCHOR_CHANNEL deve ser um numero de canal ou vazio")
		}
	}
	for _, key := range []string{"FW_WAN_POLICY", "FW_LOCAL_POLICY"} {
		if policy, ok := clean[key]; ok && policy != "allow" && policy != "deny" {
			return errors.New(key + " deve ser 'allow' ou 'deny'")
		}
	}
	// A validacao de tamanho minimo so vale para hotspot com senha - um
	// PATCH que liga WIFI_OPEN e WIFI_PASSWORD (vazio ou nao) na mesma
	// chamada e o fluxo normal do painel, ver useHotspotMutations.ts
	// (o formulario sempre envia o objeto de config inteiro).
	if password, ok := clean["WIFI_PASSWORD"]; ok && clean["WIFI_OPEN"] != "true" && len(password) < 8 {
		return errors.New("WIFI_PASSWORD deve ter ao menos 8 caracteres (requisito WPA2), a menos que o hotspot esteja marcado como livre (WIFI_OPEN)")
	}

	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	for key, value := range clean {
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO hotspot_config (key, value, updated_at)
			VALUES ($1, $2, CURRENT_TIMESTAMP)
			ON CONFLICT (key) DO UPDATE
			SET value = EXCLUDED.value,
			    updated_at = CURRENT_TIMESTAMP
		`, key, value); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func Runtime(ctx context.Context, db *sql.DB) (map[string]string, error) {
	config, err := Get(ctx, db)
	if err != nil {
		return nil, err
	}
	if key := MissingRuntimeKey(config); key != "" {
		return nil, fmt.Errorf("%s nao configurado pelo painel", key)
	}
	return config, nil
}
