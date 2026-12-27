package devices

import (
	"bindnet/backend/internal/hotspot/store/devicestore"
)

type hotspotClientResponse struct {
	MAC         string                  `json:"mac"`
	IP          string                  `json:"ip"`
	Hostname    string                  `json:"hostname"`
	Vendor      string                  `json:"vendor,omitempty"`
	DeviceName  string                  `json:"deviceName,omitempty"`
	OSName      string                  `json:"osName,omitempty"`
	Confidence  int                     `json:"confidence,omitempty"`
	Alias       string                  `json:"alias,omitempty"`
	Blocked     bool                    `json:"blocked"`
	BlockReason devicestore.BlockReason `json:"blockReason,omitempty"`
	ProfileID   string                  `json:"profileId,omitempty"`
	ProfileName string                  `json:"profileName,omitempty"`
	SignalDBM   *int                    `json:"signalDbm,omitempty"`
}

func infoToClientFields(mac string, info devicestore.DeviceInfo, reason devicestore.BlockReason) hotspotClientResponse {
	client := hotspotClientResponse{MAC: mac, Blocked: reason != devicestore.BlockReasonNone, BlockReason: reason}
	if info.Vendor.Valid {
		client.Vendor = info.Vendor.String
	}
	if info.DeviceName.Valid {
		client.DeviceName = info.DeviceName.String
	}
	if info.OSName.Valid {
		client.OSName = info.OSName.String
	}
	if info.Confidence.Valid {
		client.Confidence = int(info.Confidence.Int64)
	}
	if info.Alias.Valid {
		client.Alias = info.Alias.String
	}
	return client
}
