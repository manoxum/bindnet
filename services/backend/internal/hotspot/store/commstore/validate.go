// store/commstore/validate.go reune a normalizacao e validacao
// das regras do firewall (shape/zona/L4) - separado do CRUD em
// store/commstore/rules.go para manter cada arquivo enxuto.
package commstore

import (
	"errors"
)

// NormalizeCommRuleDefaults preenche defaults retrocompativeis (zona
// clients, protocolo any) e zera campos irrelevantes a zona escolhida,
// para o resto da validacao/gravacao raciocinar com valores canonicos.
func NormalizeCommRuleDefaults(req *CommRuleRequest) {
	if req.Zone == "" {
		req.Zone = CommZoneClients
	}
	if req.Protocol == "" {
		req.Protocol = CommProtocolAny
	}
	// Portas so fazem sentido em tcp/udp.
	if req.Protocol != CommProtocolTCP && req.Protocol != CommProtocolUDP {
		req.DstPorts = nil
	}
	// dst_host so existe na zona wan (destino externo); nas outras o
	// destino e implicito (outro cliente ou o gateway).
	if req.Zone != CommZoneWAN {
		req.DstHost = nil
	}
	// Nas zonas wan/local o destino e implicito (internet/gateway) - a
	// ponta de destino nao se aplica.
	if req.Zone == CommZoneWAN || req.Zone == CommZoneLocal {
		req.TargetKind = CommEndpointAny
		req.TargetRef = nil
		req.Direction = CommDirectionTo
	}
}

// ValidateCommRuleShape valida o shape da regra (zona, pontas, L4). A
// existencia do perfil e a normalizacao do MAC ficam no handler (que tem
// acesso ao banco e a connected.NormalizeMAC). Chame NormalizeCommRuleDefaults
// antes - a validacao assume valores ja canonicos.
func ValidateCommRuleShape(req CommRuleRequest) error {
	if req.Zone != CommZoneClients && req.Zone != CommZoneWAN && req.Zone != CommZoneLocal {
		return errors.New("campo 'zone' deve ser 'clients', 'wan' ou 'local'")
	}
	if err := validateCommRuleEndpoints(req); err != nil {
		return err
	}
	if req.Direction != CommDirectionTo && req.Direction != CommDirectionBoth {
		return errors.New("campo 'direction' deve ser 'to' ou 'both'")
	}
	if req.Action != CommActionAllow && req.Action != CommActionDeny {
		return errors.New("campo 'action' deve ser 'allow' ou 'deny'")
	}
	return validateCommRuleL4(req)
}

// validateCommRuleEndpoints valida as pontas conforme a zona: na zona
// 'clients' origem e destino sao pontas concretas; nas zonas 'wan'/
// 'local' o destino e implicito (internet/gateway) e a origem pode ser
// 'any' (todos os clientes).
func validateCommRuleEndpoints(req CommRuleRequest) error {
	if req.Zone == CommZoneClients {
		if req.SourceKind != CommEndpointDevice && req.SourceKind != CommEndpointProfile {
			return errors.New("campo 'sourceKind' deve ser 'device' ou 'profile'")
		}
		if req.SourceRef == "" {
			return errors.New("campo 'sourceRef' obrigatorio")
		}
		switch req.TargetKind {
		case CommEndpointDevice, CommEndpointProfile:
			if req.TargetRef == nil || *req.TargetRef == "" {
				return errors.New("campo 'targetRef' obrigatorio quando 'targetKind' nao e 'any'")
			}
		case CommEndpointAny:
			if req.TargetRef != nil && *req.TargetRef != "" {
				return errors.New("campo 'targetRef' deve ficar vazio quando 'targetKind' e 'any'")
			}
		default:
			return errors.New("campo 'targetKind' deve ser 'device', 'profile' ou 'any'")
		}
		if req.SourceKind == CommEndpointDevice && req.TargetKind == CommEndpointDevice &&
			req.TargetRef != nil && req.SourceRef == *req.TargetRef {
			return errors.New("origem e destino nao podem ser o mesmo dispositivo")
		}
		return nil
	}
	// Zonas wan/local: origem device|profile|any; destino implicito.
	switch req.SourceKind {
	case CommEndpointDevice, CommEndpointProfile:
		if req.SourceRef == "" {
			return errors.New("campo 'sourceRef' obrigatorio")
		}
	case CommEndpointAny:
	default:
		return errors.New("campo 'sourceKind' deve ser 'device', 'profile' ou 'any'")
	}
	return nil
}
