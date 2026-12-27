# Arquitetura do Bindnet

Bindnet é um stack Docker Compose operado numa máquina física e integra rede
Wi-Fi, DNS local e serviços de administração. A arquitetura detalhada e os
comportamentos de cada componente estão nos documentos temáticos do
[índice SoT](README.md).

## Limites de responsabilidade

- `services/bindnet-frontend` apresenta o painel administrativo e chama a API.
- `services/bindnet-backend` mantém o domínio, os dados PostgreSQL e as APIs públicas
  do painel.
- `services/bindnet-worker/controller` executa operações privilegiadas e específicas
  do host; não deve expor execução arbitrária.
- `services/bindnet-worker/dns` fornece DNS split-horizon e persiste/cacheia os
  registros locais conforme as regras de domínio.
- `services/bindnet-vpn-egress` mantém os túneis OpenVPN e encaminha, por IP de origem, os
  dispositivos do hotspot que têm VPN ([vpn.md](vpn.md)); o worker só aplica as
  rotas/regras de encaminhamento no host.
- `services/bindnet-vpn-snx` liga o cliente SNX (Check Point) a uma rede interna; o worker
  encaminha só essas redes, para os dispositivos escolhidos e este computador.
- `services/bindnet-migration` aplica o schema Prisma antes dos consumidores de dados.
- Os serviços de infraestrutura (PostgreSQL e Redis) mantêm
  estado persistente e não podem ser tratados como descartáveis.

O submódulo [bin/](../../bin/README.md) é transversal e reutilizável. Ele não é
uma camada de domínio do Bindnet; o seu contrato reside em `bin/SoT/`.
