package remotecontrol

// Kind e o tipo de sessao: cada uma tem pedido, validade e fim proprios sobre o
// mesmo emparelhamento, e usa a mesma conversa entre os nos.
type Kind struct {
	table string
	// peer e o sufixo da rota entre nos; api o da rota do painel. Um Bindnet
	// antigo responde 404 ao que nao conhece, sem o confundir com outra sessao.
	peer, api, label string
}

var (
	// Control: rato e teclado (e, com Screen, ver o ecra).
	Control = Kind{"mesh_remote_control", "control", "remote-control", "controle remoto"}
	// Display: um no mostra uma extensao do ecra do outro, sem o controlar.
	Display = Kind{"mesh_external_display", "display", "external-display", "ecrã externo"}
)

// adjust deixa nos termos so o que o tipo usa.
func (k Kind) adjust(t Terms) Terms {
	if k == Display {
		t.Screen = true
	}
	return t
}

func (k Kind) title(prefix string) string {
	icon := "🖱️ "
	if k == Display {
		icon = "🖥️ "
	}
	return icon + prefix + k.label
}

// wish descreve o pedido do ponto de vista de quem o recebe.
func (k Kind) wish(mode string) string {
	texts := map[string]string{
		ModeReceive: "quer controlar o rato e o teclado deste computador",
		ModeSend:    "oferece-lhe o controle do rato e do teclado dele",
		ModeBoth:    "quer partilhar o rato e o teclado nos dois sentidos",
	}
	if k == Display {
		texts = map[string]string{
			ModeReceive: "quer usar este computador como ecrã externo",
			ModeSend:    "oferece-se como ecrã externo deste computador",
			ModeBoth:    "quer que cada um possa ser ecrã externo do outro",
		}
	}
	return texts[mode]
}
