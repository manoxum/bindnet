# Compatibilidade entre versões de Bindnets

Dois Bindnets só trabalham juntos se falarem o mesmo protocolo entre nós:
`/discover/info` e `/discover/routes`, a API de emparelhamento
(`/api/mesh/pairing/*`, canal direto e gateway), a troca de ficheiros entre
pares, a CA remota e os caminhos `/_bindnet/*` do nginx. Cada versão declara
até onde recua.

## Formato da versão

O ficheiro `VERSION` da raiz e todas as versões deste documento usam **4
segmentos**: `vMAJOR.MINOR.PATCH.BUILD` (ex.: `v1.0.1.0`). A comparação é
numérica por segmento e um segmento em falta vale 0 (`v0.1.0` = `v0.1.0.0`),
por isso versões antigas de 3 segmentos continuam comparáveis. Escreva sempre
4 segmentos em `VERSION`, em `MIN_COMPATIBLE` e no histórico.

## Como funciona

- `VERSION` (etiqueta das imagens) chega aos serviços como `BINDNET_VERSION`.
- `MIN_COMPATIBLE` é a **versão mais antiga com que este build ainda
  interopera**. Vive num só sítio: `x-bindnet-compat` em
  `docker-compose.services.yml` (padrão `v1.0.1.0`, `BINDNET_MIN_COMPATIBLE`). A comparação limita o mínimo à própria versão, para um valor mal posto não tornar um nó incompatível consigo mesmo.
- O `dns-provider` anuncia `version` e `minCompatible` em `/discover/info`;
  o `worker` passa-os na busca e o `backend` guarda-os em
  `discover_peers.version` / `min_compatible`.
- A busca («Bindnets encontrados») só lista um Bindnet se **cada lado alcança
  o mínimo do outro**: `versão do outro >= o meu MIN_COMPATIBLE` e
  `a minha versão >= o MIN_COMPATIBLE do outro`. Vale para versões mais novas
  e mais antigas (`services/bindnet-backend/internal/dns/peer_version.go`).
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

- 2027-01-02: autorizar o UAC e o PIN na projeção, desligado: na `UAC_ENROL` (82), o resultado diz o que ficou e há o passo 5. Nenhuma versão anterior a tem ligada.
  Entre o agente e o programa, `uacScope` passa a `uacTake`. `MIN_COMPATIBLE` mantido em `v1.0.1.0`.
- 2027-01-02: UAC na projeção, ainda desligado: aviso novo (6) na conversa cifrada e (5) do agente à janela, quando alguém mexe no próprio computador. Nenhuma versão anterior tem a função ligada. `MIN_COMPATIBLE` mantido em `v1.0.1.0`.
- 2027-01-02: encerrar o acordo retira a autorização de ver o UAC (canal `bindnet-uac-retire` e campo `listed`, só dentro do mesmo computador).
  `MIN_COMPATIBLE` mantido em `v1.0.1.0`.
- 2027-01-02: revisão da ligação inicial do UAC na projeção, desligada: só dentro do mesmo computador (`uacClear`, `uacAdmits.accepted` e `problem`, entre o
  programa e o agente, que se instalam juntos). `MIN_COMPATIBLE` mantido em `v1.0.1.0`.
- 2027-01-02: ligação inicial para ver o UAC na projeção (`bindnet-uac`, `bindnet-remote`, `bindnet-desktop`), desligada: moldura nova `UAC_ENROL` (82),
  só para nós que digam `shows_uac`, e ainda nenhum o diz; `UAC_LINK` (135) só entre o agente e a janela. `MIN_COMPATIBLE` mantido em `v1.0.1.0`.
- 2027-01-02: mudar de nó sem sair dos detalhes, nas janelas do Linux e do Windows (`bindnet-desktop`): só apresentação, sem moldura, rota nem campo novo. `MIN_COMPATIBLE` mantido em `v1.0.1.0`.
- 2027-01-02: caminho final das pastas no Windows (`bindnet-desktop`): só neste computador, sem molduras nem rotas novas. `MIN_COMPATIBLE` mantido em `v1.0.1.0`.
- 2027-01-02: escolher um só ecrã de um nó ao ocupar uma célula da grelha (`bindnet-desktop`, `bindnet-frontend`): grava as células por monitor (`screens`) que já existiam, sem moldura nem rota nova. `MIN_COMPATIBLE` mantido em `v1.0.1.0`.
- 2027-01-02: o menu da bandeja deixa de ter o UAC e o ecrã bloqueado (`bindnet-desktop`): só neste computador, sem impacto no protocolo entre nós. `MIN_COMPATIBLE` mantido em `v1.0.1.0`.
- 2027-01-02: backup proposto ao KXF antes de atualizar (`kaxf.yml`): só neste computador. Sem impacto no protocolo entre nós: `MIN_COMPATIBLE` mantido em `v1.0.1.0`.
- 2027-01-02: o rato de outro computador aparece na projeção de um Windows (`bindnet-remote`): só a imagem. `MIN_COMPATIBLE` mantido em `v1.0.1.0`.
- 2027-01-02: levar um ficheiro de dentro da projeção para o ecrã seguinte (`bindnet-remote`): reutiliza `BACK`, `GHOST`, `SEND` e `CANCEL`; capacidade
  nova `takes_out` no `HELLO`. A quem não a anuncia, larga-se só na porta, como antes.
  Um computador projetado com versão anterior só o apanha nas bordas onde a grelha dele também tem quem o mostra; nas outras, larga-se na porta,
  como antes. `MIN_COMPATIBLE` mantido em `v1.0.1.0`.
- 2027-01-02: «Retomar» a partilha que o GNOME parou (`bindnet-remote`, `bindnet-desktop`): pedido local `retry` e campo `stopped` no estado do
  agente. Um painel anterior ignora o campo. Sem impacto no protocolo entre nós: `MIN_COMPATIBLE` mantido em `v1.0.1.0`.
- 2027-01-02: recomeço do programa do Linux na sessão seguinte e modo rápido no canto do GNOME (`bindnet-desktop`): só neste computador.
  Uma extensão anterior deixa a janela onde o GNOME a puser. Sem impacto no protocolo entre nós: `MIN_COMPATIBLE` mantido em `v1.0.1.0`.
- 2027-01-02: janela do código de emparelhamento redesenhada (`bindnet-frontend`, `bindnet-desktop`, `bindnet-android`): só aspeto, com o
  código, as rotas e o prazo de sempre. Sem impacto no protocolo entre nós: `MIN_COMPATIBLE` mantido em `v1.0.1.0`.
- 2027-01-02: testes do programa do computador isolados da pasta pessoal e do Bindnet verdadeiro (só testes). `MIN_COMPATIBLE` mantido em `v1.0.1.0`.
- 2027-01-02: menu do ícone no Windows que não se fecha (`bindnet-desktop`): só o menu. `MIN_COMPATIBLE` mantido em `v1.0.1.0`.
- 2027-01-01: barra dos escolhidos do explorador em janela estreita (`bindnet-desktop`): só aspeto. `MIN_COMPATIBLE` mantido em `v1.0.1.0`.
- 2027-01-01: explorador de ficheiros novo no programa do computador (`bindnet-desktop`): página e motor locais sobre as partilhas de sempre.
  Sem impacto no protocolo entre nós: `MIN_COMPATIBLE` mantido em `v1.0.1.0`.
- 2027-01-01: Acordo de um nó redesenhado (`bindnet-frontend`) e menu do ícone no Linux que não se fecha (`bindnet-desktop`): só aspeto e
  menu, com as rotas de sempre. Sem impacto no protocolo entre nós: `MIN_COMPATIBLE` mantido em `v1.0.1.0`.
- 2027-01-01: testes do monitor extra só no Linux (só testes). `MIN_COMPATIBLE` mantido.
- 2027-01-01: Ligação e latência na doca da projeção (`bindnet-remote`): moldura nova `PATH` (132), só entre o agente e a janela do mesmo
  computador. Sem impacto no protocolo entre nós: `MIN_COMPATIBLE` mantido em `v1.0.1.0`.
- 2027-01-01: Senha e prazo nos links, e página nova da pasta (`bindnet-backend`, `bindnet-migration`, `bindnet-frontend`): tabela nova
  `file_link_rules`, rota nova `PUT /api/files/links/{token}` e `POST` no link; só muda quem abre um link com senha. Sem impacto no protocolo
  entre nós: `MIN_COMPATIBLE` mantido em `v1.0.1.0`.
- 2027-01-01: Página nova do link de um ficheiro (`bindnet-backend`): `?view=1` passa a servir também os ficheiros guardados; o resto das
  rotas fica igual. Sem impacto no protocolo entre nós: `MIN_COMPATIBLE` mantido em `v1.0.1.0`.
- 2027-01-01: Utilizadores remotos na janela do Windows (`bindnet-desktop`): rotas locais novas por cima das do painel; num servidor anterior a
  lista diz que não foi possível ler. Sem impacto entre nós: `MIN_COMPATIBLE` mantido em `v1.0.1.0`.
- 2027-01-01: Doca na projeção do Linux e no «Ver ecrã» (`bindnet-remote`): só o desenho de quem vê, com as molduras de sempre. Sem impacto
  no protocolo entre nós: `MIN_COMPATIBLE` mantido em `v1.0.1.0`.
- 2027-01-01: Utilizadores remotos no lugar das senhas de acesso (`bindnet-backend`, `bindnet-migration`, `bindnet-frontend`): a prova e os
  campos do pedido entre nós são os mesmos, e as chaves já guardadas continuam a valer. As rotas antigas do painel continuam a responder às
  janelas e ao app. A migração só acrescenta. `MIN_COMPATIBLE` mantido em `v1.0.1.0`.
- 2027-01-01: Hotspot na janela do Windows sem perguntas a mais (`bindnet-desktop`): só local. `MIN_COMPATIBLE` mantido em `v1.0.1.0`.
- 2027-01-01: Cada cópia segue logo para os nós com quem se partilha (`bindnet-remote`): campo opcional novo `shares_copies` no
  `HELLO`, sem molduras novas. Um nó antigo não o anuncia e continua a receber à borda. `MIN_COMPATIBLE` mantido em `v1.0.1.0`.
- 2027-01-01: Modos de ver e página de cada nó na janela do Linux (`bindnet-desktop`): usa as rotas do painel que já existiam. Sem
  impacto no protocolo entre nós: `MIN_COMPATIBLE` mantido em `v1.0.1.0`.
- 2027-01-01: Apresentação nova por todos os canais (`bindnet-remote`): o `HELLO` de sempre, que um nó já recebia uma vez por canal
  aberto. Um nó antigo também passa a ficar com a última. `MIN_COMPATIBLE` mantido em `v1.0.1.0`.
- 2027-01-01: O agente antigo fica até o novo o render, numa instalação no Windows (`bindnet-remote`, `bindnet-desktop`): a passagem é
  entre dois processos do mesmo computador. Sem impacto no protocolo entre nós: `MIN_COMPATIBLE` mantido em `v1.0.1.0`.
- 2027-01-01: Janela largada no monitor que mostra um nó (`bindnet-remote`, extensão do `bindnet-desktop`): usa o `WINDOW_OPEN` de
  sempre, só para quem já anuncia `windows`. O campo `still` é só entre a extensão e o agente do mesmo computador e pode faltar.
  `MIN_COMPATIBLE` mantido em `v1.0.1.0`.
- 2027-01-01: Página de um nó redesenhada (`bindnet-frontend`) e nomes `*.local.com` tirados da zona do nó (`bindnet-backend`):
  nada muda no que os nós trocam. `MIN_COMPATIBLE` mantido em `v1.0.1.0`.
- 2027-01-01: Ficheiros levados por um vizinho ou largados no monitor que mostra um nó (`bindnet-remote`): sem molduras nem campos
  novos; usa o `CARRY` 0 e 2 e o envio `dropped` de sempre, só a quem já anuncia `drops` e `ghost`. O destino pode ser de uma
  versão anterior. `MIN_COMPATIBLE` mantido em `v1.0.1.0`.
- 2027-01-01: Janela própria de «Projetar neste monitor» no Windows (`bindnet-remote`): a conversa é entre o agente e a janela do
  mesmo computador, com as molduras que a página já usava. Sem impacto no protocolo entre nós: `MIN_COMPATIBLE` mantido em `v1.0.1.0`.
- 2027-01-01: Menu do ícone, nome do computador no aviso de UAC e registos do nginx fora da configuração (`bindnet-desktop`,
  `bindnet-remote`, `bindnet-backend`, `bindnet-worker`): sem impacto no protocolo entre nós. `MIN_COMPATIBLE` mantém-se em `v1.0.1.0`.
- 2027-01-01: Feitio do NAT com um segundo servidor STUN (`bindnet-backend`): muda só o que este nó pergunta para decidir se
  varre portas; nada muda entre nós. Sem impacto no protocolo: `MIN_COMPATIBLE` mantido em `v1.0.1.0`.
- 2027-01-01: Entrada recusada com o ecrã seguro do Windows à frente (`bindnet-remote`): a moldura `BLOCKED` ganha um segundo
  byte opcional (1: ecrã seguro). Um nó antigo lê só o primeiro, e o rato volta-lhe por `SENT_HOME`, que já conhece; um
  Windows antigo não manda o segundo e tudo fica como antes. Sem subir o mínimo: `MIN_COMPATIBLE` mantido em `v1.0.1.0`.
- 2027-01-01: Ecrã bloqueado do Windows (`bindnet-remote`, `bindnet-desktop`): capacidade `signs_lock` e campo `uac_key`,
  aditivos e opcionais. Um controlador antigo volta a casa no bloqueio, como antes; um Windows antigo não recebe nada de
  novo. Sem subir o mínimo: `MIN_COMPATIBLE` mantido em `v1.0.1.0`.
- 2027-01-01: Varredura de portas, procura pela malha e reencontro pelo ID (`bindnet-backend`): a batida do furo e a
  apresentação não mudam. Rota assinada nova `GET /api/mesh/pairing/{id}/via` (`Upgrade: bindnet-via`); um nó antigo
  responde que não a conhece e pergunta-se aos outros. A ligação levada por outros nós usa o QUIC e as rotas de sempre e
  conta como gateway. Sem subir o mínimo: `MIN_COMPATIBLE` mantido em `v1.0.1.0`.
- 2027-01-01: Discos inteiros, unidades externas e permissões por item (`bindnet-backend`, `bindnet-desktop`,
  `bindnet-android`). `removable` já existia na oferta e passa a ir preenchido; um nó antigo ignora-o e mostra uma pasta
  por aceitar. As permissões são locais: um nó antigo só vê um 403 com a explicação. Rota assinada nova só para o
  celular. Sem subir o mínimo: `MIN_COMPATIBLE` mantido em `v1.0.1.0`.
- 2026-12-31: Consulta das categorias de conteúdo pelo índice (`bindnet-backend`): só muda a leitura local. Sem impacto no protocolo
  entre nós; `MIN_COMPATIBLE` mantido em `v1.0.1.0`.

- 2026-12-31: Capturas de ecrã durante uma sessão e teclas do sistema na projeção (`bindnet-remote`): nenhuma
  moldura nem campo novo. A imagem passa a ir quando se copia, e quem tem o ecrã de um nó aberto aceita-a sem a
  pedir; um par antigo recusa-a e fica como antes. As teclas vão pelo `KEY` de sempre. Sem subir o mínimo:
  `MIN_COMPATIBLE` mantido em `v1.0.1.0`.

- 2026-12-31: Listas de bloqueio em ficheiro (passo 2 da saída do PostgreSQL), desligadas por omissão: só muda como
  o `backend` entrega as listas ao `dns-provider` do mesmo computador. Sem impacto no protocolo entre nós;
  `MIN_COMPATIBLE` mantido em `v1.0.1.0`.

- 2026-12-31: Base embutida no `backend` (passo 1 da saída do PostgreSQL), desligada por omissão: só muda onde a
  área SNX se guarda neste computador. Sem impacto no protocolo entre nós; `MIN_COMPATIBLE` mantido em `v1.0.1.0`.

- 2026-12-31: Área de transferência em cadeia A → B → C (`bindnet-remote`, `src/hub/clipboard`): B pede o
  copiado em C antes de responder a A e reenvia a C o que A lhe traz, com as molduras de sempre (`CLIPBOARD`,
  `CLIPBOARD_REQUEST`, `OFFER`). Basta B ter a correção; com A antigo, uma resposta de C mais lenta que o prazo
  dele (5 s no texto, 10 s em ficheiros e imagem) só lhe chega no pedido seguinte. `MIN_COMPATIBLE` mantido em `v1.0.1.0`.

- 2026-12-31: Ritmo de envio da imagem em redes estreitas (`bindnet-remote`,
  `p2p/src/quic/rhythm`): só muda quanto cada lado põe em trânsito; sem molduras, campos nem
  rotas novas. Um Bindnet com e outro sem a correção falam como antes. `MIN_COMPATIBLE`
  mantido em `v1.0.1.0`.

- 2026-12-31: Corrigida a "Cast" viva-mas-morta no ecrã do Windows (`bindnet-remote`,
  `src/screen/win/run.rs`'s `share_source()`): ao morrer com um erro fatal fora da família
  DEVICE_REMOVED/DEVICE_RESET/DEVICE_HUNG, a função ficava presa num
  `std::future::pending().await` em vez de largar o canal, por isso `runner::run()`
  (`src/screen/cast/runner.rs`) nunca via `media.recv()` devolver `None` e a `Cast`
  (`src/screen/cast/mod.rs`) nunca se limpava de `live` — um pedido novo com os mesmos
  parâmetros juntava-se à captura morta em vez de abrir uma nova. Agora a função devolve-se a
  si própria nesse caso, largando `output` de facto. Teste novo a nível de `Casts`/`runner`
  (`src/screen/cast/tests/fatal.rs`) confirma que, depois de uma captura morrer assim, um
  pedido novo abre uma captura nova. A recuperação de DEVICE_REMOVED/RESET/HUNG (dentro de
  `video()`/`play()`) não passa por este caminho e continua intacta. Ciclo de vida interno da
  captura deste processo, sem tocar em `src/wire`/`src/tunnel`/`src/bulk`. **MIN_COMPATIBLE
  mantido em `v1.0.1.0`**, sem impacto no protocolo entre nós.
- 2026-12-31: Novo atalho da bandeja (`bindnet-desktop`) para silenciar o som enviado durante
  uma projeção ativa, reutilizando a rota `/remote-control/sound` e o tipo `Sound` já
  existentes — sem campo nem rota nova; esconde-se sozinho num Bindnet sem esta função
  (`sound == nil`). Sem impacto no protocolo entre nós; `MIN_COMPATIBLE` mantido em `v1.0.1.0`.
- 2026-12-31: Um monitor "a projetar" outro nó (`bindnet-remote`, "Projetar neste monitor")
  ganhou vizinho correto na grelha local (`hub::pilot::targets::{borders,neighbours}` e
  `hub::pilot::travel::leave_home`, novo campo `Pilot::projected`): a margem de arrastar
  ficheiros/janelas e a saída real do rato por essa borda passam a levar sempre ao nó projetado,
  nunca ao que a grelha de KVM diria sem a projeção (mesmo havendo lá um vizinho real). Sem
  impacto no protocolo entre nós: é só como este computador decide, localmente, qual nó fica em
  cada borda sua — não há moldura, campo nem rota nova entre dois Bindnets. `MIN_COMPATIBLE`
  mantido em `v1.0.1.0`.
- 2026-12-31: Largar uma pasta inteira na janela de ecrã externo/projeção (`bindnet-remote`,
  `drop.html`+`upload.rs`) passa a ser aceite, em vez de recusado; cada ficheiro dela segue com o
  caminho relativo num cabeçalho novo (`X-Relative-Path`, local ao agente, nunca sai da máquina
  tal qual) e chega ao outro nó dentro do campo `name` de sempre do `FileNotice` (`src/bulk`/
  `src/wire`) - sem campo novo na moldura, só pastas sanitizadas (sem `..`, sem absolutos) juntas
  ao nome por `/`. Um nó mais antigo que receba isto continua a só guardar o nome, como sempre
  (`hub::files::receiver` já cortava para o nome só; agora sanitiza por nível em vez de cortar,
  mas um nome sem `/` sai igual a antes). Um nó mais antigo a enviar nunca manda `/` no nome, por
  isso um nó novo não muda nada ao recebê-lo. Aditivo nos dois sentidos; `MIN_COMPATIBLE` mantido
  em `v1.0.1.0`.
- 2026-12-31: Migração da base de dados, Fase 0 (transação por ciclo na amostragem do hotspot, rotas de
  descoberta só gravadas quando mudam, `.env` mínimo do `dns-provider`). Persistência local, nunca o protocolo
  entre nós; `MIN_COMPATIBLE` mantido em `v1.0.1.0`.
- 2026-12-31: Rasto auditável da retenção automática das cópias de segurança (`backup_pruned`, quando apaga
  cópias antigas). O restauro já estava coberto; não há remoção manual no painel. Só o rasto interno deste
  computador; `MIN_COMPATIBLE` mantido em `v1.0.1.0`.
- 2026-12-31: Rasto auditável do controle remoto/ecrã externo/câmara e micro do telefone (acordo, senha/PIN,
  início e fim de sessão). Só o rasto interno deste computador (`internal/trace`); nada entre nós. `MIN_COMPATIBLE`
  mantido em `v1.0.1.0`.
- 2026-12-30: bancada sintética do atraso do som (bindnet-remote), só código de teste, sem mudança de comportamento. `MIN_COMPATIBLE` mantido em `v1.0.1.0`.
- 2026-12-30: Rotas do painel para o router do cliente (fase 2, `/api/router/*`: credenciais, clientes, filtro por
  MAC, bloqueio por firewall) e a página correspondente no frontend. Só painel↔backend, nunca mensagens entre nós.
  `MIN_COMPATIBLE` mantido em `v1.0.1.0`.
- 2026-12-30: Mapa completo da malha com interruptor próprio por celular (`offer_mesh`, opcional, segue `offer_all`
  quando ausente). Só muda o painel e a decisão do backend; nada de novo em mensagens entre nós. `MIN_COMPATIBLE`
  mantido em `v1.0.1.0`.
- 2026-12-30: aviso de atualização. Capacidade opcional `away` e moldura `AWAY` (77), enviada só a quem a anunciou.
  `MIN_COMPATIBLE` mantido em `v1.0.1.0`.
- 2026-12-30: alteração de um acordo em vigor. Campo opcional `replaces` no pedido e `kept` na resposta; sem eles
  (um lado antigo) o pedido substitui o acordo, como antes. «Repor a sessão» passa a ser por nó, só local; a rota
  `PUT /api/remote-control/restore` passa a `…/restore/{id}` (painel do mesmo pacote). `MIN_COMPATIBLE` mantido em
  `v1.0.1.0`.
- 2026-12-30: abrir pastas pela janela; só local (`MIN_COMPATIBLE` mantido em `v1.0.1.0`).
- 2026-12-30: depuração do celular pedida pelo computador. Campo opcional `adb` no `HELLO` do celular e molduras
  novas 74 e 75, enviadas só a quem o anunciou; um lado antigo não recebe nada disto. `MIN_COMPATIBLE` mantido em
  `v1.0.1.0`.
- 2026-12-30: no Windows, pastas montadas fora da pasta pessoal ou numa letra de unidade; só local, sem impacto no
  protocolo entre nós (`MIN_COMPATIBLE` mantido em `v1.0.1.0`).
- 2026-12-30: imagem copiada entre computadores. Capacidade nova `can.copies_images` no `HELLO` e campo opcional
  `image` no `clip` do `OFFER`, enviado só a quem a anuncia: um nó antigo não recebe nada disto.
  `MIN_COMPATIBLE` mantido em `v1.0.1.0`.
- 2026-12-30: o instalador do Windows passa a trazer o WinFsp; sem impacto no protocolo entre nós
  (`MIN_COMPATIBLE` mantido em `v1.0.1.0`).
- 2026-12-30: registos no agente para diagnosticar o rato que não passa; sem impacto no protocolo entre nós
  (`MIN_COMPATIBLE` mantido em `v1.0.1.0`).
- 2026-12-30: junção dos ramos no `main` (túneis: janelas anunciadas menores com várias ligações; sondagem de caminho
  morto). Sem mensagens novas entre nós; `MIN_COMPATIBLE` mantido em `v1.0.1.0`.
- 2026-12-30: cópia temporária recuperável (tabelas `trace_copies` e `trace_copy_config`, rotas `/api/trace/copies`, só com
  sessão do painel). Sem impacto no protocolo entre nós; `MIN_COMPATIBLE` mantido em `v1.0.1.0`.
- 2026-12-29: base do rasto auditável (tabela `mesh_trace` e rotas `/api/trace`, só com sessão do painel). Sem impacto no
  protocolo entre nós; `MIN_COMPATIBLE` mantido em `v1.0.1.0`.
- 2026-12-29: ensaio local do arrasto no Windows (`drag-probe`). Sem impacto no protocolo entre nós; `MIN_COMPATIBLE`
  mantido em `v1.0.1.0`.
- 2026-12-29: largar ficheiros na borda. Capacidade nova `can.drops` no `HELLO` e campo opcional `dropped` no lote de
  ficheiros, enviado só a quem a anuncia: um nó antigo não recebe nada disto. `MIN_COMPATIBLE` mantido em `v1.0.1.0`.
- 2026-12-29: janela solta, registo das recusas e corrida na largada no Windows. Sem impacto no protocolo entre nós;
  `MIN_COMPATIBLE` mantido em `v1.0.1.0`.
- 2026-12-29: voltar a perguntar ao retomar, fase 2 (agente). Campo opcional `boot` no `HELLO`; um computador visitado
  usa o `gate` que os celulares já usam e aceita `UNLOCK` (mensagens que já existiam). Um nó antigo ignora o `boot` e,
  visitando um novo com a regra ligada, pede o PIN como a um celular. Desligada, nada muda. `MIN_COMPATIBLE` mantido
  em `v1.0.1.0`.
- 2026-12-29: voltar a perguntar ao retomar, fase 1 (backend, desligada). Só rotas novas do painel e do programa e um
  campo opcional `session` na configuração local do agente; entre nós nada muda. `MIN_COMPATIBLE` mantido em `v1.0.1.0`.
- 2026-12-28: ID do Bindnet. Calcula-se do fingerprint que `/discover/info` já dá, por isso um nó antigo também se
  encontra pelo ID. `/discover/info` deixa de enviar `gateway` (campo opcional): um nó antigo que o encontre na busca
  pede pela rede local e recebe o gateway na sincronização assinada. `MIN_COMPATIBLE` mantido em `v1.0.1.0`.
- 2026-12-28: janelas de administrador no Windows. Capacidade opcional `hears_blocked` no `HELLO` e moldura
  `BLOCKED` (72), só enviada a quem a anuncia; um nó antigo recebe só o `SENT_HOME` de sempre. `MIN_COMPATIBLE`
  mantido em `v1.0.1.0`.
- 2026-12-28: estado da janela do monitor extra. Capacidade opcional `window_state` no `HELLO` (Windows) e campo
  opcional `window` no `VIEW_INFO`, só enviado a quem a anuncia. `MIN_COMPATIBLE` mantido em `v1.0.1.0`.
- 2026-12-28: largar ficheiros numa janela do ecrã usa o envio de ficheiros de sempre (`OFFER`/`CHUNK`); as molduras
  novas só passam entre o agente e a janela do mesmo computador. Sem impacto entre nós; `MIN_COMPATIBLE` mantido em
  `v1.0.1.0`.
- 2026-12-28: copiar e colar ficheiros passa a ter permissão própria, desligada por omissão (coluna
  `clipboard_files`, campo `clipboardFiles` entre painel, backend e agente; nada de novo entre nós). Ausente =
  desligado. `MIN_COMPATIBLE` mantido em `v1.0.1.0`.
- 2026-12-28: janela solta ligada ao agente. Capacidades opcionais `windows` e `window_source` no `HELLO` e moldura
  `WINDOW_OPEN` (70), só enviada a quem anuncia `windows`. `MIN_COMPATIBLE` mantido em `v1.0.1.0`.
- 2026-12-28: capacidade opcional `window_resizes` e moldura `WINDOW_RESIZE` (71), só enviada a quem a anuncia.
  `window_source` passa a anunciar-se no Linux só com GNOME 50 e autorização direta. `MIN_COMPATIBLE` mantido em
  `v1.0.1.0`.
- 2026-12-28: com a localização desligada, `/discover/info` só responde a pedidos assinados por um emparelhamento
  ativo (antes bastava omitir `?scan=1`); o `dns-provider` passa a assinar essa consulta, com os cabeçalhos que
  `/discover/routes` já usa. Um nó atualizado continua a falar com os antigos, e um antigo com um atualizado que tenha
  a localização ligada. **Exceção:** um `dns-provider` anterior a esta alteração deixa de aprender as rotas de um nó
  atualizado com a localização desligada; atualizar os dois lados. `MIN_COMPATIBLE` mantido em `v1.0.1.0`: não pode
  passar a `VERSION` atual e só filtra a busca, onde um nó escondido não aparece.
- 2026-12-28: com a localização desligada, `GET /api/mesh/pairing/identity` e a resposta a
  `POST /api/mesh/pairing/inbox` deixam de levar `nodeName`. Quem pede mostra o endereço até à aceitação, que
  continua a levar o nome; um computador anterior mostra o par sem nome até lá. O app Android trata o nome como
  opcional (mostra «este computador» e o endereço). Sem quebra; `MIN_COMPATIBLE` mantido em `v1.0.1.0`.
- 2026-12-28: área de transferência de ficheiros. Capacidade nova `copies_files` no `HELLO` (Linux e Windows) e campo
  opcional `clip` (`batch`, `entry`) na `FileNotice` da moldura `OFFER`, enviado só a quem a anuncia; quem não a
  anuncia continua a receber só texto. `MIN_COMPATIBLE` mantido em `v1.0.1.0`.
- 2026-12-28: regras NRPT no Windows (serviço `BindnetNames`), reabertura do programa depois de instalar
  (Windows e Linux) e registos locais no Windows. Lê a base local e configura só o próprio computador; não
  muda rotas, mensagens nem campos entre nós. `MIN_COMPATIBLE` mantido em `v1.0.1.0`.
- 2026-12-28: o rato físico passa à frente do ponteiro remoto (moldura `SENT_HOME` e campo `yields`, aditivos). `MIN_COMPATIBLE` mantido em `v1.0.1.0`.

- 2026-12-28: por decisão do operador, deixa de se suportar versões anteriores à atual: não há obrigação de continuar a falar com versões obsoletas. `MIN_COMPATIBLE` alterado de `v0.1.0.0` para `v1.0.1.0`.
- 2026-12-28: o app Android e o programa de computador destacam os nós com sessão e deixam encerrá-la; só interface, com o fim de sessão que já existia, sem impacto no protocolo entre nós. `MIN_COMPATIBLE` mantido em `v0.1.0.0`.
- 2026-12-28: o monitor extra é reposicionado quando o ladrilho muda na grelha; comportamento local do agente, sem impacto no protocolo. `MIN_COMPATIBLE` mantido em `v0.1.0.0`.
- 2026-12-28: a célula da grelha oferece também os nós com sessão só no outro sentido; muda o painel, sem impacto no protocolo. `MIN_COMPATIBLE` mantido em `v0.1.0.0`.
- 2026-12-28: o Shift direito de um Windows passa a ser enviado; correção local na leitura do teclado, sem impacto no protocolo. `MIN_COMPATIBLE` mantido em `v0.1.0.0`.
- 2026-12-28: a borda volta a passar o rato quando um envio de imagem acaba sozinho; comportamento local do agente, sem impacto no protocolo. `MIN_COMPATIBLE` mantido em `v0.1.0.0`.
- 2026-12-28: correções no Windows nativo (registo do agente de controlo e reinstalação da mesma versão).
  Nada muda entre Bindnets; `MIN_COMPATIBLE` mantido em `v0.1.0.0`.
- 2026-12-28: o separador que partilha diz ao backend quando não consegue responder
  (`POST /api/files/relay/shares/{id}/refuse`, rota de painel). Nada passa entre Bindnets; sem impacto no
  protocolo entre nós; `MIN_COMPATIBLE` mantido em `v0.1.0.0`.
- 2026-12-28: emparelhar e ligar pelo «Endereço P2P» (UDP, QUIC com ALPN `bindnet-meet/1`). É um canal novo, à
  parte dos que existem; as mensagens de emparelhamento são as mesmas. Um Bindnet antigo não atende e a procura
  acaba com aviso; pelos outros canais nada muda. `MIN_COMPATIBLE` mantido em `v0.1.0.0`.
- 2026-12-28: a pasta partilhada por link acompanha o disco (rota de painel `PUT /api/files/relay/shares/{id}`
  e campos novos entre o painel, o backend e a página do link). Nada passa entre Bindnets; sem impacto no
  protocolo entre nós; `MIN_COMPATIBLE` mantido em `v0.1.0.0`.
- 2026-12-28: oferta de «todos» entre computadores. Sem impacto no protocolo: a resposta de estado leva os nomes
  expostos nesse momento, e uma oferta ligada pode vir vazia. `MIN_COMPATIBLE` mantido em `v0.1.0.0`.
- 2026-12-28: a firewall do macOS autoriza o `backend` (ligações diretas entre nós por UDP). Só firewall
  local, sem impacto no protocolo entre nós; `MIN_COMPATIBLE` mantido em `v0.1.0.0`.
- 2026-12-28: porta 8531 aberta à sub-rede local em qualquer perfil no Windows, e regra equivalente no Linux e
  no macOS sem Docker. Só firewall local: mesmo pedido e mesmos campos. Sem impacto no protocolo entre nós;
  `MIN_COMPATIBLE` mantido em `v0.1.0.0`.
- 2026-12-28: instaladores sem Docker para Linux e macOS. Os mesmos serviços, rotas e campos; no macOS o
  DNS escuta num só socket e responde só a este computador e às redes ligadas. Sem impacto no protocolo
  entre nós; `MIN_COMPATIBLE` mantido em `v0.1.0.0`.
- 2026-12-28: nós que só se alcançam num sentido. Aditivo: campo opcional `seen` no estado assinado, rotas
  `GET /_bindnet/pairing/announce`, `/<id>/announce` e `/<id>/reverse` (com `Upgrade`). Um nó antigo responde
  404: quem está atrás de um NAT continua sem ser alcançado por ele, e o resto fica como estava.
  `MIN_COMPATIBLE` mantido em `v0.1.0.0`.
- 2026-12-28: voltar a entrar num celular de ecrã apagado. Aditivo: campo opcional `gate` no `HELLO` e molduras
  `UNLOCK` (123) e `UNLOCKED` (124). Um programa anterior vê `accepts` falso e não controla até o ecrã ser aceso no celular; um app
  anterior não fecha a entrada. `MIN_COMPATIBLE` mantém-se em `v0.1.0.0`.
- 2026-12-28: o celular diz o que lhe falta para ser controlado. Aditivo: campo opcional `lacks` no `HELLO`; um
  programa antigo ignora-o, e um app antigo não o manda e nada se mostra. `MIN_COMPATIBLE` mantido em `v0.1.0.0`.
- 2026-12-28: o rato só sai de um ecrã pelos lados com outro ecrã na grelha. Sem impacto no protocolo entre
  nós: decide-o só o computador que controla. `MIN_COMPATIBLE` mantido em `v0.1.0.0`.
- 2026-12-27: caminhos entre nós e pastas do celular. Aditivo: cabeçalho de resposta `X-Bindnet-Final` (uma
  recusa que vale por qualquer caminho; sem ele tenta-se o caminho seguinte) e `421` numa pasta recusada só
  pelo meio. Dentro do computador: pergunta `4` na entrada do agente, `asks` na configuração dele e `hearing` e
  `bridges` no estado; com um agente antigo a pasta de um celular é recusada por ali e o resto fica como
  estava. `MIN_COMPATIBLE` mantido em `v0.1.0.0`.
- 2026-12-27: pastas do computador no app Android. Rota nova, só para celulares
  (`GET /api/mesh/pairing/{id}/folders`); o resto usa o acordo e o protocolo das
  pastas sem mudar campos. Um computador sem ela responde e o app pede para o
  atualizar; `MIN_COMPATIBLE` mantido em `v0.1.0.0`.
- 2026-12-27 — placas do celular (câmara e micro no computador): molduras novas 90 a 95 numa sessão própria na porta 8533, rota assinada nova `/api/mesh/pairing/{id}/devices` e campo `cards` na configuração do agente, tudo opcional. Um Bindnet antigo responde 404 e o app pede que se atualize o computador; um agente antigo ignora `cards` e recusa o aperto de mão; um app antigo não mostra o pedido. Sem quebra; `MIN_COMPATIBLE` mantido em `v0.1.0.0`.
- 2026-12-27 — app: ferramentas Slides, Média e Ditar, e gravação de áudio e ecrã. Usam as teclas, o texto e o envio de ficheiros que já existiam. Sem impacto no protocolo entre nós; `MIN_COMPATIBLE` mantido em `v0.1.0.0`.
- 2026-12-27 — avisos do celular no computador: rota assinada nova `/api/mesh/pairing/{id}/notices`, rotas do painel `/api/phone-notices` e campo opcional `notices` em `GET /api/mesh/pairing/{id}/files/shared` (só para celulares). Um app antigo ignora o campo; um computador antigo não o envia, e o app não lhe manda nada e pede que se atualize; um programa de computador novo com um Bindnet antigo recebe 404 e não mostra nada. Sem quebra; `MIN_COMPATIBLE` mantido em `v0.1.0.0`.
- 2026-12-27: câmara no app Android. Usa o envio de ficheiros de sempre, sem mudar
  rotas, campos nem mensagens; `MIN_COMPATIBLE` mantido em `v0.1.0.0`.
- 2026-12-27: navegação e temas novos no app Android. Só interface, sem mudar rotas,
  campos nem mensagens; `MIN_COMPATIBLE` mantido em `v0.1.0.0`.
- 2026-12-27: painel, app Android e janela do Linux redesenhados; rotas novas só de
  leitura para o painel (históricos) e migração `20261227230000_panel_history`.
  Sem impacto no protocolo entre nós; `MIN_COMPATIBLE` mantido em `v0.1.0.0`.
- v1.0.1.0 (primeiro registo): `version` e `minCompatible` anunciados em
  `/discover/info`; o canal direto do emparelhamento passou a entrar pelo
  nginx (`http://IP:80/_bindnet/pairing`, `Host` `mesh-direct.bindnet.internal`)
  em vez de `IP:8090` (um Bindnet sem o site `bindnet-mesh-direct` não atende
  este canal). MIN_COMPATIBLE: definido inicialmente em v1.0.1 e corrigido
  para v0.1.0.0, a versão que as instalações realmente correm (as etiquetas
  das imagens eram `v0.1.0`); com `v1.0.1` cada nó ficava abaixo do próprio
  mínimo e a busca não listava ninguém.
- v1.0.1.0 (localização): `GET /discover/info?scan=1` (o pedido da busca) passa
  a responder 404 quando o nó desligou a localização (`DISCOVER_VISIBLE`), e os
  pedidos de emparelhamento deixam de anunciar `channels`. Aditivo: quem
  consulta sem `scan` (vizinhos emparelhados) e versões antigas continuam a
  funcionar. Sem quebra; MIN_COMPATIBLE: mantido em v0.1.0.0.
- v1.0.1.0 (serviços do emparelhamento): `PUT /api/mesh/pairings/{id}/offer`
  é só do painel local e a oferta nova segue pelos campos que o `status`
  assinado já trazia (`offerEnabled`, `offerServices`); apagar registos
  inativos é local. Sem impacto no protocolo entre nós; MIN_COMPATIBLE:
  mantido em v0.1.0.0.
- v1.0.1.0 (exposição mínima e canais voláteis): o pedido de emparelhamento
  passa a levar um único caminho de resposta (sem os outros canais nem o
  gateway num pedido direto; a CA e a porta de descoberta continuam, pois os
  recetores existentes as exigem); canais e CA seguem depois de aceite no
  `status` assinado, cuja resposta passa a ser assinada; nova rota pública
  `GET /api/mesh/pairing/identity`; um 4xx só revoga se a identidade do canal
  conferir; re-localização por fingerprint. Aditivo: um Bindnet antigo
  ignora os campos novos, e respostas de `status` sem assinatura (antigos)
  continuam a valer só pelo estado, sem aproveitar canais nem CA. Efeito
  com um Bindnet antigo: não é revogado por um 4xx (não tem `/identity`).
  Sem quebra; MIN_COMPATIBLE: mantido em v0.1.0.0.
- v1.0.1.0 (reforço de canal): `manual_channels` e as rotas
  `POST|DELETE /api/mesh/pairings/{id}/channels` são locais do painel; o teste
  do canal usa o `status` assinado que já existe. Sem impacto no protocolo
  entre nós; MIN_COMPATIBLE: mantido em v0.1.0.0.
- v1.0.1.0 (modo da malha): `MESH_MODE` e o seu efeito são locais
  (authorize, túneis, consulta de rotas); entre nós só muda o que já existia
  (oferta vazia no `status`, lista vazia em `/discover/routes`). Sem impacto no
  protocolo; MIN_COMPATIBLE: mantido em v0.1.0.0.
- v1.0.1.0 (repartilha, política): campo opcional `offerReshare` no pedido,
  aceitação e `status`. Um Bindnet antigo ignora-o e um novo trata a ausência
  como «sem repartilha» (o mais restritivo): sem quebra. MIN_COMPATIBLE:
  mantido em v0.1.0.0.
- v1.0.1.0 (canal funcional): rota local do painel que usa o `status`
  assinado existente; sem impacto no protocolo. MIN_COMPATIBLE: mantido em
  v0.1.0.0.
- v1.0.1.0 (celular Android): campo opcional `mobile` no pedido; rotas novas
  `/accept`, `/certificate`, `/portal*` e `/vpn*` só para celulares, e a descarga do app em
  `/_bindnet/app/`; o site direto passa a
  responder também em 443 com `X-Bindnet-Host`. O pedido começado no
  computador vai só ao app (porta 8532 do celular) e usa as mensagens de pedido e
  aceitação que já existiam. `offerAll` é local: ao par
  segue a lista de nomes já expandida. Um Bindnet antigo ignora o que não
  conhece e continua a emparelhar; um celular precisa de um computador com esta
  versão. Sem quebra entre computadores; MIN_COMPATIBLE: mantido em v0.1.0.0.
- v1.0.1.0 (ficheiros e QR do celular): os celulares usam as rotas `/files/*`
  que já existiam entre pares; só para eles a lista traz `sent` e `fetched`. O
  convite do QR (computador → app) ficou mais curto e o app lê os dois formatos.
  O desenho do QR, a busca com várias voltas e o ecrã de ficheiros refeito não
  mudam nenhuma mensagem.
  Sem impacto entre computadores; MIN_COMPATIBLE: mantido em v0.1.0.0.
- v1.0.1.0 (ficheiros da malha com celulares): rotas novas `/files/nodes*`,
  `/files/phones` e `/files/visibility`, e o parâmetro `to` em `PUT /files/inbox`,
  que só entra na assinatura quando existe (sem ele, assina-se o mesmo de antes).
  Um computador antigo responde 404 em `/files/phones`: não lhe aparecem celulares
  e nunca recebe `to`. O resto entre computadores não muda, sem quebra;
  MIN_COMPATIBLE: mantido em v0.1.0.0.
- v1.0.1.0 (programa de computador e Bindnet sem Docker): o programa usa rotas do
  painel que já existiam e a versão sem Docker corre os mesmos serviços. Nenhuma
  mensagem entre nós muda; sem impacto; MIN_COMPATIBLE: mantido em v0.1.0.0.
- v1.0.1.0 (limite no login do painel e PostgreSQL fora da `dbnet`): só mudam o
  login do administrador e a rede do banco. Nenhuma mensagem entre nós muda; sem
  impacto; MIN_COMPATIBLE: mantido em v0.1.0.0.
- v1.0.1.0 (disponibilidade e substituição de sites pela API de integração): rota nova
  `/sites/availability` e campo opcional `replace`, só entre o Bindnet e as aplicações
  integradas. Nenhuma mensagem entre nós muda; sem impacto; MIN_COMPATIBLE: mantido em
  v0.1.0.0.
- v1.0.1.0 (pesquisa e filtros nos sites do Nginx): só muda a tela do painel;
  sem impacto; MIN_COMPATIBLE: mantido em v0.1.0.0.
- v1.0.1.0 (tabela `mesh_ssh_gateway` em falta e mensagem de 502 no programa de
  computador): repõe uma tabela local e muda um texto; sem impacto;
  MIN_COMPATIBLE: mantido em v0.1.0.0.
- v1.0.1.0 (ícone da janela do programa de computador): só muda a janela local; sem
  impacto; MIN_COMPATIBLE: mantido em v0.1.0.0.
- v1.0.1.0 (notificações com resposta no app Android): usa as rotas de ficheiros e
  de emparelhamento que já existiam, só consulta mais vezes; sem impacto;
  MIN_COMPATIBLE: mantido em v0.1.0.0.
- v1.0.1.0 (app Android fora dos recentes enquanto ligado): só muda o app; sem
  impacto; MIN_COMPATIBLE: mantido em v0.1.0.0.
- v1.0.1.0 (controle remoto): rota nova e opcional
  `POST|GET /api/mesh/pairing/{id}/control` e ligação direta entre agentes na porta
  8533. Um Bindnet sem ela responde 404 e o painel diz que o outro não tem controle
  remoto; emparelhamento, serviços e ficheiros não mudam. Sem quebra;
  MIN_COMPATIBLE: mantido em v0.1.0.0.
- v1.0.1.0 (rede interna SNX e qualidade da imagem remota): serviço, rotas do
  painel e tabelas locais; o formato entre agentes não muda. Sem impacto no
  protocolo entre nós; MIN_COMPATIBLE: mantido em v0.1.0.0.
- v1.0.1.0 (Bluetooth no celular e controle remoto na bandeja): o app passa a usar o
  endereço Bluetooth que o agente já anunciava; o formato não muda e um computador
  antigo continua por rede e USB. A bandeja usa rotas que já existiam. Sem quebra;
  MIN_COMPATIBLE: mantido em v0.1.0.0.
- v1.0.1.0 (senha de acesso remoto): o campo `proof` do pedido e a resposta `accepted`
  são opcionais. Um computador antigo ignora a prova e o pedido fica por aceitar; um
  nó antigo não a envia e segue o fluxo de sempre. Migração só acrescenta
  `mesh_remote_password`. Sem quebra; MIN_COMPATIBLE: mantido em v0.1.0.0.
- v1.0.1.0 (monitor extra): o pedido de imagem ganha `height` e `extend`, opcionais. Um
  computador antigo ignora-os e mostra o ecrã principal, como antes. Sem quebra;
  MIN_COMPATIBLE: mantido em v0.1.0.0.
- v1.0.1.0 (monitor extra pedido no computador): moldura nova `SHOW_MONITOR` (46) no
  canal direto. Quem não a conhece ignora-a e nada acontece. Sem quebra;
  MIN_COMPATIBLE: mantido em v0.1.0.0.
- v1.0.1.0 (monitor extra com o celular controlado): o clique no computador autoriza o
  monitor extra e abre o app por adb (extra `monitor`). Um app antigo abre só a página
  inicial. Sem quebra; MIN_COMPATIBLE: mantido em v0.1.0.0.
- v1.0.1.0 (monitor extra na bandeja e borda): só interface e agente locais, sem mudança
  entre nós. Sem quebra; MIN_COMPATIBLE: mantido em v0.1.0.0.
- v1.0.1.0 (ajustes de atraso): prioridades e opções do descodificador, sem mudança no
  protocolo. Sem quebra; MIN_COMPATIBLE: mantido em v0.1.0.0.
- 2026-12-26 — três sessões por emparelhamento (serviços, ecrã externo,
  controle) e senhas centrais: rota nova e opcional
  `/api/mesh/pairing/{id}/display` (um Bindnet antigo responde 404). A validade
  dos serviços só muda o que o `status` já anunciava. Um pedido sem serviços em
  nenhum sentido (só sessões) é guardado por um Bindnet antigo, mas ele não o
  deixa aceitar: é uma função nova, não parte nada do que já havia.
  `MIN_COMPATIBLE` mantido em `v0.1.0.0`.
- 2026-12-26 — captura do monitor extra (só no computador que a faz; sem alteração de protocolo nem de dados): `MIN_COMPATIBLE` mantém-se `v0.1.0.0`.
- 2026-12-26 — `pointerSpeed` nos acordos (coluna `pointer_speed` com valor por defeito; agentes antigos ignoram o campo, e sem ele o valor é 0 = automática) e ajustes do canal Bluetooth sem mudança de protocolo: `MIN_COMPATIBLE` mantém-se `v0.1.0.0`.
- 2026-12-27 — grelha de ecrãs (colunas `cell_x`/`cell_y`, campos `x`/`y`/`monitorSide` entre painel e agente local): a navegação usa as mesmas molduras ENTER/LEAVE, sem impacto no protocolo entre nós. `MIN_COMPATIBLE` mantém-se `v0.1.0.0`.
- 2026-12-27 — ecrãs por monitor (coluna `screen_cells`): `HELLO` ganha `screens` e `ENTER` um 4.º byte, ambos opcionais e só usados com quem os anuncia: sem quebra. `MIN_COMPATIBLE` mantém-se `v0.1.0.0`.
- 2026-12-27 — ladrilhos largos (colunas `cell_w`/`cell_h`, campos `w`/`h`/`monitorX`/`monitorY`/`monitorW`/`monitorH` só entre painel e agente local) e janela nativa: sem impacto no protocolo entre nós. `MIN_COMPATIBLE` mantém-se `v0.1.0.0`.
- 2026-12-27 — serviços do celular por todos os canais (molduras 50 a 52, sessão própria na porta 8533 e segundo serviço Bluetooth): opcional; com um agente ou app antigo o aperto de mão é recusado e usa-se o caminho direto, sem quebra. `MIN_COMPATIBLE` mantém-se `v0.1.0.0`.
- 2026-12-27 — senha e velocidade definidas ao emparelhar (rotas só do painel; o pedido com senha entre nós é o que já existia) e app que reconhece logo o fim do emparelhamento (usa o `status` de sempre): sem impacto no protocolo entre nós. `MIN_COMPATIBLE` mantém-se `v0.1.0.0`.
- 2026-12-27 — sessões confirmadas no celular, «apenas a próxima sessão» (`minutes: -1`) e emparelhamento sem prazo próprio: as rotas e os campos são os mesmos. Um Bindnet antigo recusa `-1` (validade inválida) e aceita o resto. Um app antigo mostra o pedido mas não o sabe confirmar: tem de ser atualizado para o computador o controlar ou usar como ecrã. `MIN_COMPATIBLE` mantém-se `v0.1.0.0`.
- 2026-12-27 — meios por sessão (`offerMedia` no `status`, `control_media`/`display_media` no `HELLO`), agente pelo gateway (rota nova `/api/mesh/pairing/{id}/agent`; um Bindnet antigo responde 404 e fica-se pelos canais diretos) e som no monitor extra (a mesma moldura de som): campos opcionais, e quem não os anuncia conta como aceitando todos os meios. `MIN_COMPATIBLE` mantém-se `v0.1.0.0`.
- 2026-12-27 — correções de segurança (sessão do painel, origem dos pedidos no gateway, pedido recebido que não apaga o enviado, área de transferência e limites do agente): sem mudança no protocolo entre nós. `MIN_COMPATIBLE` mantém-se `v0.1.0.0`.
- 2026-12-27 — terminal no painel: a resposta que abre o SSH (`/api/mesh/pairing/{id}/ssh`) ganha dois cabeçalhos opcionais com a chave do gateway assinada. Um nó antigo ignora-os; sem eles, a pessoa confirma a impressão digital. O resto é o SSH de sempre. Sem quebra. `MIN_COMPATIBLE` mantém-se `v0.1.0.0`.
- 2026-12-27 — sessão do sistema mantida durante falhas curtas da rede e aviso de permissão em falta (o campo `error` que a informação da imagem já tinha): sem mudança no protocolo entre nós. `MIN_COMPATIBLE` mantém-se `v0.1.0.0`.
- 2026-12-27 — partilha para a área de transferência: parâmetro opcional `clip` em `PUT /files/inbox`, campo `clipboard` nas listas e rota `DELETE /files/shared/{id}`. Um nó antigo ignora a marca e recebe um ficheiro; um app antigo mostra-o como ficheiro. `MIN_COMPATIBLE` mantém-se `v0.1.0.0`.
- 2026-12-27 — projetar o som para vários nós: moldura nova `SPEAKER` (47), só enviada a quem anuncia `speaker` no `HELLO`, e rota `PUT /api/remote-control/sound` (só no painel). Um nó antigo não a anuncia e fica de fora. `MIN_COMPATIBLE` mantém-se `v0.1.0.0`.
- 2026-12-27 — senha do celular: `passwordProof` em `GET /control`, `/display` e `/devices` (com `askId`), e `passwordProof` aceite também em `POST /display`. Um app ou Bindnet antigo ignora-os e pede confirmação. `MIN_COMPATIBLE` mantém-se `v0.1.0.0`.
- 2026-12-27 — várias pessoas no mesmo computador: molduras `CROWD` (120) e `CURSORS` (121), só enviadas a quem anuncia `cursors` no `HELLO`, coluna `view_only` e campos `viewOnly`/`maxGuests` só entre painel e agente local. Um nó antigo controla como antes, sem cursor próprio. `MIN_COMPATIBLE` mantém-se `v0.1.0.0`.
- 2026-12-27 — histórico de sessões e «Encerrar tudo»: `sessions` só vai no estado do agente para o seu próprio Bindnet (opcional; sem ele não há registo) e o fim dos acordos usa a mensagem `end` de sempre. Um Bindnet sem as rotas novas responde 404 e a janela pede que se atualize. Sem impacto no protocolo entre nós; `MIN_COMPATIBLE` mantém-se `v0.1.0.0`.
- 2026-12-27 — avisos com o painel fechado (Web Push: rotas `/api/push*` só entre o navegador e o painel, tabelas próprias): sem impacto no protocolo entre nós. `MIN_COMPATIBLE` mantém-se `v0.1.0.0`.
- 2026-12-27 — vouchers com perfil e subscrição: `portal/redeem` do celular aceita `confirmSwitch` e a resposta ganha `conflict` e `subscriptionExpiresAt`, todos opcionais. Um app antigo resgata como antes e, se o voucher troca o perfil, recebe um texto a explicar (sem gastar o código); um computador antigo ignora `confirmSwitch`. Sem quebra. `MIN_COMPATIBLE` mantém-se `v0.1.0.0`.
- 2026-12-27 — fim da projeção avisado ao celular (`VIEW_STOP`, quadro já existente), célula que fica depois da sessão (só no painel e nas janelas), conteúdo entre computadores por TLS quando a CA do par é conhecida (sem ela segue como antes) e SHA-256 opcional no envio do celular: sem quebra. `MIN_COMPATIBLE` mantém-se `v0.1.0.0`.
- (formato de cada entrada nova) `vX: o que mudou no protocolo entre nós;
  quebra com versões < vY / sem quebra / sem impacto; MIN_COMPATIBLE: mantido
  em vA | alterado de vA para vB.`
- 2026-12-26 — healthchecks mais espaçados e saída mais cedo do Gradle parado: sem
  impacto no protocolo entre nós. `MIN_COMPATIBLE` mantido em `v0.1.0.0`.
- 2026-12-27: reorganização do backend e do Android em subpacotes, sem mudar rotas, campos nem mensagens. Sem impacto no protocolo entre nós; `MIN_COMPATIBLE` mantido em `v0.1.0.0`.
- 2026-12-27: serviços convertidos em submódulos (`services/bindnet-<serviço>`), com documentos de entrada próprios; só caminhos e documentação. Sem impacto no protocolo entre nós; `MIN_COMPATIBLE` mantido em `v0.1.0.0`.
- 2026-12-27 — segundo passo na entrada do painel (campos opcionais `code` e `passkey` em `/api/auth/login`, cabeçalho `Bindnet-Second-Step` na recusa): só entre o painel, o programa de computador e o seu backend. Um programa novo entra num backend antigo e um antigo entra num backend novo com o segundo passo desligado. Sem impacto no protocolo entre nós; `MIN_COMPATIBLE` mantido em `v0.1.0.0`.
- 2026-12-27: publicar projetos em desenvolvimento (rotas novas `/api/projects`, só do painel e do programa de computador; tabela nova `dev_projects`). Um programa novo com um Bindnet antigo recebe 404 e pede para o atualizar; um programa antigo ignora a função. Sem impacto no protocolo entre nós; `MIN_COMPATIBLE` mantido em `v0.1.0.0`.
- 2026-12-27 — repartilha A→B→C: campo opcional `relay` no `status` assinado e cabeçalhos `X-Bindnet-Relay-To` e `X-Bindnet-Relay-For`. Um Bindnet antigo ignora o campo e não o envia: no meio não repassa, e como dono não é repassado. Sem quebra. `MIN_COMPATIBLE` mantido em `v0.1.0.0`.
- 2026-12-27 — internet direta (`p2p`), apresentação pelo gateway e celular pelo app: meio novo nas listas (`control_media`, `display_media`, `offerMedia`; lista ausente = sem `p2p`), moldura nova `ROUTES` (140, ignorada por quem não a conhece), meio `4` no aperto de mão do canal direto (só entre quem o negociou), campo `shares_screen` no `HELLO` do app, campo `stun` no `control` e na configuração do agente, e cabeçalho `X-Bindnet-Media` no `status`. Um Bindnet antigo recusa a lista de meios inteira se vir um nome novo, por isso só recebe `p2p` quem o diz conhecer (ou o app, que ignora o nome); nada mais muda para ele. A rota `/agent` passa a abrir também com `p2p`, e um agente antigo recusa esse canal quando o gateway não é aceite. Um app antigo não anuncia `shares_screen` e continua só por cabo. Sem quebra; `MIN_COMPATIBLE` mantido em `v0.1.0.0`.
- 2026-12-27 — agente para macOS, som por cópia em Windows e macOS e acertos do celular pelo app: `VIEW_STOP` pode levar `{"extend":true}` (fim do monitor extra; versões antigas ignoram os dados), `HELLO` ganha `watching` e `ROUTES` ganha `flows`, todos opcionais (sem eles vale o comportamento anterior). O som usa a moldura `SPEAKER` já existente. Sem quebra; `MIN_COMPATIBLE` mantido em `v0.1.0.0`.
- 2026-12-27 — serviços, ficheiros e pastas entre computadores pela internet direta: rota nova `GET /api/mesh/pairing/{id}/services` (`Upgrade: bindnet-agent`; um Bindnet antigo responde 404 e continua-se pela rede local e pelo gateway) e sessão de serviços do agente também entre computadores, com as molduras `50` a `52` já existentes. `p2p` nos serviços só vale entre quem o anuncia em `offerMedia`. Num mesmo computador, o backend e o agente têm de ser ambos novos: com um deles antigo não há este caminho, e um acordo que só aceite `p2p` nos serviços fica sem nenhum. Sem quebra; `MIN_COMPATIBLE` mantido em `v0.1.0.0`.
- 2026-12-27: pastas partilhadas entre nós (rotas novas `/api/mesh/pairing/{id}/folders` e `/folder/{share}`). Sem quebra: um Bindnet antigo responde 404 e só a oferta falha. `MIN_COMPATIBLE` mantido em `v0.1.0.0`.
- 2026-12-27 — pastas: campo `gateway` e ação `route` no acordo entre nós, parte da função acima, que ainda não foi publicada. Sem quebra; `MIN_COMPATIBLE` mantido em `v0.1.0.0`.
- 2026-12-27 — pastas do celular: `offer` de um celular passa a ser aceite, campo opcional `mine` na lista e rota nova `GET /api/mesh/pairing/{id}/folders/calls`. Sem quebra: um backend antigo responde 403 à oferta e o app mostra-o; um app antigo ignora `mine`. `MIN_COMPATIBLE` mantido em `v0.1.0.0`.
- 2026-12-27 — TLS de ponta a ponta entre computadores em todos os meios: rotas novas `GET /_bindnet/sealed` e `GET /api/mesh/pairing/{id}/sealed`, cabeçalhos `X-Bindnet-Bound` e `X-Bindnet-Challenge`, e `X-Bindnet-Final` assinado para quem manda o desafio. Um Bindnet antigo continua pela rede local; **pelo gateway deixam de seguir** serviços, ficheiros, pastas e SSH entre um antigo e um novo, nos dois sentidos, com a mensagem de que é preciso atualizar (o gateway leria o conteúdo). O canal direto e o gateway só aceitam TLS 1.3: um Android 8 ou 9 pode perder a rede local. Emparelhar, avisos e rede local não mudam; `MIN_COMPATIBLE` mantido em `v0.1.0.0`.
- 2026-12-27 — consumo de memória e processador (estado do hotspot sem processos, listas de bloqueio compactas, CloverDB afinada): tudo interno a cada máquina; nenhum campo nem rota entre nós mudou. Sem impacto no protocolo entre nós; `MIN_COMPATIBLE` mantido em `v0.1.0.0`.
- 2026-12-27 — menos consumo, segunda parte (cache do DNS, fim do Redis, VPN ligada a pedido, menos processos no nginx): tudo interno a cada máquina; nenhum campo nem rota entre nós mudou. Instalar o `worker` antes do `backend`. Sem impacto no protocolo entre nós; `MIN_COMPATIBLE` mantido em `v0.1.0.0`.
- 2026-12-27 — cópias de segurança pelo KaxaFirme (capacidade `backup` e rotas `/api/integrations/v1/backup`, campo `permissions` no emparelhamento da aplicação): só entre o Bindnet e a aplicação integrada. Um KaxaFirme antigo ignora o campo e nada muda; um Bindnet antigo não pede a regra. Sem impacto no protocolo entre nós; `MIN_COMPATIBLE` mantido em `v0.1.0.0`.
- 2026-12-27 — ajustar acordos: ação nova `narrow` em `POST /{id}/control` e `/display`, que só reduz um acordo ativo. Um Bindnet antigo responde 400 e continua a mostrar os termos antigos, mas quem reduziu já não os cumpre. Acrescentar usa o `request` de sempre. As senhas deixam de se definir ao emparelhar (só o painel mudou). `MIN_COMPATIBLE` mantido em `v0.1.0.0`.
- 2026-12-27 — emparelhar: campo opcional `wish` no `POST /inbox` de um celular. Um Bindnet antigo ignora-o, e um app antigo não o envia: o pedido aparece então depois, como antes. `MIN_COMPATIBLE` mantido em `v0.1.0.0`.
- 2026-12-27 — PIN de acesso: campo opcional `near` na resposta e no `accept` de `/{id}/control` e `/display`, e no que o celular lê. A prova é a de sempre (`passwordProof`). Um nó antigo ignora `near` e não limita os meios, mas o outro lado limita-os e a ligação não passa pela internet; não conhece PIN, por isso só a senha o abre. `MIN_COMPATIBLE` mantido em `v0.1.0.0`.
- 2026-12-27 — campos opcionais `allow` (no `wish` de um celular) e `reason` (no `end` de `/{id}/control` e `/display`). Um Bindnet antigo ignora-os: volta a pedir confirmação do sentido que falta, e mostra «recusou o pedido» sem o motivo. Um app antigo não os envia. `MIN_COMPATIBLE` mantido em `v0.1.0.0`.
- 2026-12-28 — escolha de canal provada e mudança de canal sem parar a imagem: só `PING`/`PONG` e `VIDEO` de sempre, com os instantes das imagens a nunca recuar numa sessão. Um nó antigo responde às medidas como antes e mostra a imagem na mesma. Sem impacto no protocolo entre nós; `MIN_COMPATIBLE` mantido em `v0.1.0.0`.
- 2026-12-28 — canal por UDP com o celular: usa `UDP_OFFER` e `UDP_ANSWER`, que os computadores já trocavam entre si, e o campo `udp` do HELLO, que já anunciavam. Um app antigo não propõe e um computador que não o anuncie não recebe a proposta: nos dois casos fica tudo por TCP. Sem impacto no protocolo entre nós; `MIN_COMPATIBLE` mantido em `v0.1.0.0`.
- 2026-12-28 — Bindnet no Windows sem Docker: os mesmos serviços e rotas; endereços e caminhos passam a ser configuráveis, com os valores de antes por omissão. Sem impacto no protocolo entre nós; `MIN_COMPATIBLE` mantido em `v0.1.0.0`.
- 2026-12-28 — binários e instaladores gerados pelo `kaxf bin` em vez do make: só muda a forma de compilar. Sem impacto no protocolo entre nós; `MIN_COMPATIBLE` mantido em `v0.1.0.0`.
- 2026-12-28 — instalação e remoção do Bindnet sem Docker pelo KaxaFirme (`kxf-setup`, `kxf-remove`) e releases noutro repositório: só muda a instalação. Sem impacto no protocolo entre nós; `MIN_COMPATIBLE` mantido em `v0.1.0.0`.
- 2026-12-28 — primeiro arranque com assistente e domínio base escolhido (`dns_config.BASE_DOMAIN`): nenhuma rota, campo nem mensagem entre nós mudou, e cada nó continua a anunciar os seus próprios nomes, por isso nós com domínios diferentes interoperam. O app e o programa de computador antigos entram pelo endereço que já guardaram; o programa sugere `admin.bindnet.local.com` e num Bindnet novo escreve-se o endereço. Os serviços de um mesmo Bindnet (backend, worker, dns-provider, gateway, painel, migração) atualizam-se em conjunto. Sem impacto no protocolo entre nós; `MIN_COMPATIBLE` mantido em `v0.1.0.0`.
- 2026-12-28 — remoção opcional dos dados ao desinstalar (`kxf-purge`): só muda a desinstalação. Sem impacto no protocolo entre nós; `MIN_COMPATIBLE` mantido em `v0.1.0.0`.
- 2026-12-28 — Windows: janela nativa igual à de Linux, janela de instalação e programa de computador dentro do servidor: a API local não muda. Sem impacto no protocolo entre nós; `MIN_COMPATIBLE` mantido em `v0.1.0.0`.
- 2026-12-28 — assistente: o passo do Wi-Fi pode ser saltado; só muda o painel, sem impacto no protocolo entre nós. `MIN_COMPATIBLE` mantido em `v0.1.0.0`.
- 2026-12-28 — terminações locais por omissão só com o domínio e `/dns/apply` no Windows: configuração local de cada nó, sem impacto no protocolo. `MIN_COMPATIBLE` mantido em `v0.1.0.0`.
- 2026-12-28 — fuso horário com preenchimento automático: só muda o painel, sem impacto no protocolo entre nós. `MIN_COMPATIBLE` mantido em `v0.1.0.0`.
- 2026-12-28 — pesquisa de Bindnets no Windows: mesmo pedido `/discover/info` e mesmos campos; sem impacto no protocolo. `MIN_COMPATIBLE` mantido em `v0.1.0.0`.
- 2026-12-28 — oferta «Todos» anunciada pelo DNS e validade da oferta respeitada: mesmas mensagens e campos; sem impacto no protocolo. `MIN_COMPATIBLE` mantido em `v0.1.0.0`.
- 2026-12-28 — a janela do ecrã reconhece a imagem parada e pede-a de novo: muda só a página local, com o mesmo pedido de sempre. `MIN_COMPATIBLE` mantido em `v0.1.0.0`.
- 2026-12-28 — agente preparado para repor a sessão (campo local `restore`, desligado sem ele) e esqueleto do controlador de ecrã virtual do Windows: sem mensagens novas entre nós. `MIN_COMPATIBLE` mantido em `v0.1.0.0`.
- 2026-12-28 — repor a sessão só com PIN: rota nova `POST /api/mesh/pairing/{id}/restore` (pedido assinado com `subject`, `passwordProof` e `publicAddress`; resposta assinada `state`). Um Bindnet antigo responde 404: não se pede o PIN e **não se repõe**; um antigo nunca a chama. Entre programas do mesmo computador, a opção passa a chamar-se `restore_with_pin`, para um agente que repunha sem PIN não a ler. `VIEW_INFO` ganha o campo opcional `close` (fecha a janela do monitor retirado; uma versão antiga ignora-o e mostra só o texto). Sem quebra; `MIN_COMPATIBLE` mantido em `v0.1.0.0`.
- 2026-12-28: no GNOME, via direta ao compositor com autorização dada na instalação (ficheiro local `gnome-direct-access`); muda só como cada computador fala com o próprio sistema, sem mensagens novas entre nós. `MIN_COMPATIBLE` mantido em `v0.1.0.0`.
- 2026-12-29 — o celular emparelha com até cinco computadores e usa um de cada vez: muda só o app (o que guarda e o que mostra), com as mesmas rotas e mensagens; um computador não sabe se o celular tem outros. Sem impacto no protocolo entre nós; `MIN_COMPATIBLE` mantido em `v1.0.1.0`.
- 2026-12-29 — nome e ID na página inicial: `GET /api/mesh/id` ganha o campo opcional `name`, só com sessão; um cliente antigo ignora-o e um Bindnet antigo não o envia. Sem quebra; `MIN_COMPATIBLE` mantido em `v1.0.1.0`.
- 2026-12-29 — arrastar uma janela com o rato de quem controla (só para o próprio nó que arrasta), razões no registo e aviso no estado: decisão e registos locais do computador da janela, com a mesma `WINDOW_OPEN`; um nó antigo recebe a janela como antes. Sem impacto no protocolo entre nós; `MIN_COMPATIBLE` mantido em `v1.0.1.0`.
- 2026-12-29 — mudar uma pasta já partilhada: mensagem nova `terms` em `POST /api/mesh/pairing/{id}/folders` (`write`, `minutes`, -1 mantém o prazo) e rota de sessão `POST /api/folders/{id}/terms`. Um Bindnet antigo responde 400 à mensagem: alargar falha com aviso, retirar direitos vale na mesma no dono, que é quem os faz cumprir. Aceitar sem montar usa o `?link=no` já existente. Sem quebra; `MIN_COMPATIBLE` mantido em `v1.0.1.0`.

- Menu de ações nas listas das janelas nativas (2026-12-29): só interface; `MIN_COMPATIBLE` mantido em `v1.0.1.0`.

- Emparelhar nas janelas nativas (2026-12-29): rotas do painel já existentes; `MIN_COMPATIBLE` mantido em `v1.0.1.0`.

- Telefone pelo «Endereço P2P» (2026-12-29): só acrescentos ao `bindnet-meet/1` e ao QR; um computador anterior ignora o telefone neste caminho. `MIN_COMPATIBLE` mantido em `v1.0.1.0`.

- Atravessar o arrasto de ficheiros (2026-12-29): capacidade `carries`, campo opcional `carried` no lote e moldura nova `CARRY` (73), só para quem os anuncia; um nó antigo fica com o largar na borda. No mesmo trabalho: um largar de tecla ou botão já não se perde numa janela solta recusada (só local). Sem quebra; `MIN_COMPATIBLE` mantido em `v1.0.1.0`.

- Faixa de largar e barreiras (2026-12-29): `HELLO` ganha o campo opcional `takes_files`; um nó antigo ignora-o e, sem ele, a faixa assume ligado, como antes. O resto é local. Sem quebra; `MIN_COMPATIBLE` mantido em `v1.0.1.0`.

- **Travessia por referência (2026-12-29).** `ghost` no `HELLO` (opcional). `CARRY` ganha os tipos 2 (referência:
  lote e texto), 3 (envia o lote, largou-se) e 4 (volta para casa com a referência); só se enviam a quem disse
  `ghost`. Um nó antigo mantém a faixa e o arrasto a continuar. `MIN_COMPATIBLE` mantido em `v1.0.1.0`.

- **Ícone na referência (2026-12-29).** No texto dos tipos 2 e 4 de `CARRY`, o nome de uma pasta leva `/` no fim.
  Um nó antigo mostra-o assim, sem outro efeito. `MIN_COMPATIBLE` mantido em `v1.0.1.0`.

- Pens e discos USB (2026-12-30): campo opcional `removable` na oferta de `POST /api/mesh/pairing/{id}/folders` e coluna `mesh_folders.removable`. Um nó antigo ignora-o e mostra uma oferta normal, por aceitar à mão; um nó novo não monta sozinho o que vem de um antigo. Sem quebra; `MIN_COMPATIBLE` mantido em `v1.0.1.0`.

- Botão para ver PIN e senha ao escrever (2026-12-30): só interface. Sem impacto entre nós; `MIN_COMPATIBLE` mantido em `v1.0.1.0`.

- Repor tentativas de PIN e senha (2026-12-30): rota local `POST /api/remote-control/nodes/{id}/password/reset` e campo opcional `lockedUntil` no estado. Nada muda no protocolo entre nós; `MIN_COMPATIBLE` mantido em `v1.0.1.0`.

- PIN perto pelo mesmo IP público (2026-12-30): o pedido de sessão com senha ganha os campos opcionais `pin` e `publicAddress`. Um nó antigo ignora-os, e um pedido sem eles fica como antes (o PIN conta como tentativa). `MIN_COMPATIBLE` mantido em `v1.0.1.0`.

- Listagem das pastas (2026-12-30): só interface. Sem impacto entre nós; `MIN_COMPATIBLE` mantido em `v1.0.1.0`.

- Arrasto de ficheiros, registos e referência (2026-12-30): sem moldura nem campo novo; a referência que dá a volta deixa de exigir que quem controla se deixe controlar, decisão local de quem a recebe. Um nó antigo comporta-se como antes. `MIN_COMPATIBLE` mantido em `v1.0.1.0`.

- Arrasto verdadeiro para aplicações (2026-12-30): só o destino decide e faz; nada novo entre nós. `MIN_COMPATIBLE` mantido em `v1.0.1.0`.

- Grelha de ecrãs nas janelas e no app, e seta verde no GNOME controlado (2026-12-30): só interface e uma ordem local entre o agente e a extensão. Sem impacto entre nós; `MIN_COMPATIBLE` mantido em `v1.0.1.0`.

- Arrasto de janela como esqueleto (2026-12-30): tipos 5 e 6 da moldura `CARRY` e campo `window_ghost` no `HELLO`, só para quem o anuncia; com um nó anterior a janela continua a passar ao ser largada na borda. `MIN_COMPATIBLE` mantido em `v1.0.1.0`.

- Vários computadores no app, canal nos mapas e validade dos serviços por defeito (2026-12-30): envio pela rota já existente e valor inicial de um seletor; nada novo entre nós. `MIN_COMPATIBLE` mantido em `v1.0.1.0`.

- Faixa lateral da janela espelhada (2026-12-30): só a origem a mostra, com uma ordem local entre a extensão do GNOME e o agente. Sem impacto entre nós; `MIN_COMPATIBLE` mantido em `v1.0.1.0`.

- Hotspot por cabo (2026-12-30): chaves `HOTSPOT_LINK` e `LAN_INTERFACE` na tabela existente, sem migração; um `worker` anterior ignoraria a ligação por cabo e tentaria o Wi-Fi, por isso `backend`, `worker` e `hotspot` atualizam-se juntos. `MIN_COMPATIBLE` mantido em `v1.0.1.0`.

- Histórico de transferências (2026-12-30): rota local `POST /api/trace/transfers` e campos `name`, `items` e `size` na ordem interna entre o agente e o programa. Nada muda entre nós; um Bindnet anterior não tem a rota e só não regista. `MIN_COMPATIBLE` mantido em `v1.0.1.0`.

- Avisos do telefone por computador (2026-12-30): mesmas rotas; só o Android muda. `MIN_COMPATIBLE` mantido em `v1.0.1.0`.
- Chamadas de pastas sem espera (2026-12-30): `?wait=0` opcional em `folders/calls`, fora da assinatura; sem ele tudo como antes. `MIN_COMPATIBLE` mantido em `v1.0.1.0`.

- Teclas presas e aviso do «Estender» (2026-12-30): só o comportamento de cada lado, sem molduras nem campos novos. Sem impacto entre nós; `MIN_COMPATIBLE` mantido em `v1.0.1.0`.
- Aviso de pedidos dos outros computadores (2026-12-30): o Android consulta `devices`, `control` e `display` de cada um, rotas já existentes; nada muda entre nós. `MIN_COMPATIBLE` mantido em `v1.0.1.0`.
- Voltar a ligar depois de mudar de rede (2026-12-30): só muda o ritmo das marcações e os registos. Sem molduras nem rotas novas; `MIN_COMPATIBLE` mantido em `v1.0.1.0`.
- Arrasto de ficheiros num computador controlado (2026-12-30): só o comportamento de cada lado, sem molduras nem campos novos. `MIN_COMPATIBLE` mantido em `v1.0.1.0`.
- Cortina da janela espelhada (2026-12-30): a ordem `watch` entre o agente e a extensão do GNOME ganha `name`; a extensão anterior ignora-o e não põe cortina. Nada muda entre nós. `MIN_COMPATIBLE` mantido em `v1.0.1.0`.
- Mapa completo da malha (2026-12-30): rotas novas `GET /api/mesh/map` (painel) e `GET /api/mesh/pairing/{id}/map` (assinada). Um nó anterior responde 404: aparece, sem contar os seus. `MIN_COMPATIBLE` mantido em `v1.0.1.0`.
- Paragens do rádio (2026-12-30): só o ritmo de envio de cada lado, sem molduras nem campos novos. `MIN_COMPATIBLE` mantido em `v1.0.1.0`.
- Miniatura do arrasto (2026-12-30): `previews` no `HELLO` e `CARRY` 7, só a quem os anuncia; a extensão antiga ignora a ordem `preview`. `MIN_COMPATIBLE` mantido em `v1.0.1.0`.
- Tecla premida (2026-12-30): `HELLO` ganha `confirms_held`; quem o diz repete o `HELD` enquanto tem algo premido e o destino larga sem confirmação. Uma versão anterior ignora o campo, e o `HELD` repetido não lhe muda nada. `MIN_COMPATIBLE` mantido em `v1.0.1.0`.
- Porta de transferência (2026-12-30): ordens locais `doors` e avisos `doors`/`drag` entre o agente e a extensão do GNOME; a extensão antiga ignora-os e a borda toda passa. Nada muda entre nós. `MIN_COMPATIBLE` mantido em `v1.0.1.0`.
- Roda na janela espelhada (2026-12-30): só o computador de origem muda o que faz com o `SCROLL`; nada no protocolo. `MIN_COMPATIBLE` mantido em `v1.0.1.0`.
- Desinstalação completa (2026-12-30): só instalação e remoção em cada computador; sem impacto no protocolo entre nós. `MIN_COMPATIBLE` mantido em `v1.0.1.0`.
- Mudar o espelho de computador (2026-12-30): moldura `WINDOW_MOVE` (76), capacidades `window_moves` e `window_borrows` no `HELLO`, campo `granted` em `WINDOW_OPEN` e `gone` em `VIEW_INFO`. Tudo aditivo e só enviado a quem o anunciou. Novo com antigo: com uma origem antiga o visor recusa mudar e diz porquê (terminar continua a funcionar); sem `window_borrows` no destino não se empresta. `MIN_COMPATIBLE` mantido em `v1.0.1.0`.
- Ir e voltar com o arrasto (2026-12-30): capacidade `drag_resumes` no `HELLO` e o `CARRY` 1 já existente com o número de uma oferta, só enviado a quem a anunciou. Novo com antigo, nos dois sentidos, voltar desiste como antes. `MIN_COMPATIBLE` mantido em `v1.0.1.0`.
- Ícone do visor (2026-12-30): capacidade `window_icons` no `HELLO` e campo `icon` num `VIEW_INFO`, só enviado a quem a anunciou. Com um par antigo, o visor fica com o ícone do Bindnet ou o de sempre. `MIN_COMPATIBLE` mantido em `v1.0.1.0`.
- 2026-12-30: janela espelhada escondida na origem (ordens `hold`/`back` à extensão do GNOME, ignoradas por uma antiga); sem mudança de protocolo entre nós.
- Sessão única (2026-12-30): quem pede envia as duas mensagens que já existiam (`control` e `display`); nada de novo no protocolo. Com um par antigo, o pedido abre os dois como sempre, mas o fim vindo dele só encerra um tipo. `MIN_COMPATIBLE` mantido em `v1.0.1.0`.
- Avisos do visor (2026-12-30): só a janela local; sem impacto no protocolo entre nós. `MIN_COMPATIBLE` mantido em `v1.0.1.0`.
- «Parar» para mesmo tudo e paragens parciais (2026-12-31): só o programa local (Go) e o agente (Rust); o `end_all_sessions` usa o IPC de stdio já existente entre os dois, sem mensagem nova entre nós. Sem impacto no protocolo entre nós; `MIN_COMPATIBLE` mantido em `v1.0.1.0`.
- Registo de apresentações perdidas (2026-12-31): só o registo local do agente e a ordem de compilação no Docker; sem impacto no protocolo entre nós. `MIN_COMPATIBLE` mantido em `v1.0.1.0`.
- Desfazer o espelho, recusa do visor e proporção da janela (2026-12-31): o destino que recusa ou desfaz envia o `VIEW_STOP` de sempre (só a quem anunciou `window_source` e sem outro ecrã dele aberto); a origem junta um `VIEW_INFO` com `width`/`height`, campos já existentes. Um visor no navegador anterior ignora-os; o GTK anterior já os seguia. A ordem `unmirror` é local, entre o programa e o agente. `MIN_COMPATIBLE` mantido em `v1.0.1.0`.
- Voltar a iniciar depois de «Parar» (2026-12-31): só o programa do computador, que usa as rotas do hotspot já existentes e guarda localmente o que desligou. Nada muda entre nós; `MIN_COMPATIBLE` mantido em `v1.0.1.0`.
- Projetar num computador com um só ecrã (2026-12-31): `hint` e `countdown` juntam-se ao `VIEW_INFO` só do agente para a sua janela local, nunca pela rede. O `ViewRequest` (VIEW, entre nós) ganha o campo aditivo e opcional `projected`, enviado só numa projeção: um par antigo ignora-o e, sendo ele a projetar, não o envia (a bandeja de quem é mostrado não lista a projeção; o resto é igual). «Encerrar projeção» na bandeja usa o `VIEW_INFO` com `close` que os pares já entendem. `MIN_COMPATIBLE` mantido em `v1.0.1.0`.
- 2026-12-31: Hotspot sem base de dados (passo 3, parte do hotspot), desligado por omissão: `backend` e `hotspot` do
  mesmo computador, recriados juntos. Sem impacto no protocolo entre nós; `MIN_COMPATIBLE` mantido em `v1.0.1.0`.

- 2026-12-31: Painel de testes (`/api/testboard/*`): rotas só entre o painel e o backend do mesmo nó, ficheiros em
  `DATA_DIR/testboard/`, sem tabelas. Sem impacto entre nós; `MIN_COMPATIBLE` mantido em `v1.0.1.0`.

- 2026-12-31: Transporte de ida e volta pela borda: `window_resumes` é opcional e o regresso usa o `CARRY` existente.
  `MIN_COMPATIBLE` mantido em `v1.0.1.0`.

- 2026-12-31: Registos e retorno da travessia pela borda (`bindnet-remote`): sem molduras nem campos novos.
  `MIN_COMPATIBLE` mantido em `v1.0.1.0`.

- 2026-12-31: A porta recebe o arrasto no Windows: só janelas e tempos locais. `MIN_COMPATIBLE` mantido em `v1.0.1.0`.

- 2026-12-31: Aceitar a volta do arrasto pela direção do movimento: sem molduras novas. `MIN_COMPATIBLE` mantido em `v1.0.1.0`.

- 2026-12-31: Consulta de bloqueios e tamanho dos pacotes: nada muda entre nós. `MIN_COMPATIBLE` mantido em `v1.0.1.0`.

- 2026-12-31: Desmarcar a zona de largar que não se abriu (Windows): só local. `MIN_COMPATIBLE` mantido em `v1.0.1.0`.

- 2026-12-31: Zona de largar do Windows refeita: só local. `MIN_COMPATIBLE` mantido em `v1.0.1.0`.

- 2026-12-31: Regresso pela borda e instalação da autoridade no Windows: só local; rota nova no painel. `MIN_COMPATIBLE` mantido em `v1.0.1.0`.

- 2026-12-31: Porta de regresso no Windows e repetição do cancelamento: só local. `MIN_COMPATIBLE` mantido em `v1.0.1.0`.

- 2026-12-31: Controlo do UAC com gestos assinados: capacidade nova e opcional. `MIN_COMPATIBLE` mantido em `v1.0.1.0`.

- 2026-12-31: Encontrar pelo ID pela DHT pública: capacidade nova, opcional e desligada por omissão; nós antigos não participam. `MIN_COMPATIBLE` mantido em `v1.0.1.0`.

- 2026-12-31: Interruptor de procura por ID nas janelas e no pedido: só local. `MIN_COMPATIBLE` mantido em `v1.0.1.0`.

- 2026-12-31: Telefone liga o «Encontrar pelo ID» com permissão própria: rota assinada e tabela novas; contra um computador antigo o app não mostra a linha. Registo da procura pelo ID: só local. `MIN_COMPATIBLE` mantido em `v1.0.1.0`.

- 2026-12-31: Procura pelo ID: anúncio em mais nós da DHT e endereços inventados postos de lado. As chaves e a apresentação não mudam; com um nó anterior funciona, mas o anúncio dele continua a poder perder-se. `MIN_COMPATIBLE` mantido em `v1.0.1.0`.

- 2026-12-31: Janela de administrador em foco no Windows: o ponteiro do outro fica. A moldura `BLOCKED` não muda. `MIN_COMPATIBLE` mantido em `v1.0.1.0`.
- 2026-12-31: Janelas de administrador controladas por gestos assinados (`signs_windows`, desafio 3 na moldura `UAC`). Um nó antigo não a anuncia e segue as regras de antes. `MIN_COMPATIBLE` mantido em `v1.0.1.0`.

- 2027-01-01: Ordem da grelha com nós entre monitores, cerca de quem entra e portas por monitor: só local, nenhuma moldura nem rota muda. `MIN_COMPATIBLE` mantido em `v1.0.1.0`.
- 2027-01-01: Correções da grelha e pausa do som que não arranca: nenhum campo nem moldura nova; `width` e `height` da apresentação passam a contar só os monitores por onde quem entra pode andar. `MIN_COMPATIBLE` mantido em `v1.0.1.0`.
- 2027-01-01: Todos os serviços locais só para um acordo (`offer_local`): coluna e campo opcional só do painel; entre nós continuam a ir apenas nomes oferecidos. `MIN_COMPATIBLE` mantido em `v1.0.1.0`.
- 2027-01-01: A janela da projeção volta ao seu monitor quando a disposição muda: só local. `MIN_COMPATIBLE` mantido em `v1.0.1.0`.
- 2027-01-01: Aviso de UAC ou bloqueio sobre a imagem: campo opcional `unseen` em `ViewInfo`, só para quem diz `shows_unseen`. O telefone não o diz e não o recebe. `MIN_COMPATIBLE` mantido em `v1.0.1.0`.
- 2027-01-01: Caminho usado para emparelhar e alternativas: campo opcional `way` no pedido, fora da assinatura. Um nó antigo ignora-o, e o pedido dele mostra só o caminho por onde chegou. `MIN_COMPATIBLE` mantido em `v1.0.1.0`.
- 2027-01-01: rato durante um UAC ou o bloqueio (o nó repete `BLOCKED` `[1, 1]` a cada segundo enquanto durar; um nó antigo já o lê
  e mantém a borda fechada por 1 s de cada vez) e vista geral do GNOME por baixo da projeção (só local). `MIN_COMPATIBLE` mantido.
- 2027-01-01: Malha usada logo ao procurar pelo ID, sem esperar 20 s pela direta: só muda quando cada lado liga, nenhum campo nem rota. Funciona com um alvo antigo; se for antigo quem procura, mantém-se a espera dele. `MIN_COMPATIBLE` mantido em `v1.0.1.0`.
- 2027-01-01: serviços de outro Bindnet também com o nome `*.local.com`: escolha de cada serviço só por quem recebe (`local_names`), nada novo entre nós, funciona com um dono antigo. Migração nova. `MIN_COMPATIBLE` mantido.
- 2027-01-01: os mesmos nomes sozinhos quando o dono partilha todos os serviços locais: campo novo `offerLocal` no `status` assinado. Um nó antigo ignora-o; sem ele, nada nasce sozinho. Migração nova. `MIN_COMPATIBLE` mantido.
- 2027-01-01: o codificador da placa gráfica desliga-se ao fechar a captura no Windows (só local). `MIN_COMPATIBLE` mantido.
- 2027-01-01: janela do Windows em três modos (só local, entre o programa e a sua janela). `MIN_COMPATIBLE` mantido.
- 2027-01-01: Clientes do hotspot nas janelas nativas e «Desligar sem bloquear»: rota nova do painel e do `worker` local, campos opcionais em `devices/known`. Nada passa entre nós. `MIN_COMPATIBLE` mantido em `v1.0.1.0`.
- 2027-01-01: lista de fabricantes (`oui.csv`) nos instaladores feitos num Windows: só o guião que compila. `MIN_COMPATIBLE` mantido.
- 2027-01-01: chaves e cifra para ver um UAC na projeção, ainda sem uso, e testes de `p2p` no Windows. `MIN_COMPATIBLE` mantido.
- 2027-01-01: Clientes do hotspot na janela do Windows: só a janela local, com as rotas que já havia. Nada passa entre nós. `MIN_COMPATIBLE` mantido em `v1.0.1.0`.
- 2027-01-01: Portas de uma referência a caminho de outro computador: capacidade opcional `ways` no `HELLO` e tipo 8 de `CARRY`, que só se envia a quem a anuncia. Novo com antigo e antigo com novo ficam como antes, sem a porta à vista. `MIN_COMPATIBLE` mantido em `v1.0.1.0`.
- 2027-01-01: faixa de largar no GNOME ao meio do monitor (só local). `MIN_COMPATIBLE` mantido.
- 2027-01-01: hotspot na janela do Linux: perguntas e senha (só local). `MIN_COMPATIBLE` mantido.
- 2027-01-01: limite de tentativas ao ligar o UAC na projeção, guardado entre arranques (só local, ainda sem uso). `MIN_COMPATIBLE` mantido.
- 2027-01-01: doca na projeção do Windows (só local). `MIN_COMPATIBLE` mantido.
- 2027-01-01: porta dentro da projeção (`shown_ways`, `CARRY` 9 e 10, só a quem a anuncia). `MIN_COMPATIBLE` mantido.
- 2027-01-01: arrasto verdadeiro logo depois de uma faixa vazia (só local). `MIN_COMPATIBLE` mantido.
- 2027-01-01: retoques na porta dentro da projeção (só local). `MIN_COMPATIBLE` mantido.
- 2027-01-01: imagem e cliques de um UAC na projeção, ainda sem uso (mensagens 80 e 81, só para quem disser `shows_uac`). `MIN_COMPATIBLE` mantido.
- 2027-01-01: «Abortar pedido» só oferecido a quem está autorizado naquele Windows, e textos da autorização do UAC (sem moldura nem campo novo). `MIN_COMPATIBLE` mantido.
- 2027-01-01: pedido de UAC na doca da projeção, ainda desligado (molduras 133 e 134, só dentro do mesmo computador). `MIN_COMPATIBLE` mantido.
- 2027-01-02: falhas de um pedido de UAC ditas na doca (só dentro do mesmo computador). `MIN_COMPATIBLE` mantido.
- 2027-01-02: a janela da projeção prova ao agente que foi ele a abri-la (só dentro do mesmo computador). `MIN_COMPATIBLE` mantido.
- 2027-01-02: o agente diz à janela da projeção há quanto tempo se vê um pedido de UAC (só dentro do mesmo computador). `MIN_COMPATIBLE` mantido.
- 2027-01-02 — desbloquear um Windows com o PIN a partir da projeção (desligado): molduras novas `UNLOCK_PIN` (83) e `UNLOCK_TOLD` (84) e capacidade `unlocks`, que nenhuma versão anuncia. Um nó antigo não as recebe e fica com o aviso de hoje. `MIN_COMPATIBLE` mantido em `v1.0.1.0`
