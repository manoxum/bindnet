package exposure

import (
	"fmt"

	"bindnet/backend/internal/platform/config"
)

// AuthorizeLocation e o bloco nginx que pergunta ao backend (emparelhamento,
// ver internal/pairing/authorize.go) se o pedido pode passar: os nomes
// expostos na malha so atendem este computador e Bindnets emparelhados a
// quem o nome foi oferecido. hostVar e a variavel com o nome pedido;
// viaGateway marca pedidos que entraram pelo gateway Pangolin (nunca
// contam como locais).
func AuthorizeLocation(hostVar string, viaGateway bool) string {
	via := ""
	if viaGateway {
		via = "        proxy_set_header X-Bindnet-Via-Gateway 1;\n"
	}
	return fmt.Sprintf(`    location = /_bindnet_authz {
        internal;
        proxy_pass http://10.91.0.1:%s/api/mesh/pairing/authorize;
        proxy_pass_request_body off;
        proxy_set_header Content-Length "";
        proxy_set_header X-Original-Host %s;
        proxy_set_header X-Original-IP $remote_addr;
        proxy_set_header X-Bindnet-Pairing $http_x_bindnet_pairing;
%s    }
`, config.Getenv("BACKEND_PORT", "8090"), hostVar, via)
}

// authorizeDirectives entram no location protegido: consulta e nao deixa o
// token seguir para o servico.
const authorizeDirectives = "        auth_request /_bindnet_authz;\n        proxy_set_header X-Bindnet-Pairing \"\";\n"
