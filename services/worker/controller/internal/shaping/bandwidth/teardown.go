package bandwidth

import (
	"encoding/json"
	"net/http"

	"bindnet/worker/internal/shaping/interfaces"
	"bindnet/worker/internal/shaping/iptables"
)

// handleShapingTeardown limpa contagem/shaping por completo, best-effort -
// chamado quando o hotspot para (os qdiscs tambem desaparecem sozinhos
// junto com a interface, isso e so higiene).
func handleShapingTeardown(w http.ResponseWriter, r *http.Request) {
	var req shapingGlobalRequest
	_ = json.NewDecoder(r.Body).Decode(&req)
	flushShapingChain()
	if req.Interface != "" {
		if apIface, uplinkIface, err := interfaces.Resolve(req.Interface); err == nil {
			teardownRootQdisc(apIface)
			teardownRootQdisc(uplinkIface)
		}
	}
	w.WriteHeader(http.StatusNoContent)
}

// removeDeviceMarkRules apaga as duas regras de marca/contagem do
// dispositivo, best-effort (chamado quando o limite/rastreamento de um
// dispositivo e removido).
func removeDeviceMarkRules(mac string) {
	iptables.DeleteByComment("mangle", shapingChain, "bn-up-"+mac)
	iptables.DeleteByComment("mangle", shapingChain, "bn-down-"+mac)
}

// flushShapingChain limpa todas as regras (best-effort, chamado no
// teardown quando o hotspot para).
func flushShapingChain() {
	_ = iptables.Run("-t", "mangle", "-F", shapingChain)
}

// teardownRootQdisc remove a hierarquia HTB inteira de uma interface,
// best-effort (chamado no teardown quando o hotspot para - os qdiscs
// morrem de qualquer forma junto com a interface, isso e so higiene).
func teardownRootQdisc(iface string) {
	_ = runTC("qdisc", "del", "dev", iface, "root")
}
