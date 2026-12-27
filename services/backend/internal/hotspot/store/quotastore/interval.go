package quotastore

// periodInterval mapeia quota_period para um literal de intervalo
// Postgres fixo (whitelist, nunca interpola texto arbitrario do
// usuario) usado para calcular o proximo period_end.
func periodInterval(period string) string {
	switch period {
	case "weekly":
		return "7 days"
	case "monthly":
		return "30 days"
	default:
		return "1 day"
	}
}
