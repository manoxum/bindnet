# Compatibilidade entre versões de Bindnets

Dois Bindnets só trabalham juntos se falarem o mesmo protocolo entre nós:
`/discover/info` e `/discover/routes`, a API de emparelhamento
(`/api/mesh/pairing/*`, canal direto e gateway), a troca de ficheiros entre
pares, a CA remota e os caminhos `/_bindnet/*` do nginx. Cada versão declara
até onde recua.

## Como funciona

- `VERSION` (etiqueta das imagens) chega aos serviços como `BINDNET_VERSION`.
- `MIN_COMPATIBLE` é a **versão mais antiga com que este build ainda
  interopera**. Vive num só sítio: `x-bindnet-compat` em
  `docker-compose.services.yml` (padrão `v1.0.1`, `BINDNET_MIN_COMPATIBLE`).
- O `dns-provider` anuncia `version` e `minCompatible` em `/discover/info`;
  o `worker` passa-os na busca e o `backend` guarda-os em
  `discover_peers.version` / `min_compatible`.
- A busca («Bindnets encontrados») só lista um Bindnet se **cada lado alcança
  o mínimo do outro**: `versão do outro >= o meu MIN_COMPATIBLE` e
  `a minha versão >= o MIN_COMPATIBLE do outro`. Vale para versões mais novas
  e mais antigas (`services/backend/internal/dns/peer_version.go`).
- Sem `version` anunciada (Bindnet anterior a este controlo) não é listado;
  sem `minCompatible` conta como o mínimo ser a própria versão. Se este nó não
  tem versão numerada (`latest`, `dev`), não há filtro.

## Regra para quem altera o protocolo entre nós

Sempre que uma funcionalidade nova ou alterada toca nesse protocolo:

1. Analise até que versão para trás ela continua a funcionar com um Bindnet
   que **não** a tem (campos novos opcionais, rotas antigas mantidas, canal
   novo com recuo para o antigo).
2. Se um Bindnet antigo deixa de funcionar com o novo, ou o novo com o
   antigo, suba `MIN_COMPATIBLE` para a primeira versão que já tem a
   mudança. Se só acrescenta e recua sem problema, deixe-o como está.
3. Regista a decisão na lista abaixo (o que mudou, ponto de quebra ou
   «sem quebra», e o novo mínimo).
4. Prefira mudanças aditivas: dá para manter o mínimo baixo.

`MIN_COMPATIBLE` nunca pode ficar acima da versão que o contém.

## Histórico

- v1.0.1: mínimo inicial. Primeira versão a anunciar `version` e
  `minCompatible`. O canal direto do emparelhamento passou a entrar pelo
  nginx (`http://IP:80/_bindnet/pairing`, `Host` `mesh-direct.bindnet.internal`)
  em vez de `IP:8090`: um Bindnet sem o site `bindnet-mesh-direct` não atende
  este canal, por isso as versões anteriores não entram na busca.
