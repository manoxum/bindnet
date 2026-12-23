# Emparelhamento entre Bindnets (`services/backend/internal/pairing`)

Nenhum Bindnet entra na malha de outro só por ser configurado ou encontrado
na busca: os dois têm de se emparelhar. Não há modo legado: peers sem
emparelhamento ativo não trocam rotas nem serviços.

## Ciclo de vida

- **Pedido** (`POST /api/mesh/pairings`, sessão): o emissor indica o
  endereço (`IP:porta` da descoberta ou a URL do gateway Pangolin) e os seus
  termos. O backend gera um par X25519 e envia ao backend do outro nó
  (`POST /api/mesh/pairing/inbox`, porta do painel, ou
  `<gateway>/_bindnet/pairing/inbox`) a identidade (fingerprint, nome,
  gateway, IPs próprios), a chave pública, a CA pública e os termos. Fica
  `pending_out` de um lado e `pending_in` do outro (no máximo 20 pedidos
  pendentes recebidos; um novo pedido do mesmo fingerprint substitui o
  anterior). O IP de origem do pedido e os IPs anunciados viram canais.
- **Aceitação** (`POST /api/mesh/pairings/{id}/accept`, sessão): o recetor
  escolhe os seus termos, que só podem estreitar a proposta (só oferece se
  o outro pediu para usar; só usa se o outro ofereceu). Gera o seu par de
  chaves, calcula a chave partilhada e envia a aceitação assinada; só
  depois de o emissor a validar os dois lados ficam `active`.
- **Fim** (`POST /api/mesh/pairings/{id}/end`, sessão): recusar
  (`pending_in`), cancelar (`pending_out`) ou revogar (`active`). Vale logo
  deste lado (`declined_local`, `cancelled_local`, `revoked_local`) e o
  outro é avisado (`*_remote`); a revogação remota exige assinatura. Se o
  aviso falhar, o ciclo de sincronização volta a tentar.
- **Remover registo** (`DELETE /api/mesh/pairings/{id}`): só para
  emparelhamentos terminados.
- **Sincronização** (a cada 30s): cada lado consulta o estado do outro
  (`GET /api/mesh/pairing/{id}/status`, assinado) e atualiza ofertas,
  validade, gateway e o estado (um 401/403/404/410 do outro lado marca o
  fim remoto). `lastContactAt`/`lastError` mostram se o outro responde.

## Termos e direção

Cada lado decide, ao emitir e ao aceitar:

- se o outro pode usar os seus serviços e **quais** (nomes de
  `mesh_exposures`; um nome de zona cobre os subdomínios);
- se quer usar os serviços do outro;
- a validade. Vale a menor das duas (`effectiveExpiresAt`); depois disso o
  emparelhamento conta como `expired` e deixa de ter efeito.

A direção resulta das duas escolhas: só saída (o outro usa os meus), só
entrada (eu uso os dele) ou bidirecional. Não há trânsito: a um par, cada
nó só anuncia os seus próprios nomes oferecidos, nunca rotas aprendidas de
terceiros.

## Criptografia

- Chave partilhada = `sha256("bindnet-pairing-v1:" + ECDH X25519)`.
- Pedidos entre nós (aceitação, revogação, estado, `/discover/routes`)
  levam `X-Bindnet-Pairing-Id`, `X-Bindnet-Timestamp` e
  `X-Bindnet-Signature` = HMAC-SHA256 de `método\ncaminho\nts\nsha256(corpo)`
  (janela de 5 minutos; o caminho é sempre o canónico, mesmo via gateway).
- Código de verificação de 6 dígitos derivado das duas chaves públicas: é o
  mesmo nos dois painéis. O pedido inicial não é autenticado; comparar o
  código (por outro meio) é a forma de confirmar que não houve intermediário.
- Token HTTP por emparelhamento: `X-Bindnet-Pairing: <id>.<mac>`, enviado
  só sobre TLS pelos túneis.

## Aplicação

- **dns-provider**: só consulta pares ativos que lhe oferecem serviços,
  com pedidos assinados; `/discover/routes` responde 401 sem assinatura
  válida e devolve só os nomes próprios oferecidos a esse par; só aceita
  rotas de distância 0 cujo dono é o próprio par e cobertas pela oferta
  dele. Canal com fingerprint diferente do emparelhado é rejeitado.
- **Túnel local** (`meshtunnel`): só há túnel para donos com emparelhamento
  ativo que me oferecem serviços, e só para os nomes oferecidos. O salto
  é HTTPS verificado com a CA recebida no emparelhamento
  (`/etc/nginx/ssl/bindnet-peer-<id>/ca.crt`) e leva o token.
- **Sites expostos e gateway**: cada site `bindnet-expose-*` e o gateway
  Pangolin passam por `auth_request` em
  `GET /api/mesh/pairing/authorize`, que só deixa passar um token válido e
  vivo cujo emparelhamento me oferece o nome pedido. Vale também na LAN e
  no hotspot deste nó; só os IPs do próprio computador passam sem token
  (e nunca pelo gateway). Decisões ficam em cache 10s; os sites expostos
  antigos são re-renderizados no arranque e a cada 5 minutos.

## Painel

- Página Servidores: caixa de pedidos recebidos (rever e aceitar, recusar)
  e um cartão por emparelhamento com o estado real (pedido enviado/recebido,
  emparelhado, sem contacto, expirado, recusado, cancelado, revogado por mim
  ou pelo outro).
- Um pedido novo (enviado ou recebido) do mesmo Bindnet apaga os registos
  antigos dele que já não valem (pendentes, recusados, cancelados,
  revogados), para não aparecer duas vezes na lista; e ao ficar ativo um
  emparelhamento, apagam-se os restos inativos do mesmo Bindnet. O
  emparelhamento ativo nunca é tocado. Num registo terminado, o detalhe
  oferece «Pedir emparelhamento novamente» (usa todos os canais conhecidos) e
  «Remover registo».
- Aba Serviços de um Bindnet emparelhado (ativo): «A receber» (o que o outro
  oferece, com «Abrir») e «A partilhar» (o que eu ofereço) com «Adicionar
  serviços», que abre a escolha dos meus serviços expostos (com «Marcar
  todos»). `PUT /api/mesh/pairings/{id}/offer` (`{"services": [...]}`) troca a
  oferta do emparelhamento ativo; o outro lado lê-a na próxima sincronização
  (`status` assinado), sem novo pedido.
- Localização (`DISCOVER_VISIBLE`, interruptor na página Bindnets, padrão
  ligada, vale na hora): desligada, a busca na rede de outros Bindnets não
  encontra este servidor (`/discover/info?scan=1` responde 404) e os pedidos de
  emparelhamento não anunciam os seus endereços de rede, por isso só se
  emparelha com ele se o outro Bindnet indicar o endereço à mão. O gateway
  Pangolin e os vizinhos já emparelhados não são afetados.
- Botão "+": pedir emparelhamento à mão ou a partir da busca (servidores
  com emparelhamento aberto aparecem marcados).
- Detalhe do servidor: cartão Emparelhamento com direção, serviços de cada
  lado, validades, código de verificação, canais, último contacto e as
  ações (aceitar, recusar, cancelar, revogar, remover registo).
