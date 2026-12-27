package shaping

import (
	"context"
	"net/http"
	"net/url"

	"bindnet/backend/internal/workerapi"
)

type shapingStatsPayload struct {
	DownloadBytes uint64 `json:"downloadBytes"`
	UploadBytes   uint64 `json:"uploadBytes"`
}

// ReadStats le os contadores absolutos do worker - mac
// vazio pede os contadores globais (sem MAC/IP).
func ReadStats(ctx context.Context, worker *workerapi.Client, mac string) (download, upload uint64, err error) {
	path := "/hotspot/shaping/stats"
	if mac != "" {
		path += "?mac=" + url.QueryEscape(mac)
	}
	var stats shapingStatsPayload
	if err := worker.Call(ctx, http.MethodGet, path, nil, &stats); err != nil {
		return 0, 0, err
	}
	return stats.DownloadBytes, stats.UploadBytes, nil
}
