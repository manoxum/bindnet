package voucherstore

import (
	"time"
)

type Voucher struct {
	Code          string     `json:"code"`
	BatchID       string     `json:"batchId,omitempty"`
	AmountBytes   int64      `json:"amountBytes"`
	Status        string     `json:"status"`
	Note          string     `json:"note,omitempty"`
	RedeemedByMAC string     `json:"redeemedByMac,omitempty"`
	RedeemedAt    *time.Time `json:"redeemedAt,omitempty"`
	CreatedAt     time.Time  `json:"createdAt"`
}
