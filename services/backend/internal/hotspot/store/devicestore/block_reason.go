package devicestore

// BlockReason distingue POR QUE um dispositivo esta bloqueado agora -
// as 3 fontes sao independentes (bloqueio manual do admin, credito
// esgotado, cota esgotada) mas todas acabam chamando o mesmo primitivo
// de bloqueio ao vivo (enforcement.ApplyTrafficBlock) - sem essa distincao aqui
// a listagem so tinha um "blocked" generico, indistinguivel de um
// bloqueio manual. O bloqueio manual em si tem 2 variantes (ver "mode"
// em blocklist/routes.go): "deauth" derruba do Wi-Fi
// (BlockReasonManual) e "traffic" so corta o trafego, dispositivo
// continua associado (BlockReasonManualTraffic) - sem distinguir aqui
// as duas apareciam como o mesmo "Bloqueado" pro admin, mesmo o
// dispositivo continuando conectado no modo "traffic". Prioridade
// quando mais de uma fonte esta ativa ao mesmo tempo: manual > credit >
// quota (a acao explicita do admin e a mais "intencional" das tres,
// prevalece na exibicao).
type BlockReason = string

const (
	BlockReasonNone          BlockReason = ""
	BlockReasonManual        BlockReason = "manual"
	BlockReasonManualTraffic BlockReason = "manual_traffic"
	BlockReasonCredit        BlockReason = "credit"
	BlockReasonQuota         BlockReason = "quota"
)

// DeviceBlockReason resolve a fonte de bloqueio de um MAC entre as
// possiveis, com prioridade manual > credit > quota quando mais de uma
// esta ativa ao mesmo tempo (ver comentario em BlockReason acima).
// manualModes mapeia MAC -> "mode" do bloqueio manual (ver
// blocklist.BlockedSet).
func DeviceBlockReason(mac string, manualModes map[string]string, credit, quota map[string]bool) BlockReason {
	if mode, ok := manualModes[mac]; ok {
		if mode == "traffic" {
			return BlockReasonManualTraffic
		}
		return BlockReasonManual
	}
	if credit[mac] {
		return BlockReasonCredit
	}
	if quota[mac] {
		return BlockReasonQuota
	}
	return BlockReasonNone
}
