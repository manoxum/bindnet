package bandwidth

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os/exec"
	"strconv"
	"strings"
)

type shapingStatsResponse struct {
	DownloadBytes uint64 `json:"downloadBytes"`
	UploadBytes   uint64 `json:"uploadBytes"`
}

// handleShapingStats devolve os contadores absolutos (nao a taxa) do
// dispositivo (?mac=) ou do total global (?mac= ausente) - o backend
// calcula bps comparando duas leituras sucessivas.
func handleShapingStats(w http.ResponseWriter, r *http.Request) {
	mac := strings.TrimSpace(r.URL.Query().Get("mac"))
	var download, upload uint64
	var err error
	if mac == "" {
		download, upload, err = readGlobalCounters()
	} else {
		download, upload, err = readCounters(mac)
	}
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(shapingStatsResponse{DownloadBytes: download, UploadBytes: upload})
}

// readCounters le os bytes acumulados nas regras de marca do
// dispositivo, buscando pelos comentarios dedicados - nao depende de
// nenhuma classe tc existir, funciona so com as regras de iptables.
func readCounters(mac string) (downloadBytes, uploadBytes uint64, err error) {
	return readCommentCounters("bn-down-"+mac, "bn-up-"+mac)
}

func readGlobalCounters() (downloadBytes, uploadBytes uint64, err error) {
	return readCommentCounters("bn-global-down", "bn-global-up")
}

func readCommentCounters(downComment, upComment string) (downloadBytes, uploadBytes uint64, err error) {
	output, err := exec.Command("iptables", "-w", "-t", "mangle", "-L", shapingChain, "-v", "-x", "-n").CombinedOutput()
	if err != nil {
		return 0, 0, fmt.Errorf("iptables -L %s: %s: %w", shapingChain, strings.TrimSpace(string(output)), err)
	}
	for _, line := range strings.Split(string(output), "\n") {
		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}
		bytes, parseErr := strconv.ParseUint(fields[1], 10, 64)
		if parseErr != nil {
			continue
		}
		switch {
		case strings.Contains(line, "/* "+downComment+" */"):
			downloadBytes = bytes
		case strings.Contains(line, "/* "+upComment+" */"):
			uploadBytes = bytes
		}
	}
	return downloadBytes, uploadBytes, nil
}
