// Package backup exporta e restaura a configuracao do Bindnet (tabelas de
// configuracao, segredos e saldos - nunca telemetria nem historico) num
// ficheiro cifrado com uma frase-passe, e envia copias agendadas para o
// disco local, WebDAV e/ou Google Drive.
package backup

// table e uma tabela incluida na copia. where filtra linhas (vazio = todas).
type table struct {
	name  string
	where string
}

// tables esta na ordem pai -> filho (restauro insere nesta ordem; as 3 FKs
// do schema sao pangolin_account_* -> pangolin_accounts e
// hotspot_vouchers -> hotspot_voucher_batches). Ficam de fora, de
// proposito: trafego, historicos, sessoes, consultas DNS, eventos do
// monitor, consumo diario, simulacoes de rede, peers descobertos,
// ligacoes IP->plano (republicadas a cada 15 s) e ficheiros partilhados
// (os metadados nao servem sem os ficheiros em disco). backup_config tambem
// fica de fora: restaurar nao mexe nos destinos nem na frase-passe atuais.
var tables = []table{
	{name: "ca"},
	{name: "certificates"},
	{name: "local_dns_tlds"},
	{name: "local_dns_records"},
	{name: "discover_routes"},
	{name: "discover_node_identity"},
	{name: "discover_configured_peers"},
	{name: "panel_config"},
	{name: "dns_config"},
	{name: "hotspot_config"},
	{name: "hotspot_blocked_devices"},
	{name: "hotspot_device_info"},
	{name: "hotspot_global_limits"},
	{name: "hotspot_device_limits"},
	{name: "hotspot_device_credit"},
	{name: "hotspot_device_time"},
	{name: "hotspot_profiles"},
	{name: "hotspot_content_plans"},
	{name: "hotspot_content_rules"},
	{name: "hotspot_content_categories"},
	// Dominios de categorias sincronizadas por URL voltam pelo sync; so
	// as categorias manuais/semeadas precisam dos dominios na copia.
	{name: "hotspot_content_category_domains", where: "category_slug IN (SELECT slug FROM hotspot_content_categories WHERE source_urls = '')"},
	{name: "hotspot_content_schedules"},
	{name: "hotspot_comm_rules"},
	{name: "hotspot_voucher_batches"},
	{name: "hotspot_vouchers"},
	{name: "hotspot_messages"},
	{name: "pangolin_config"},
	{name: "pangolin_sites"},
	{name: "pangolin_resources"},
	{name: "pangolin_accounts"},
	{name: "pangolin_account_sites"},
	{name: "pangolin_account_resources"},
	{name: "integration_tokens"},
	{name: "integration_sites"},
	{name: "mesh_exposures"},
	{name: "mesh_tunnels"},
	{name: "mesh_gateway"},
	{name: "mesh_pairings"},
	{name: "mesh_mobile_vpn"}, // refere mesh_pairings: tem de ser limpa com ela
	{name: "mesh_remote_control"},
	{name: "mesh_access_password"}, // antes de mesh_remote_password, que a refere
	{name: "mesh_remote_password"},
	{name: "mesh_external_display"},
	{name: "phone_mesh_visibility"},
	{name: "app_integrations"},
	{name: "vpn_settings"},
	{name: "hotspot_device_vpn"},
	{name: "vpn_dynamic_profiles"},
	{name: "snx_settings"},
	{name: "snx_access"},
	{name: "dns_global_filter"},
	{name: "dns_query_log_config"},
	{name: "notify_config"},
	{name: "monitor_targets"},
}

// postRestore corre no fim do restauro, na mesma transacao: as categorias
// sincronizadas ficam sem dominios ate ao proximo sync, que se forca aqui.
var postRestore = []string{
	`UPDATE hotspot_content_categories SET last_synced_at = NULL WHERE source_urls <> ''`,
}
