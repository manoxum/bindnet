// Package meshmode guarda o modo da malha deste Bindnet: ligada nos dois
// sentidos, so a receber, so a enviar, ou desligada. "Enviar" e oferecer os
// servicos proprios aos Bindnets emparelhados; "receber" e usar os servicos
// que eles oferecem. Os emparelhamentos continuam ativos em qualquer modo
// (estado, canais e chaves sincronizam); so o trafego da malha pára.
package meshmode

// Key e a chave em dns_config (editada pelo painel, vale sem reiniciar).
const Key = "MESH_MODE"

// Mode e o sentido em que a malha deste no esta ligada.
type Mode string

const (
	Both    Mode = "both"
	Receive Mode = "receive"
	Send    Mode = "send"
	Off     Mode = "off"
)

// Parse devolve o modo de um valor guardado; vazio ou desconhecido vale
// "both" (o comportamento de sempre, para quem nunca mexeu nisto).
func Parse(value string) Mode {
	switch Mode(value) {
	case Receive, Send, Off:
		return Mode(value)
	default:
		return Both
	}
}

// Valid informa se value e um dos quatro modos.
func Valid(value string) bool {
	switch Mode(value) {
	case Both, Receive, Send, Off:
		return true
	}
	return false
}

// CanSend: este no oferece os seus servicos aos emparelhados.
func (m Mode) CanSend() bool { return m == Both || m == Send }

// CanReceive: este no usa os servicos oferecidos pelos emparelhados.
func (m Mode) CanReceive() bool { return m == Both || m == Receive }
