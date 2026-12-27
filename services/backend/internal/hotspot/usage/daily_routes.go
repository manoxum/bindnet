package usage

import (
	"database/sql"
	"net/http"
	"strconv"
	"time"

	"bindnet/backend/internal/auth"
	"bindnet/backend/internal/hotspot/respond"
)

type dailyTotal struct {
	Day           string `json:"day"`
	DownloadBytes int64  `json:"downloadBytes"`
	UploadBytes   int64  `json:"uploadBytes"`
}

type deviceUsageTotal struct {
	MAC           string `json:"mac"`
	Name          string `json:"name"`
	DownloadBytes int64  `json:"downloadBytes"`
	UploadBytes   int64  `json:"uploadBytes"`
}

type usageSummary struct {
	Days       []dailyTotal       `json:"days"`
	TopDevices []deviceUsageTotal `json:"topDevices"`
}

// RegisterDailyRoutes expoe o consumo diario (total por dia e
// dispositivos que mais consumiram no periodo). ?mac= restringe a um
// dispositivo; ?days= vai de 1 a 90 (padrao 30).
func RegisterDailyRoutes(mux *http.ServeMux, admin *auth.Administrator, db *sql.DB) {
	mux.HandleFunc("GET /api/hotspot/usage/daily", auth.RequireSession(admin, func(w http.ResponseWriter, r *http.Request) {
		days := 30
		if v, err := strconv.Atoi(r.URL.Query().Get("days")); err == nil && v >= 1 && v <= 90 {
			days = v
		}
		mac := r.URL.Query().Get("mac")
		since := time.Now().AddDate(0, 0, -(days - 1)).Format("2006-01-02")
		summary, err := loadUsageSummary(db, since, mac)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		respond.JSON(w, summary)
	}))
}

func loadUsageSummary(db *sql.DB, since, mac string) (usageSummary, error) {
	summary := usageSummary{Days: []dailyTotal{}, TopDevices: []deviceUsageTotal{}}
	rows, err := db.Query(`
		SELECT to_char(day, 'YYYY-MM-DD'), sum(download_bytes), sum(upload_bytes)
		FROM hotspot_device_daily_usage
		WHERE day >= $1::date AND ($2 = '' OR mac = $2)
		GROUP BY day ORDER BY day`, since, mac)
	if err != nil {
		return summary, err
	}
	for rows.Next() {
		var d dailyTotal
		if err := rows.Scan(&d.Day, &d.DownloadBytes, &d.UploadBytes); err != nil {
			rows.Close()
			return summary, err
		}
		summary.Days = append(summary.Days, d)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return summary, err
	}

	rows, err = db.Query(`
		SELECT u.mac, coalesce(nullif(i.alias, ''), nullif(i.device_name, ''), nullif(i.vendor, ''), ''),
			sum(u.download_bytes), sum(u.upload_bytes)
		FROM hotspot_device_daily_usage u
		LEFT JOIN hotspot_device_info i ON i.mac_address = u.mac
		WHERE u.day >= $1::date AND ($2 = '' OR u.mac = $2)
		GROUP BY u.mac, i.alias, i.device_name, i.vendor
		ORDER BY sum(u.download_bytes + u.upload_bytes) DESC LIMIT 10`, since, mac)
	if err != nil {
		return summary, err
	}
	defer rows.Close()
	for rows.Next() {
		var d deviceUsageTotal
		if err := rows.Scan(&d.MAC, &d.Name, &d.DownloadBytes, &d.UploadBytes); err != nil {
			return summary, err
		}
		summary.TopDevices = append(summary.TopDevices, d)
	}
	return summary, rows.Err()
}
