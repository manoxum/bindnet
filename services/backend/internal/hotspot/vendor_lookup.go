package hotspot

// LocalMACVendor devolve o fabricante pelo prefixo OUI usando so a base
// local da imagem (sem consulta externa), para outros pacotes como o
// inventario da rede local.
func LocalMACVendor(mac string) string {
	return lookupLocalOUIVendor(mac)
}
