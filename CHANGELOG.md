# Changelog

## Unreleased
### Chat 607ed170-831b-452d-a1d2-449872f24deb (2026-12-22)

_(reserved — no entries yet)_


### Chat c3332af8-a42f-42db-b14f-fd0f2d08caa7 (2026-12-22)

_(reserved — no entries yet)_


### Chat be907204-2db6-4101-8d97-a2be46a7bbca (2026-12-22)

- Emparelhamento mútuo entre Bindnets: juntar um Bindnet à malha passa a ser um pedido que o outro lado tem de aceitar. Ao pedir e ao aceitar cada lado escolhe se o outro pode usar os seus serviços (e quais dos expostos), se quer usar os dele (só entrada, só saída ou bidirecional) e a validade (vale a menor). O emparelhamento aparece nos dois painéis com o estado real (pedido enviado/recebido, ativo, sem contacto, expirado, recusado, cancelado, revogado por mim/pelo outro) e qualquer lado pode revogá-lo. Chave partilhada X25519, pedidos assinados (HMAC) e código de verificação de 6 dígitos. Migração `20261222160000_mesh_pairings`.
- **Mudança incompatível**: peers configurados sem emparelhamento deixam de trocar rotas e serviços; não há trânsito (cada nó só anuncia os seus nomes oferecidos a cada par). Os sites expostos na malha e o gateway Pangolin exigem o token de um emparelhamento que ofereça o nome pedido, também na LAN e no hotspot (só o próprio computador passa sem token); os túneis verificam o certificado do outro nó com a CA recebida no emparelhamento. A opção «Vizinhos remotos» da malha de descoberta deixou de existir.
- Túnel Pangolin como entrada do Bindnet: no Overview do nó local escolhe-se um recurso Pangolin (HTTP, sem SSO) como endereço público; o backend cria o site `bindnet-mesh-gateway` e aponta o recurso para ele. A URL é anunciada aos vizinhos (busca, `/discover/info` e cada rota, propagada pela malha), e o túnel local de cada vizinho usa-a como caminho de reserva quando nenhum canal direto responde, ou como único caminho quando o nó está remoto. Um Bindnet pode ser adicionado (ou ganhar um canal) pela URL do seu gateway (`https://dominio`). Migração `20261222150000_mesh_gateway` (`mesh_gateway`, `discover_routes.owner_gateway`, `mesh_tunnels.gateway`, `discover_peers.gateway`).
- A busca de Bindnets passa a identificar o servidor pelo fingerprint: os vários IPs em que o mesmo servidor responde aparecem num só cartão, com escolha do IP a usar, e o próprio nó deixa de aparecer.
- Servidores já configurados só voltam a aparecer na busca com os IPs que ainda não são canais; servidores diferentes com o mesmo nome são assinalados.
- Peers diretos com o mesmo fingerprint aparecem como um único servidor na malha; desvincular remove todos os seus endereços.
- A malha passa a ter vários canais por peer: ao adicionar um servidor encontrado, todos os seus IPs são registados; o nó local escolhe o canal principal (mantém o atual, senão o mais rápido) e cada rota guarda todos os canais, com o DNS a passar ao seguinte quando um não responde (o que falhou fica no fim durante 30s); o painel permite adicionar canais e mostra o canal em uso.
- A aba Serviços do nó local tem pesquisa pelo nome do serviço ou pelo nome exposto na malha.
- Corrigido o erro `open /nginx-config/sites-enabled/...: no such file or directory` ao expor um serviço (e no provisionamento dos sites locais): os symlinks absolutos do nginx-ui passam a ser seguidos dentro da montagem do backend.
- Nomes de outros Bindnets (`flowcore.ahmed.bnet.com`) deixam de resolver pelo DNS do Wi-Fi/hotspot de outro nó (ex.: `192.168.15.1`): o worker regista no `bn-dns` também a raiz da malha (`~bnet.com` para `xcosta.bnet.com`), e o `systemd-resolved` passa a enviá-los só ao `dns-provider` local.
- Aba Certificado de um Bindnet remoto com as mesmas funções da local (baixar a CA, instalar neste computador, passos e comandos por sistema). A CA remota passa a ser obtida pelo backend (`GET /api/mesh/peers/ca`, restrito a peers conhecidos): o pedido direto do browser a `http://<peer>:8090` era bloqueado como conteúdo misto ("Não foi possível buscar a CA deste servidor").
- Serviços de um Bindnet remoto podem ser abertos numa nova aba (nome clicável e botão «Abrir»).
- Túnel local para os Bindnets remotos: os nomes de outro nó resolvem para um IP deste nó e o nginx local reparte os pedidos pelos canais (IPs) desse nó, com failover, terminando o TLS com a CA local (o browser deixa de precisar da CA do nó remoto). Sites `bindnet-tunnel-<zona>` reconciliados a cada 20s a partir das rotas; tabela `mesh_tunnels` e coluna `discover_routes.next_hops` (os canais deixam de viver só em memória); `GET /api/mesh/tunnels`.
- Instalar a CA de um Bindnet remoto (aba Certificado) já não substitui a CA deste nó: cada CA é instalada com caminho (`bindnet-ca-<impressão>.crt`) e apelido NSS próprios; antes, a CA remota apagava a local e os sites locais deixavam de ser confiáveis.
- Os serviços expostos na malha passam a ser anunciados aos vizinhos (o `dns-provider` relê `mesh_exposures` a cada ciclo) e aparecem nos Serviços do nó nos Bindnets remotos; antes só aparecia a zona da malha.
- Corrigido "falha ao emitir o certificado ...: sql: no rows in result set" na primeira exposição de um nome (e no provisionamento dos sites locais): a emissão do certificado devolvia um erro antigo por sombreamento de variável, apesar de o certificado ter sido gravado.
- Serviços do tipo zona (`*.serviço`) também podem ser expostos, manual ou automaticamente: `nome.zona` e `*.nome.zona`, com cada subdomínio levado ao subdomínio correspondente do serviço.
- Novo: expor um serviço local na malha com um nome à escolha (`<nome>.<zona da malha>`), com certificado da CA local e site nginx gerado e validado; exposição automática opcional de cada serviço sob um TLD local como `<subdomínio>.<zona da malha>`.

### Chat a9fe1fbd-6a20-4add-8c70-bbdade6c91aa (2026-12-19)

- Corrigida a disputa do NetworkManager pela interface virtual `ap0` durante a criação do hotspot, preservando a ligação Wi-Fi cliente e reservando a interface do AP antes do arranque.
- Falhas na preparação das interfaces agora impedem o arranque; adicionados testes de regressão e atualizada a documentação operacional.

### Chat 89829d06-01b4-4986-8742-ea07554d1423 (2026-12-09)

_(reserved — no entries yet)_
