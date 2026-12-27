// Package identify deduz o fabricante e o tipo de um dispositivo.
package identify

import (
	"context"
	"database/sql"
	"fmt"
	"net/http"
	"net/url"

	"bindnet/backend/internal/hotspot/store/devicestore"
	"bindnet/backend/internal/workerapi"
)

type hotspotFingerprintResponse struct {
	DHCPFingerprint string `json:"dhcpFingerprint,omitempty"`
	DHCPVendor      string `json:"dhcpVendor,omitempty"`
}

func Client(ctx context.Context, db *sql.DB, worker *workerapi.Client, mac, hostname string) (devicestore.DeviceInfo, error) {
	if cached, found, err := devicestore.DeviceInfoByMAC(db, mac); err != nil {
		return devicestore.DeviceInfo{}, err
	} else if found {
		return cached, nil
	}

	var fingerprint hotspotFingerprintResponse
	if err := worker.Call(ctx, http.MethodGet, "/hotspot/fingerprint?mac="+url.QueryEscape(mac), nil, &fingerprint); err != nil {
		return devicestore.DeviceInfo{}, err
	}

	vendor, vendorErr := lookupMACVendor(ctx, mac)
	profile := inferHotspotDeviceProfile(vendor, hostname, fingerprint)
	info := devicestore.DeviceInfo{
		MACAddress: mac,
		Vendor:     sql.NullString{String: vendor, Valid: vendor != ""},
		DeviceName: sql.NullString{String: profile.DeviceName, Valid: profile.DeviceName != ""},
		OSName:     sql.NullString{String: profile.OSName, Valid: profile.OSName != ""},
		Confidence: sql.NullInt64{Int64: int64(profile.Confidence), Valid: profile.Confidence > 0},
	}
	if !devicestore.DeviceInfoHasData(info) {
		if vendorErr != nil {
			return devicestore.DeviceInfo{}, vendorErr
		}
		return devicestore.DeviceInfo{}, fmt.Errorf("nao foi possivel identificar o fabricante localmente para %s", mac)
	}
	if err := devicestore.UpsertDeviceInfo(db, info); err != nil {
		return devicestore.DeviceInfo{}, err
	}
	return info, nil
}
