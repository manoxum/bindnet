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

## Regra para quem altera o projeto (obrigatória, em toda alteração)

O código é alterado por agentes de IA a pedido do operador e o
`MIN_COMPATIBLE` é manual: sem este passo ele fica errado. **Todo agente
recalcula o valor antes de concluir qualquer tarefa**, mesmo quando a
alteração parece alheia à rede:

1. **Identifique o impacto.** Conta como protocolo entre nós qualquer mudança
   em: `/discover/info` e `/discover/routes`; `/api/mesh/pairing/*` (corpos,
   campos, assinatura, estados); a troca de ficheiros entre pares; a CA
   remota; os caminhos `/_bindnet/*` e os sites do nginx que os servem
   (gateway e canal direto); o significado de `version`/`minCompatible`.
2. **Decida até onde recua.** Um Bindnet antigo ainda funciona com o novo?
   E o novo com o antigo? Campos novos opcionais e rotas antigas mantidas não
   quebram; campo obrigatório novo, rota removida ou alterada, semântica
   diferente ou nova exigência (porta, site, caminho) quebram.
3. **Atualize.** Com quebra, suba `MIN_COMPATIBLE` para a primeira versão que
   já tem a mudança. Sem quebra ou sem impacto, deixe-o como está.
4. **Registe sempre**, com ou sem quebra: uma entrada no Histórico abaixo,
   uma linha `Compatibilidade:` na entrada do `CHANGELOG.md` e o resultado na
   resposta final («`MIN_COMPATIBLE` mantido em vX» ou «alterado de vX para
   vY»). «Sem impacto no protocolo entre nós» é um resultado válido, mas tem
   de estar escrito.
5. Prefira mudanças aditivas: mantêm o mínimo baixo e mais Bindnets na busca.

`MIN_COMPATIBLE` nunca pode ficar acima da versão que o contém.

## Histórico

- v1.0.1: mínimo inicial. Primeira versão a anunciar `version` e
  `minCompatible`. O canal direto do emparelhamento passou a entrar pelo
  nginx (`http://IP:80/_bindnet/pairing`, `Host` `mesh-direct.bindnet.internal`)
  em vez de `IP:8090`: um Bindnet sem o site `bindnet-mesh-direct` não atende
  este canal, por isso as versões anteriores não entram na busca.
- (formato de cada entrada nova) `vX: o que mudou no protocolo entre nós;
  quebra com versões < vY / sem quebra / sem impacto; MIN_COMPATIBLE: mantido
  em vA | alterado de vA para vB.`
