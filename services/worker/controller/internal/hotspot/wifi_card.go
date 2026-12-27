package hotspot

import (
	"log"

	"bindnet/worker/internal/network"
	"bindnet/worker/internal/network/networkmanager"
)

// unmanageWifiInterfaceIfIdle decide, antes do hotspot subir, se a placa
// Wi-Fi fisica fica com o NetworkManager ou sai dele:
//
//   - WIFI_INTERFACE == INTERNET_INTERFACE (Wi-Fi para Wi-Fi): a placa
//     PRECISA continuar gerenciada - o NetworkManager e o unico que mantem
//     a associacao STA viva (o create_ap so cria a interface virtual ap0
//     ao lado dela). Incondicional, sem checar se esta associada agora:
//     checar seria uma corrida real (confirmado ao vivo - pegar a placa
//     momentaneamente sem associacao durante uma reconexao fazia
//     desgerenciar, travando-a desconectada PARA SEMPRE). Alem de nao
//     desgerenciar, RE-gerencia (PrepareConcurrentWifiInterface): sem
//     isso, trocar de um modo que desgerenciou a placa (ex.: Ethernet para
//     Wi-Fi com a placa ociosa) para Wi-Fi para Wi-Fi deixava o drop-in
//     orfao e a placa presa "unmanaged", e o hotspot esperava uma
//     reconexao que nunca viria.
//
//   - Placas diferentes COM a placa Wi-Fi associada como cliente: preserva
//     a associacao (mesma topologia de radio do Wi-Fi para Wi-Fi: o
//     entrypoint sobe o AP numa ap0 virtual travada no canal da estacao,
//     ver try_create_ap). E o que evita "partilhar do Ethernet desconecta
//     o Wi-Fi e ele some do sistema": o Wi-Fi cliente do usuario continua
//     funcionando e visivel no NetworkManager, so nao e usado como uplink
//     do hotspot.
//
//   - apMode == "virtual": a placa fica gerenciada INDEPENDENTE de haver
//     associacao agora. Nesse modo o entrypoint sobe o AP numa ap0 mesmo
//     com a placa ociosa (ver try_create_ap), e o proposito inteiro do
//     modo e justamente deixar a placa fisica disponivel no
//     NetworkManager pra conectar a uma rede Wi-Fi DEPOIS - desgerencia-la
//     aqui anularia isso, deixando-a sumida do menu de rede do sistema.
//
//   - Placas diferentes SEM associacao (e apMode "auto"): desgerencia/
//     desconecta como antes - o AP vai subir em --no-virt na placa fisica
//     inteira, e deixa-la gerenciada faria o NetworkManager escanear/tentar
//     (re)associar essa mesma placa enquanto o hostapd mantem o AP nela,
//     derrubando o beacon ("Failed to set beacon parameters"/"key not
//     allowed", ver Dockerfile).
//
// Corrida residual: a associacao pode cair entre esta checagem e o primeiro
// try_create_ap (segundos). Nesse caso o AP sobe --no-virt com a placa
// ainda gerenciada - o watchdog de beacon (watchdog.sh) derruba/retenta se
// houver briga, e o NetworkManager reassociando devolve o caminho
// preservado na tentativa seguinte. Falhas de preparacao bloqueiam o start
// para nao subir com o NetworkManager disputando a interface do AP.
func unmanageWifiInterfaceIfIdle(wifiInterface, internetInterface, apMode string) error {
	if wifiInterface == "" {
		return nil
	}
	if wifiInterface == internetInterface || apMode == "virtual" || network.InterfaceAssociated(wifiInterface) {
		if err := networkmanager.PrepareConcurrentWifiInterface(wifiInterface); err != nil {
			return err
		}
		log.Printf("[worker] placa %s mantida gerenciada no NetworkManager; ap0 reservada para o hotspot", wifiInterface)
		return nil
	}
	return networkmanager.UnmanageWifiInterface(wifiInterface)
}
