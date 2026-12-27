// Package captiveportal implementa o redirecionamento automatico do
// portal cativo para dispositivos bloqueados por falta de credito -
// usado SO pelo fluxo de credito (ver hotspot_credit_recharge.go no
// backend), nunca pelo bloqueio manual do admin (blocklist
// mode="traffic" continua sem portal cativo - um dispositivo banido
// pelo admin nao deve ser incentivado a "resgatar um voucher" para
// voltar). Reaproveita o mesmo chain/idioma do pacote trafficblock, so
// que na tabela nat/PREROUTING (avaliada ANTES do filter/FORWARD onde
// vive o DROP existente) - a requisicao HTTP do dispositivo bloqueado e
// desviada para um responder local minimo que sempre devolve um
// redirect 302 para a pagina de autoatendimento, antes mesmo do DROP
// ser avaliado. So intercepta a porta 80 (HTTPS nao da pra redirecionar
// sem quebrar o certificado - limitacao universal de qualquer portal
// cativo; a sondagem de deteccao do proprio SO do dispositivo usa HTTP
// simples, entao isso nao compromete a deteccao automatica).
package captiveportal

import (
	"log"
	"net/http"
	"strconv"
	"sync"
)

const captivePortalRedirectPort = 8880

var (
	captivePortalMu  sync.RWMutex
	captivePortalURL = ""
)

func setCaptivePortalURL(url string) {
	captivePortalMu.Lock()
	defer captivePortalMu.Unlock()
	captivePortalURL = url
}

func getCaptivePortalURL() string {
	captivePortalMu.RLock()
	defer captivePortalMu.RUnlock()
	return captivePortalURL
}

// StartResponder sobe um servidor HTTP minimo que a regra
// REDIRECT acima desvia o trafego de dispositivos bloqueados para ca -
// responde QUALQUER requisicao com um redirect para a pagina de
// autoatendimento. Escuta em todas as interfaces (0.0.0.0): o alvo
// REDIRECT do iptables e o endereco primario da interface que recebeu
// o pacote (o IP do gateway do hotspot), nunca 127.0.0.1. Chamado uma
// vez no boot do controller (main.go); inofensivo quando o hotspot
// esta parado, ja que nada e redirecionado pra ele nesse caso.
func StartResponder() {
	go func() {
		mux := http.NewServeMux()
		mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
			url := getCaptivePortalURL()
			if url == "" {
				http.Error(w, "portal indisponivel", http.StatusServiceUnavailable)
				return
			}
			http.Redirect(w, r, url, http.StatusFound)
		})
		addr := "0.0.0.0:" + strconv.Itoa(captivePortalRedirectPort)
		if err := http.ListenAndServe(addr, mux); err != nil {
			log.Printf("[worker] responder do portal cativo encerrou: %v", err)
		}
	}()
}
