package limitstore

import (
	"time"
)

// TimeMode e o modo da limitacao por tempo (LimitTypeTime).
type TimeMode = string

const (
	TimeModeBudget   TimeMode = "budget"
	TimeModeDeadline TimeMode = "deadline"
)

func IsValidTimeMode(m TimeMode) bool {
	return m == TimeModeBudget || m == TimeModeDeadline
}

// TimePolicy e o subconjunto de politica do tipo 'time' que um perfil
// carrega (espelha as colunas time_* / a politica de credito). Vive
// embutido em Profile/profilestore.ProfileRequest e e lido por
// timelimit.SyncFromProfile quando o device herda o tipo do perfil.
type TimePolicy struct {
	TimeMode            *TimeMode  `json:"timeMode"`
	TimeRechargeSeconds *int64     `json:"timeRechargeSeconds"`
	TimeRechargePeriod  *string    `json:"timeRechargePeriod"`
	TimePlafondSeconds  *int64     `json:"timePlafondSeconds"`
	TimeDeadlineAt      *time.Time `json:"timeDeadlineAt"`
}
