# Router do cliente

Os clientes ligados a um router passam a ser validados pelo Bindnet como os do hotspot: portal,
limites, saldo e bloqueios por dispositivo. Duas modalidades, por fases.

## Modalidades

- **Router como ponto de acesso, atrás do Bindnet (cabo).** O computador é o gateway: dá o DHCP, o
  DNS e a saída; o router só faz rádio e switch, com o DHCP dele desligado. Serve com qualquer
  router. O cabo vai de uma porta **LAN** do router à porta do computador (nunca à porta WAN: faria
  NAT e o Bindnet via um só aparelho).
- **O router é o gateway e o Bindnet comanda-o.** Só com routers que tenham uma interface de gestão.

## Fase 1: hotspot por cabo (Linux)

No painel, `HOTSPOT_LINK` = `wired` e `LAN_INTERFACE` = a porta. Usa o mesmo serviço `hotspot`,
a mesma sub-rede, o mesmo uplink virtual e as mesmas chains do hotspot Wi-Fi; em vez do
`create_ap`, o runner (`ap/wired.sh`) dá o endereço à porta e serve o DHCP com `dnsmasq`.

Recusas (o DHCP nunca é servido):

- a porta não é uma placa Ethernet física;
- tem a rota por omissão, é a interface de internet ou já tem um endereço que não é o do hotspot;
- responde um servidor DHCP nela, ou há rota IPv6 aprendida por ela;
- não se conseguiu verificar (sem `udhcpc`, sonda sem resposta clara).

Sem cabo, o serviço espera e nada serve. Sempre que o cabo volta, a porta é sondada de novo antes
de servir: 35 s depois do cabo (um switch com STP não passa pacotes antes) e a cada 30 s enquanto
serve. Uma recusa fica até o hotspot ser desligado e ligado de novo, o painel mostra-a e a porta
volta ao NetworkManager.

Também recusadas: porta numa ponte, bond ou VLAN, com ligação activa no NetworkManager (PPPoE,
endereço fixo) ou quando a sub-rede do hotspot já existe noutra interface. A porta só sai do
NetworkManager em memória: um reinício devolve-a.

Fail-closed: o que entra pela porta e nenhuma regra aceitou (saída escolhida ou VPN) é descartado
no fim do `FORWARD`; o IPv6 é desligado na porta enquanto o serviço está no ar.

Diferenças face ao Wi-Fi:

- o isolamento entre clientes não existe: falam entre si no switch do router, sem passar pelo
  computador;
- o bloqueio manual «desligar do Wi-Fi» passa a cortar o tráfego (não há como expulsar o aparelho);
- não há sinal de rádio; a lista de clientes vem da tabela ARP e das concessões DHCP, e um aparelho
  que saiu pode demorar minutos a desaparecer.

Limite conhecido: uma rede só com endereços fixos, sem DHCP nem anúncios IPv6, não se distingue de
um router sem DHCP. A primeira verificação é a da pessoa: ligar só o router àquela porta.

## Fase 2: comandar o router

Um conector por família, no `backend`, com credenciais do router guardadas cifradas e um conjunto
fechado de operações: listar clientes, cortar e repor um MAC, limitar velocidade, apontar o portal.

| Família | Interface | O que dá |
|---|---|---|
| Huawei (GPON, menu Telnet) | Telnet, uma sessão de cada vez, senha cifrada (`internal/routerconn`) | clientes (`display dhcp server user all` + `display wifi associate`), filtro por MAC (`lan mac filter`, `add/del wifi filter mac`), corte/reposição por IP (`firewall rule add/delete`); sem limite de velocidade por aparelho nem portal, não vistos no firmware |
| OpenWrt | `ubus` por HTTPS (`rpcd`) ou SSH com chave | clientes, corte por MAC (`fw4`), limites (`sqm`/`tc`), portal com openNDS e autenticação externa (pacote a instalar no router) |
| MikroTik (RouterOS 7) | API REST por HTTPS | clientes, Hotspot com página de entrada externa, filas por cliente, listas de endereços |

Huawei: implementado em `bindnet-backend/internal/routerconn/huawei`, ensaiado só com um router Telnet falso (nunca
o real); liga o filtro em modo "só permitidos" apenas se as entradas atuais do router baterem com as que o chamador
já leu (reconfirmação, nunca automático). A sintaxe exata dos comandos e o formato das respostas vêm de uma sessão
Telnet vista uma vez, partilhada por `screen` (ver WORKSTATE.md), não de uma captura completa documentada: por
confirmar antes de ligar a um router real. Nunca se tenta ligar o filtro por MAC em "só permitidos" às cegas.

Rotas do painel (`internal/routerconn/panel`, atrás de `auth.RequireSession`): `GET`/`PUT /api/router/credentials`
(senha nunca volta; campo ausente no `PUT` mantém o atual), `GET /api/router/clients`, `GET /api/router/mac-filter`,
`POST /api/router/mac-filter/entries` (uma entrada), `POST /api/router/mac-filter/enable-allow` (corpo
`expectedEntries`, repassado direto a `EnableAllowListMode` - a confirmação é o próprio backend reler o router e
recusar se mudou) e `POST /api/router/block` (corte/reposição por IP). Frontend em `bindnet-frontend`, página
«Router» (espaço Rede): `src/pages/network/Router.tsx` e `src/components/router/*` - cartão de credenciais, tabela
de clientes ao vivo e o cartão do filtro, que mostra a lista exata de MACs antes de pedir confirmação visual para
ligar "só os permitidos". Sem desligar o modo nem limite de velocidade: o conector ainda não os tem (ver tabela
acima).

Não é possível: routers de operadora e a maior parte dos de casa, sem API estável e documentada
(para esses fica a modalidade por cabo); automatizar a página web de administração, que muda com o
firmware; validar aparelhos que o router não distingue (atrás de outro NAT).

## Fase 3: Windows

No Windows o `worker` corre na máquina virtual do Docker e não vê as placas do computador, e não há
hotspot nem gateway por cabo. Falta, num serviço nativo do Windows:

- escolher a porta e configurar-lhe o endereço, com as mesmas recusas da fase 1;
- um servidor DHCP nessa porta;
- NAT só para essa porta;
- corte, contagem e limite **por dispositivo**: o NAT do Windows não os dá; exige filtros WFP, e o
  limite de velocidade um controlador próprio;
- um canal local entre esse serviço e o `backend` com as operações fechadas que o `worker` expõe.

A modalidade em que o Bindnet comanda o router (fase 2) não depende da placa e pode funcionar no
Windows.
