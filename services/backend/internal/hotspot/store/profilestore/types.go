// Package profilestore guarda os perfis e resolve o perfil e os limites efetivos de um dispositivo.
package profilestore

import (
	"bindnet/backend/internal/hotspot/store/limitstore"
)

// DefaultProfileID e o id fixo do perfil "Padrao" semeado pela migration -
// todo dispositivo sem vinculo explicito cai nele.
const DefaultProfileID = "00000000-0000-0000-0000-000000000001"

type Profile struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	IsDefault bool   `json:"isDefault"`
	limitstore.Limits
	CreditRechargeAmountBytes *int64  `json:"creditRechargeAmountBytes"`
	CreditRechargePeriod      *string `json:"creditRechargePeriod"`
	CreditPlafondBytes        *int64  `json:"creditPlafondBytes"`
	limitstore.TimePolicy
	// Com o isolamento de clientes ligado (chave CLIENT_ISOLATION em
	// hotspot_config), decide se os clientes deste perfil comunicam
	// entre si - ver firewall/policy/pairs.go.
	AllowInternalCommunication bool `json:"allowInternalCommunication"`
}

type ProfileRequest struct {
	Name string `json:"name"`
	limitstore.Limits
	CreditRechargeAmountBytes *int64  `json:"creditRechargeAmountBytes"`
	CreditRechargePeriod      *string `json:"creditRechargePeriod"`
	CreditPlafondBytes        *int64  `json:"creditPlafondBytes"`
	limitstore.TimePolicy
	AllowInternalCommunication bool `json:"allowInternalCommunication"`
}
