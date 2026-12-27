// Package devicestore guarda o que se sabe de cada dispositivo (identidade, vistos, motivo de bloqueio).
package devicestore

import (
	"database/sql"
)

type DeviceInfo struct {
	MACAddress string
	Vendor     sql.NullString
	DeviceName sql.NullString
	OSName     sql.NullString
	Confidence sql.NullInt64
	Alias      sql.NullString
}

type KnownDevice struct {
	MACAddress  string
	Vendor      sql.NullString
	DeviceName  sql.NullString
	OSName      sql.NullString
	Alias       sql.NullString
	FirstSeenAt sql.NullTime
	LastSeenAt  sql.NullTime
}
