package bandwidth

// removeNetem tira uma qdisc netem antiga da classe do dispositivo (a simulacao
// de rede ma foi removida; isto limpa o que ficou de versoes anteriores),
// best-effort: sem netem, ou sem classe, o tc devolve erro e nada muda.
func removeNetem(iface string, fwmark int) {
	_ = runTC("qdisc", "del", "dev", iface, "parent", deviceClassID(fwmark))
}

// ensureDownloadClass garante a classe do dispositivo no AP quando ha taxa
// configurada; sem taxa, remove a classe.
func ensureDownloadClass(apIface string, req shapingDeviceRequest) error {
	if req.DownloadRateValue == nil {
		removeDeviceClass(apIface, req.Fwmark)
		return nil
	}
	if err := ensureDeviceClass(apIface, req.Fwmark, *req.DownloadRateValue, req.DownloadRateUnit); err != nil {
		return err
	}
	removeNetem(apIface, req.Fwmark)
	return nil
}
