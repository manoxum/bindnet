package quota

import (
	"database/sql"
	"time"

	"bindnet/backend/internal/hotspot/store/limitstore"
	"bindnet/backend/internal/hotspot/store/quotastore"
)

type PeriodResponse struct {
	PeriodType    string              `json:"periodType"`
	QuotaBytes    int64               `json:"quotaBytes"`
	QuotaUnit     limitstore.RateUnit `json:"quotaUnit"`
	DownloadBytes int64               `json:"downloadBytes"`
	UploadBytes   int64               `json:"uploadBytes"`
	PeriodStart   string              `json:"periodStart"`
	PeriodEnd     string              `json:"periodEnd"`
	Blocked       bool                `json:"blocked"`
}

// ListPeriods devolve so os periodos efetivamente
// configurados (via limits.limitstore.LimitType/limits.*QuotaBytes) - usada pelo
// GET admin (quota/routes.go) e pelo portal de autoatendimento
// (portal/routes.go).
func ListPeriods(db *sql.DB, mac string, limits limitstore.Limits) ([]PeriodResponse, error) {
	configured := quotastore.ConfiguredQuotaPeriods(limits)
	response := make([]PeriodResponse, 0, len(configured))
	for _, p := range configured {
		usage, err := quotastore.EnsureDeviceQuotaPeriodRow(db, mac, p.Type)
		if err != nil {
			return nil, err
		}
		response = append(response, PeriodResponse{
			PeriodType:    p.Type,
			QuotaBytes:    *p.Quota,
			QuotaUnit:     p.Unit,
			DownloadBytes: usage.DownloadBytes,
			UploadBytes:   usage.UploadBytes,
			PeriodStart:   usage.PeriodStart.Format(time.RFC3339),
			PeriodEnd:     usage.PeriodEnd.Format(time.RFC3339),
			Blocked:       usage.Blocked,
		})
	}
	return response, nil
}
