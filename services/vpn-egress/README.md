# vpn-egress

Gateway VPN do Bindnet, porte do `vpn-egress` do tomato-apk. Contrato completo,
desenho e limites em [docs/SoT/vpn.md](../../docs/SoT/vpn.md).

Gere saídas OpenVPN: perfis, descoberta (VPN Gate, VPNBook), seleção, saúde,
DNS público e transporte. Até `VPN_MAX_TUNNELS` (1–8) túneis isolados, um por
política (`automatic`, `profile`, `server`, `countries`), cada um com `tunN`,
marca de socket, tabela de rotas, DNS e geração próprios. Um túnel só serve após
a sonda HTTPS provar um IP público diferente do direto.

Diferenças em relação ao tomato-apk: sem `worker-bundle`/modo isolado/CLI de
importação; nome do volume `vpn_egress_data`; o cabeçalho `X-Bindnet-Client-Key`
identifica o consumidor nos pedidos HTTP; e **`internal/forward`** encaminha
clientes do hotspot por IP de origem (`PUT /vpn/clients`).

## API privada (Bearer `VPN_EGRESS_TOKEN`, porta 4575, só rede interna)

- `GET /health`, `GET /vpn/status`, `GET /vpn/overview`.
- `POST /vpn/providers/:id {enabled}`, `POST /vpn/providers/refresh`.
- `POST /vpn/servers/:id/retry`.
- `POST /vpn/workers/:id/{rotate,stop} {generation}` (409 se obsoleto).
- `GET|POST /vpn/profiles`, `DELETE /vpn/profiles/:id` (uploads privados, 128 KiB).
- `PUT /vpn/clients {clients:[{ip,policy}]}` / `GET /vpn/clients`: estado
  completo dos clientes do hotspot; devolve `slot`, `ready`, `exitIp`, `country`.
- `POST /vpn/request`, `GET|HEAD /vpn/resource`, `CONNECT /vpn/connect`,
  `POST /vpn/rotate`: saída HTTP para serviços do stack (política por pedido).

O painel só chega a isto via `/api/vpn/*` do backend, com sessão.

## Verificação

`go vet ./... && go test ./...` (pool, políticas, perfis, persistência,
encaminhamento). Não há teste automático de kernel: exige contentor com
NET_ADMIN e TUN. Servidores públicos têm disponibilidade variável.

## Fontes de VPN no Bindnet

O catálogo inclui VPN Gate, VPNBook, RiseupVPN e CoopVPN (beta). As duas fontes
LEAP começam desativadas; ative-as no painel e peça a descoberta. Obtêm
certificados anónimos automaticamente, sem conta ou CAPTCHA. Consulte
[docs/SoT/vpn.md](../../docs/SoT/vpn.md) para autenticação, renovação, filtros e limites.

O teste externo opcional de descoberta não liga túneis:

```sh
BINDNET_TEST_LIVE_PROVIDERS=1 go test ./internal/providers/leap -run TestLiveLEAPDiscovery -count=1 -v
```
