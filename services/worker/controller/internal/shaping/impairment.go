package shaping

import (
	"fmt"
	"strconv"
)

// impairment e a simulacao de rede ma de um dispositivo (Diagnostico ->
// Simular rede), aplicada com uma qdisc netem pendurada na classe HTB do
// dispositivo na interface do AP - ou seja, no sentido servidor ->
// dispositivo. Todos os campos sao validados aqui; nada vira argumento
// livre do tc.
type impairment struct {
	DelayMs     int     `json:"delayMs"`
	JitterMs    int     `json:"jitterMs"`
	LossPercent float64 `json:"lossPercent"`
	RateKbit    int     `json:"rateKbit"`
}

func (i *impairment) active() bool {
	return i != nil && (i.DelayMs > 0 || i.LossPercent > 0 || i.RateKbit > 0)
}

func (i *impairment) validate() error {
	if i == nil {
		return nil
	}
	if i.DelayMs < 0 || i.DelayMs > 5000 || i.JitterMs < 0 || i.JitterMs > 2000 || i.JitterMs > i.DelayMs {
		return fmt.Errorf("atraso/variacao invalidos (atraso 0-5000ms, variacao <= atraso)")
	}
	if i.LossPercent < 0 || i.LossPercent > 100 {
		return fmt.Errorf("perda invalida (0-100%%)")
	}
	if i.RateKbit < 0 || i.RateKbit > 1_000_000 {
		return fmt.Errorf("taxa invalida (0-1000000 kbit/s)")
	}
	return nil
}

// netemArgs monta os argumentos da qdisc netem.
func (i *impairment) netemArgs() []string {
	args := []string{"netem"}
	if i.DelayMs > 0 {
		args = append(args, "delay", strconv.Itoa(i.DelayMs)+"ms")
		if i.JitterMs > 0 {
			args = append(args, strconv.Itoa(i.JitterMs)+"ms", "distribution", "normal")
		}
	}
	if i.LossPercent > 0 {
		args = append(args, "loss", strconv.FormatFloat(i.LossPercent, 'f', -1, 64)+"%")
	}
	if i.RateKbit > 0 {
		args = append(args, "rate", strconv.Itoa(i.RateKbit)+"kbit")
	}
	return args
}

// applyNetem pendura (ou atualiza) a netem como qdisc filha da classe HTB
// do dispositivo. Sem handle explicito: o kernel atribui um.
func applyNetem(iface string, fwmark int, imp *impairment) error {
	args := append([]string{"qdisc", "replace", "dev", iface, "parent", deviceClassID(fwmark)}, imp.netemArgs()...)
	if err := runTC(args...); err != nil {
		return fmt.Errorf("netem em %s: %w", iface, err)
	}
	return nil
}

// removeNetem tira a netem da classe do dispositivo, best-effort (sem
// netem, ou sem classe, o tc devolve erro e nada muda).
func removeNetem(iface string, fwmark int) {
	_ = runTC("qdisc", "del", "dev", iface, "parent", deviceClassID(fwmark))
}

// ensureDownloadClass garante a classe do dispositivo no AP: com a taxa
// configurada, ou sem teto quando so ha simulacao; sem nenhuma das duas,
// remove a classe (e com ela a netem).
func ensureDownloadClass(apIface string, req shapingDeviceRequest) error {
	switch {
	case req.DownloadRateValue != nil:
		if err := ensureDeviceClass(apIface, req.Fwmark, *req.DownloadRateValue, req.DownloadRateUnit); err != nil {
			return err
		}
	case req.Impairment.active():
		if err := ensureDeviceClass(apIface, req.Fwmark, noLimitCeilMbps, rateUnitMbit); err != nil {
			return err
		}
	default:
		removeDeviceClass(apIface, req.Fwmark)
		return nil
	}
	if req.Impairment.active() {
		return applyNetem(apIface, req.Fwmark, req.Impairment)
	}
	removeNetem(apIface, req.Fwmark)
	return nil
}
