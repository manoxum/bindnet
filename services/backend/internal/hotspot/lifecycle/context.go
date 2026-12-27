package lifecycle

import (
	"context"
	"time"
)

// detachedHotspotContext e o contexto das acoes de ciclo de vida do
// hotspot (start/stop/apply/recover-wifi), no lugar de r.Context().
//
// Motivo: essas acoes derrubam a rede de quem as pediu. O painel e
// operado tambem do celular conectado PELO PROPRIO hotspot, entao
// parar/reiniciar o AP mata o socket do pedido no meio, o Go cancela
// r.Context(), e tudo que viesse depois (gravar a intencao, devolver a
// placa ao NetworkManager, desmontar chains) falhava com "context
// canceled" - deixando estado pela metade justamente no caminho em que
// ninguem esta olhando. O prazo generoso cobre o pior caso de
// stop_service em services/worker/hotspot/entrypoint.sh (30s de espera
// pelo SIGTERM + force_stop_create_ap) com folga, ver slowTimeout em
// internal/workerapi/client.go.
func detachedHotspotContext() (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.Background(), 2*time.Minute)
}
