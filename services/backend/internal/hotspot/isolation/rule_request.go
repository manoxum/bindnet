package isolation

import (
	"database/sql"
	"encoding/json"
	"net/http"

	"bindnet/backend/internal/hotspot/connected"
	"bindnet/backend/internal/hotspot/store/commstore"
	"bindnet/backend/internal/hotspot/store/profilestore"
)

// normalizeCommRuleRefs valida e normaliza as referencias da regra:
// MAC canonico nas extremidades device, perfil existente nas
// extremidades profile. Devolve mensagem vazia quando valida.
func normalizeCommRuleRefs(db *sql.DB, req *commstore.CommRuleRequest) string {
	if req.SourceKind == commstore.CommEndpointDevice {
		mac, err := connected.NormalizeMAC(req.SourceRef)
		if err != nil {
			return "mac de origem invalido"
		}
		req.SourceRef = mac
	}
	if req.TargetKind == commstore.CommEndpointDevice {
		mac, err := connected.NormalizeMAC(*req.TargetRef)
		if err != nil {
			return "mac de destino invalido"
		}
		req.TargetRef = &mac
	}
	for _, ref := range commRuleProfileRefs(req) {
		if _, found, err := profilestore.GetProfile(db, ref); err != nil {
			return err.Error()
		} else if !found {
			return "perfil nao encontrado: " + ref
		}
	}
	return ""
}

func commRuleProfileRefs(req *commstore.CommRuleRequest) []string {
	refs := []string{}
	if req.SourceKind == commstore.CommEndpointProfile {
		refs = append(refs, req.SourceRef)
	}
	if req.TargetKind == commstore.CommEndpointProfile && req.TargetRef != nil {
		refs = append(refs, *req.TargetRef)
	}
	return refs
}

func decodeCommRuleRequest(w http.ResponseWriter, r *http.Request, db *sql.DB) (commstore.CommRuleRequest, bool) {
	var req commstore.CommRuleRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "corpo invalido", http.StatusBadRequest)
		return req, false
	}
	commstore.NormalizeCommRuleDefaults(&req)
	if err := commstore.ValidateCommRuleShape(req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return req, false
	}
	if message := normalizeCommRuleRefs(db, &req); message != "" {
		http.Error(w, message, http.StatusBadRequest)
		return req, false
	}
	// Revalida apos a normalizacao do MAC: "AA-BB..." e "aa:bb..."
	// viram o mesmo MAC canonico e nao podem formar regra consigo mesmo.
	if err := commstore.ValidateCommRuleShape(req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return req, false
	}
	return req, true
}
