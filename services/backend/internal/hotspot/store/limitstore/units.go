package limitstore

// NormalizeDeviceLimitUnits preenche "mbit"/"gbyte" nas unidades que
// vierem vazias no corpo do PATCH (frontend antigo, ou campo omitido) -
// garante que nunca violamos o CHECK de unidade nem gravamos "" no
// Postgres.
func NormalizeDeviceLimitUnits(limits Limits) Limits {
	if limits.DownloadRateUnit == "" {
		limits.DownloadRateUnit = rateUnitMbit
	}
	if limits.UploadRateUnit == "" {
		limits.UploadRateUnit = rateUnitMbit
	}
	if limits.LimitType == "" {
		limits.LimitType = LimitTypeUnlimited
	}
	// Cota e uma quantidade de dados, nao uma taxa - "gbyte" (nao
	// "mbit") e o default sensato quando vier vazio.
	if limits.DailyQuotaUnit == "" {
		limits.DailyQuotaUnit = rateUnitGbyte
	}
	if limits.WeeklyQuotaUnit == "" {
		limits.WeeklyQuotaUnit = rateUnitGbyte
	}
	if limits.MonthlyQuotaUnit == "" {
		limits.MonthlyQuotaUnit = rateUnitGbyte
	}
	return limits
}

// RateUnit e a unidade de uma taxa configurada pelo admin: bits/s
// (Kb/Mb/Gb na UI, "kbit"/"mbit"/"gbit" no valor - mesmo sufixo que tc
// usa) ou bytes/s (KB/MB/GB na UI, "kbyte"/"mbyte"/"gbyte" no valor -
// o worker traduz para os sufixos tc kbps/mbps/gbps). Ver rate() em
// services/worker/controller/shaping_tc.go. Compartilhado entre limite
// de dispositivo (profiles/device_limit_routes.go) e perfil (profiles/routes.go).
type RateUnit = string

const (
	rateUnitKbit  RateUnit = "kbit"
	rateUnitMbit  RateUnit = "mbit"
	rateUnitGbit  RateUnit = "gbit"
	rateUnitKbyte RateUnit = "kbyte"
	rateUnitMbyte RateUnit = "mbyte"
	rateUnitGbyte RateUnit = "gbyte"
)
