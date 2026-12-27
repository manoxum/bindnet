package profiles

import (
	"bindnet/backend/internal/hotspot/store/limitstore"
	"bindnet/backend/internal/hotspot/store/profilestore"
)

func isValidRechargePeriod(period string) bool {
	return period == "daily" || period == "weekly" || period == "monthly"
}

// validProfileTimePolicy valida os campos time_* de um profilestore.ProfileRequest
// (modo e periodo de recarga) antes de gravar - o banco tem CHECK, mas
// vale devolver 400 claro em vez de 500. Campos nil/vazios sao aceitos
// (perfil sem politica de tempo).
func validProfileTimePolicy(req profilestore.ProfileRequest) bool {
	if req.TimeMode != nil && !limitstore.IsValidTimeMode(*req.TimeMode) {
		return false
	}
	if req.TimeRechargePeriod != nil && *req.TimeRechargePeriod != "" && !isValidRechargePeriod(*req.TimeRechargePeriod) {
		return false
	}
	return true
}
