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
- O serviço de infraestrutura (PostgreSQL) mantém
  estado persistente e não pode ser tratado como descartável.

O submódulo [bin/](../../bin/README.md) é transversal e reutilizável. Ele não é
uma camada de domínio do Bindnet; o seu contrato reside em `bin/SoT/`.

## Mapa completo

«Ver tudo» (painel web, programa do Linux e do Windows, app) mostra este nó ao centro e, em anéis, quem está a um
ou mais saltos. Quem junta é o `backend` (`internal/netmap`), **só enquanto alguém o tem aberto**: pergunta aos
computadores emparelhados, que perguntam aos deles, e guarda a resposta 10 segundos. Nada corre em segundo plano
nem passa pelo caminho da imagem, do som ou do controle.

- **O que circula:** nome, tipo (computador ou celular), quem está ligado a quem, canal, tempo e se responde. Nunca
  endereços, serviços, chaves nem a impressão digital (os ids são um resumo dela).
- **Quem pode perguntar:** um computador com emparelhamento ativo, com o pedido assinado, e um celular a quem o dono
  libertou tudo (a mesma regra dos nós da malha).
- **Quem conta:** um computador com a malha sem enviar (`MESH_MODE` `receive` ou `off`) só diz quem é; continua a
  aparecer no mapa de quem está emparelhado com ele, e um vizinho dele que envie conta a ligação entre os dois. Os
  celulares só aparecem aos outros quando se mostram na malha.
- **Limites:** 4 saltos, 64 nós, 160 ligações; quem já vai ser perguntado não se pergunta outra vez.
- **Canal e tempo:** os que o programa de computador de cada nó já está a medir; sem sessão aberta a ligação aparece
  sem eles. Nada se sonda para o mapa.
