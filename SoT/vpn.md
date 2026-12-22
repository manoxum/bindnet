# VPN do hotspot (`services/vpn-egress`)

Porte do gateway VPN do tomato-apk (`services/vpn-egress`), adaptado ao Bindnet:
em vez de servir pedidos HTTP de extensões, **encaminha o tráfego dos
dispositivos do hotspot** por túneis OpenVPN, e também serve a API HTTP de saída
(`/vpn/request`, `/vpn/resource`, `CONNECT /vpn/connect`) para serviços do stack.

## Desenho

- **`vpn-egress`** (contentor próprio, sem `network_mode: host`): OpenVPN, `ip`,
  `nftables`, NET_ADMIN/NET_RAW e `/dev/net/tun` **só dentro dele**, no IP fixo
  `VPN_EGRESS_IP` (padrão `10.91.0.30`) da bridge `proxy`. Sem porta publicada;
  API com Bearer `VPN_EGRESS_TOKEN` (gerado pelo kaxf; sem ele o serviço fica inativo).
  Volume `vpn_egress_data` (perfis `.ovpn`, catálogo, saúde): **não** entra nas
  cópias de segurança e não deve ser apagado.
- **Pool**: até `VPN_MAX_TUNNELS` (1–8) túneis, um por política distinta
  (`automatic`, `profile`, `server`, `countries`). Cada um tem `tunN`, marca de
  socket, tabela de rotas e geração próprias; a tabela principal do contentor
  nunca é alterada. Um túnel só serve depois de a sonda HTTPS provar um IP
  público diferente do direto (renova a cada 30 s, vence em 1 min).
- **Perfis** (`.ovpn` carregados no painel, VPN Gate, VPNBook): reconstruídos só
  com diretivas permitidas; scripts/plugins e `remote` privado são recusados.
- **Encaminhamento de clientes** (`internal/forward`): `PUT /vpn/clients` recebe
  o estado completo `[{ip, policy}]`, reserva um túnel por política e instala,
  dentro do contentor, `ip rule from <ip> lookup <tabela do slot>` mais
  `from <ip> prohibit` (sem túnel não há saída direta). `nft` com `policy drop`
  no forward, só `eth*→tun*` e NAT apenas por `tun*`.
- **Worker** (`services/worker/controller/internal/vpnsteer`,
  `POST /vpn/steer/apply`): no host, por cliente, `ip rule` em faixa própria
  (prioridades 16990–17100): `prohibit` (sem túnel não há saída direta),
  `lookup main suppress_prefixlength 0` (rotas específicas — LAN, docker, AP —
  vencem a VPN; só a rota padrão é desviada) e `lookup 19xx`, com rota
  `default via <VPN_EGRESS_IP>` por slot. Nunca toca na tabela principal.
  Firewall, via `iptables-restore` atómico, estado completo e idempotente:
  `BINDNET-VPN-KILL` (1.ª regra do FORWARD: destinos privados passam; o resto
  do cliente que não vá para a bridge do `vpn-egress` é DROP), `BINDNET-VPN-FWD`
  (logo **depois** do gate `BINDNET-HOTSPOT`: só ACCEPT AP↔bridge) e
  `BINDNET-VPN-DNS` (nat/PREROUTING, 1.ª regra: DNS :53 do cliente vai para o
  resolver público, pelo túnel). Sem o chain do hotspot, falha: fica sem saída.
  Valida IPv4 privado, slot 0–7 ou −1 e DNS público.
- **Backend** (`internal/vpn`): `/api/vpn/*` passa ao `vpn-egress` por lista
  fechada de rotas; política em Postgres (`vpn_settings`, `hotspot_device_vpn`,
  migração `20261222211000_vpn_policies`, incluídas nas cópias). O ciclo de 15 s
  do hotspot chama o gancho `Steerer.Reconcile`: política efetiva = própria do
  dispositivo > padrão; pede túneis (prazo de 8 s por ciclo) e manda o
  encaminhamento ao worker. Se o `vpn-egress` cair, os clientes com VPN ficam
  **bloqueados** (slot −1), nunca diretos. Dispositivos bloqueados (manual,
  crédito, cota, tempo) nunca são encaminhados. No arranque faz um teardown
  idempotente, para limpar regras de um reinício anterior.
- **Túneis só a pedido**: o pool não liga nenhum túnel sozinho; uma instalação
  sem VPN nunca contacta relays públicos.
- **Painel**: Rede local → VPN (Hotspot, Túneis, Perfis, Fontes).

## Limites conhecidos

- **Os controlos do hotspot não vêem o tráfego da VPN.** Bloqueios por
  crédito/cota/tempo/manual, a política da zona WAN, os contadores de consumo e
  os limites de velocidade casam `-o <uplink>` (e o shaping vive no uplink); o
  tráfego que sai pela bridge do `vpn-egress` escapa a eles. Por isso: (1) um
  dispositivo bloqueado nunca é encaminhado (ciclo de 15 s); (2) **limites de
  velocidade e contagem de dados não se aplicam a quem usa VPN**. Estender
  `shaping/marks.go`/`traffic_block.go` à bridge é trabalho futuro.
- Dispositivo novo (ou recém-desbloqueado) pode sair direto até 15 s, até ao
  primeiro ciclo.
- DNS dos clientes com VPN vai ao resolver público pelo túnel: perdem domínios
  locais, split-horizon e filtros de conteúdo do Bindnet.
- IPv6 no AP não é encaminhado pela VPN (o contentor desativa IPv6); confirme
  que o hotspot não distribui IPv6, senão há desvio.
- Servidores públicos (VPN Gate/VPNBook) são instáveis; perfis privados são mais fiáveis.
- Desligar a VPN com o hotspot parado não desfaz as regras do worker até o
  hotspot voltar (ficam só `ip rule`/chains sem tráfego).
- **Não validado em hardware**: só `go vet`/`go test`, `tsc` e `docker compose
  config`. Ver «Validação pendente».

## Validação pendente (precisa de confirmação do operador)

Subir o `vpn-egress` e testar um dispositivo real mexe em rotas do host e do
hotspot (ver `AGENTS.md`). Reconstruir as imagens do worker e do `vpn-egress`,
definir `VPN_EGRESS_TOKEN`, subir o serviço (precisa de `/dev/net/tun`) e ligar
a VPN para **um** dispositivo de teste:

1. o IP de saída é o da VPN e o DNS vai pelo túnel;
2. parar o túnel deixa o dispositivo sem internet (nunca direto);
3. o portal, a LAN e o painel continuam acessíveis;
4. um dispositivo sem crédito/bloqueado não passa a navegar via VPN;
5. IPv6 no AP não contorna o túnel;
6. `sudo iptables -S FORWARD` mostra `BINDNET-VPN-KILL` primeiro e
   `BINDNET-VPN-FWD` logo a seguir a `BINDNET-HOTSPOT`.
