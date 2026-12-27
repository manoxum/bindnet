package identify

import (
	"context"
	"encoding/csv"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"strings"
	"sync"
	"time"
)

const defaultOUIDBPath = "/usr/local/share/bindnet/oui.csv"

var (
	localOUIOnce    sync.Once
	localOUIVendors map[string]string
	localOUIErr     error
)

func lookupMACVendor(ctx context.Context, mac string) (string, error) {
	vendor, err := lookupMACVendorRemote(ctx, mac)
	if vendor != "" {
		return vendor, nil
	}
	if localVendor := lookupLocalOUIVendor(mac); localVendor != "" {
		if err != nil {
			log.Printf("[backend] MAC Vendors indisponivel para %s (%v); usando OUI local", mac, err)
		}
		return localVendor, nil
	}
	if err != nil {
		return "", err
	}
	return "", nil
}

func lookupMACVendorRemote(ctx context.Context, mac string) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://api.macvendors.com/"+url.PathEscape(mac), nil)
	if err != nil {
		return "", err
	}
	resp, err := (&http.Client{Timeout: 8 * time.Second}).Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(io.LimitReader(resp.Body, 2048))
	if resp.StatusCode == http.StatusNotFound {
		return "", nil
	}
	if resp.StatusCode >= 300 {
		return "", fmt.Errorf("MAC Vendors retornou %d: %s", resp.StatusCode, strings.TrimSpace(string(body)))
	}
	return strings.TrimSpace(string(body)), nil
}

func lookupLocalOUIVendor(mac string) string {
	prefix := normalizedMACHex(mac)
	if len(prefix) < 6 {
		return ""
	}
	localOUIOnce.Do(func() {
		localOUIVendors, localOUIErr = loadLocalOUIVendors()
		if localOUIErr != nil {
			log.Printf("[backend] base OUI local indisponivel: %v", localOUIErr)
		}
	})
	for _, size := range []int{9, 7, 6} {
		if len(prefix) >= size {
			if vendor := localOUIVendors[prefix[:size]]; vendor != "" {
				return vendor
			}
		}
	}
	for _, size := range []int{9, 7, 6} {
		if len(prefix) >= size {
			if vendor := embeddedOUIFallback[prefix[:size]]; vendor != "" {
				return vendor
			}
		}
	}
	return ""
}

func loadLocalOUIVendors() (map[string]string, error) {
	path := strings.TrimSpace(os.Getenv("BINDNET_OUI_DB_PATH"))
	if path == "" {
		path = defaultOUIDBPath
	}
	file, err := os.Open(path)
	if err != nil {
		return map[string]string{}, err
	}
	defer file.Close()

	reader := csv.NewReader(file)
	reader.FieldsPerRecord = -1
	records, err := reader.ReadAll()
	if err != nil {
		return map[string]string{}, err
	}

	vendors := map[string]string{}
	for index, record := range records {
		if index == 0 || len(record) < 3 {
			continue
		}
		prefix := strings.ToUpper(strings.TrimSpace(record[1]))
		vendor := strings.TrimSpace(record[2])
		if prefix != "" && vendor != "" && !strings.EqualFold(vendor, "PRIVATE") {
			vendors[prefix] = vendor
		}
	}
	return vendors, nil
}

func normalizedMACHex(mac string) string {
	var builder strings.Builder
	for _, r := range mac {
		switch {
		case r >= '0' && r <= '9':
			builder.WriteRune(r)
		case r >= 'a' && r <= 'f':
			builder.WriteRune(r - 'a' + 'A')
		case r >= 'A' && r <= 'F':
			builder.WriteRune(r)
		}
	}
	return builder.String()
}
