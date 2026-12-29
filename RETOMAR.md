# Retomar: latência, segurança e consumo

Ponto de partida para a próxima sessão. Ler primeiro [AGENTS.md](AGENTS.md) e depois este ficheiro; não é
preciso o histórico da conversa. Atualizar as secções «Estado» e «Próximos passos» no fim de cada sessão.

## Objetivo

Acesso entre computadores e telefone por ligação direta (P2P), sem depender do Pangolin, com pastas remotas
nativas, e estas metas em simultâneo. Uma meta só se dá por cumprida **com medição**.

| Meta | Limite |
|---|---|
| Ida e volta do controle por USB (p95) | < 0,5 ms |
| Hotspot (p95) | < 1 ms |
| Rede local e Bluetooth (p95) | < 15 ms |
| Internet direta (p95) | < 25 ms |
| Segurança | máxima em **todos** os canais, sem níveis mais leves |
| Memória de todos os serviços somados | ≤ 50 MB |
| Memória do app no telefone | ≤ 10 MB |
| Processador no pico | < 5 % |

## Regras do utilizador

- **Nunca** desligar nem alterar a Ethernet do computador, a rota por omissão, o DNS ou o NetworkManager.
- **Nunca** mudar animações nem design do app Android: aprovados pelo cliente. Poupar só no que não se vê.
- Commits só na autoria do git configurado, sem coautores nem menção a ferramentas de IA.
- Cada melhoria provada vai logo para o `main`, com instalação; o que piora volta atrás. O push só quando o utilizador pedir.
- Pode mudar-se de linguagem, biblioteca ou imagem se o ganho for medido. Criptografia só de bibliotecas auditadas.
- Trocar o PostgreSQL está autorizado (SQLite aceite se os números o justificarem), com cópia e volta atrás.
- Compilar e testar uma coisa de cada vez e com prioridade baixa: o computador está a ser usado.
- No telefone por adb: medir, ligar e desligar Wi-Fi e USB por momentos, sempre com reposição do estado.

## Estado

### Onde parámos (2026-12-29, noite): arrasto ensaiado em máquinas reais

Tudo com commit no `main`. Enviado (push) até ao arrasto na borda da tarde; **os commits seguintes estão por enviar**.
Instalado: programa e agente em Linux (GNOME) e Windows, APK nos telefones e no tablet, backend reconstruído e as
migrações `mesh_session_policy` e `mesh_trace` aplicadas. O painel web já não mostra «serviços parados» no Linux.

**Resultado do ensaio do utilizador (arrasto por referência)**

| Sentido | Resultado |
|---|---|
| Ficheiro, Linux → Windows | **Funciona em parte**: a referência chega à pasta onde foi largada |
| Ficheiro, do Windows controlado para o Linux | **Não funciona** |
| Ficheiro, com o Windows como origem, em qualquer posição | **Não funciona** |
| Janela, em qualquer sentido | **Não funciona** |

**A melhorar no sentido que funciona (Linux → Windows)**
- Tem de ser mais intuitivo.
- Ícone do tipo de ficheiro na referência: **feito no código para o Windows, por instalar e ver** (testes em Linux
  passam; os ficheiros só de Windows foram verificados à parte, não o agente inteiro). Falta no GNOME, e falta
  decidir se as imagens mostram a própria imagem (obriga a enviar pixéis antes do largar).
- Poder largar em **janelas que não estão visíveis** (trazê-las à frente durante o arrasto).
- Poder largar **noutras aplicações**, não só em pastas.

**Provas dos registos (para começar por aqui)**
- Linux: três «largar na borda: 1 ficheiros e pastas enviados» depois de reiniciar a sessão do GNOME.
- Janela: a extensão reporta «janela largada longe das bordas do ecrã» (cursor a meio do ecrã). Ver se a posição
  reportada no largar está certa ou se o gesto não chega a ser visto na borda.
- Windows como origem: nunca foi provado em máquina real. Começar por recolher o `agent.log` **do Windows** logo a
  seguir a uma tentativa; sem ele não há causa.
- No arranque apareceu uma vez «a via direta do GNOME falhou em a captura; usam-se os portais».

**`agent.log` do Windows (lido em 29/12 pelo Claude de lá)**
- Com o Windows como origem, a faixa na borda funcionou: 11 «enviados» entre as 17:37 e as 18:01.
- Depois disso não há nenhum «enviados», só «guardados» (o Windows a receber). Desde a instalação das 19:30 vigora a
  travessia por referência: é a suspeita principal, ainda por provar (essa via quase nada regista quando desiste).
- 9202 de 9499 linhas são o aviso do GStreamer repetido (`sound/player.rs`): afoga as provas e roda o registo.

**Pedidos do utilizador ainda por fazer (desenho fechado)**
1. **Arrasto de janela falso**, como o dos ficheiros: o rato atravessa solto e no destino um esqueleto, do tamanho
   proporcional ao ecrã, segue o ponteiro; onde largar é onde a janela fica.
2. **Faixa lateral** para espelhar janelas: miniatura por janela, reabrir o painel para desvincular ou fechar;
   enquanto espelha, a janela não se vê na origem e reaparece se algo falhar. Primeiro provar **uma** janela em
   máquinas reais; depois ensaiar como a esconder (no GNOME, minimizada deixa de desenhar).
3. **Histórico de transferências** dos dois lados, com seta de envio ou receção (janelas nativas só os recentes;
   no web uma página com o histórico completo).
4. **Rasto auditável**: nada entra nem sai sem registo. Feita a base (`mesh_trace`, `GET /api/trace`, 180 dias por
   omissão, ajustável); **quase nada ainda regista lá**. Guardar nomes, IP, MAC e o que se puder colher; nunca
   conteúdo, senhas, teclas nem texto copiado.
5. **Cópia temporária recuperável** dos ficheiros que entram e saem (extra, menos importante): desligada por
   omissão, prazo curto, filtros por tamanho e extensão; ligar e recuperar **só no web**.
6. **Router do cliente** (só conversado): recomendada a caixa Bindnet como gateway com o router em modo de ponto de
   acesso; falta saber o modelo e o que quer limitar, e confirmar se o hotspot pode entregar a rede por cabo.

**Por confirmar ou sem causa**
- Rato a voltar ao início na borda (um caminho corrigido, causa não provada).
- «Estender» para o telefone não avisa que espera o ecrã de monitor extra aberto no telefone.
- Tecla presa e Print Screen (lista abaixo).

### Antes (2026-12-29, madrugada): por fechar

Tudo em commits locais no `main`; **nada foi enviado** (push só quando o utilizador pedir).

**1. Bindnet no computador Windows das Finanças (prioridade)**
- O agente remoto caía em ciclo (`0xc0000005`, a cada 3 a 4 s). **Causa desconhecida.**
- O agente passou a registar no `agent.log` as linhas `arranque:` e `falha: código … deslocamento …`.
- Um instalador de diagnóstico rebentou o programa ao arrancar (rotas `/api/pairing/` em conflito); corrigido e
  testado. O Linux tinha a mesma falha e está reinstalado e a correr.
- O instalador corrigido (SHA-256 `4e1b612e…738b511b`) falhou à primeira por o pedido de administrador ter expirado.
  A segunda tentativa foi aceite pelo AnyDesk por volta das 04 h. **O resultado não foi confirmado** (a sessão Claude
  de lá ficou desligada).
- A seguir: confirmar que o programa abre, ler as linhas `arranque:`/`falha:`, corrigir a queda. Um instalador
  novo já leva o emparelhamento pela internet.

**2. Telefone emparelhar pela internet (implementado, não instalado)**
- Causa da falha com as Finanças: o telefone estava noutra rede e não havia gateway.
- Falta instalar o APK novo no telefone de ensaio e ter os computadores atualizados; ensaiar em redes reais.
- Falta a revisão de segurança deste caminho. Com NAT restritivo, a partir de um endereço novo pode ser preciso
  colar o endereço do telefone no computador. Ver o ecrã e controlar por este caminho não está feito.

**3. Retomar sessão com senha/PIN (regra desligada: `panel_config.session_resume`)**
- Feitas as fases 1 (backend e migration) e 2 (agente).
- Faltam: 3 programa de computador (passar `session` ao agente, encaminhar o desbloqueio, fechar o agente quando
  muda a época ou o backend não responde), 4 Android, 5 painéis, 6 documentação e testes. A partilha só de pastas
  ainda não mede as pausas.

**4. Feito e ainda por experimentar em máquinas reais**
- Menu «⋮» e ecrã de emparelhamento nas janelas nativas Linux e Windows.

**5. Medições e testes**
- Latência e consumo das entregas de 2026-12-28/29: **não medidos**, portanto nada aprovado.
- Teste Rust `quic::rhythm` a falhar (8,8 ms de fila, limite 8 ms).

**6. Pedidos em fila, não começados**
- Arrastar janela entre Linux e Windows (provar a causa primeiro) e arrastar ficheiro pela borda.
- Analisar os ramos não juntados (tabela abaixo), um a um.
- Partilha: #4 aspeto das janelas nativas, #5 menos texto e ícones, #9 «juntar» em todas as plataformas.
- Erro no `speed.py`; `OwnHub.kt` acima de 150 linhas;
  juntar ao `main` o commit de documentação `b768e20` feito pela outra sessão.
- Chat mensageiro no Bindnet (web, Linux, Android, Windows), se houver margem.
- Nome único por utilizador (nickname): **adiado** pelo utilizador; não pode depender de nada gerado nem pago.

**Regras acrescentadas:** um só subagente (Sonnet, esforço médio) e nunca sem ser pedido; perguntas ao utilizador
em questionário; vídeo sempre nativo, sem GStreamer; no Windows só pelo instalador.

### Antes (2026-12-28, 21 h): ficheiros, janelas entre computadores e privacidade

Instalado em Linux (GNOME) e Windows a partir do `main`. Não se abriram tarefas novas; retomar pelas falhas abaixo.

**Provado em máquinas reais**
- Copiar e colar ficheiros nos dois sentidos, entre Linux e Windows (permissão própria, ligada à mão nos dois).
- A instalação no Windows volta a abrir o programa sozinha; serviços `Bindnet` e `BindnetNames` a correr.

**Falhou (documentado, por corrigir)**
1. **Arrastar uma janela pela borda não passa.**
   - Linux como origem: a extensão `bindnet-window@bindnet` foi instalada, mas o GNOME ainda não tinha reiniciado a
     sessão, por isso **não estava carregada**. Ensaiar de novo depois de terminar e voltar a iniciar sessão, com a
     autorização direta dada.
   - Windows como origem: falhou sem causa provada. Primeira prova: a borda do rato está certa (Linux à esquerda) e o
     `agent.log` não tem **nenhuma** linha de janela ou arrasto, nem de erro. Ver se a janela ganha contorno vermelho, se
     o `windows::start`/`targets` chega a correr (juntar registo) e se os acordos cumprem «o destino controla o Windows
     e vê o ecrã». Código em `bindnet-remote/src/appwindow/` e `src/hub/appwindow/`.
2. **Arrastar ficheiros pela borda não existe.** Só está feito largar um ficheiro *dentro* da janela «Ver ecrã», monitor
   extra ou janela solta. O utilizador espera levar o ficheiro (e a janela) através da barreira: é o que falta desenhar.
3. A janela nativa do Windows não tem os interruptores de copiar e colar; só o painel.

**Escrito e com testes, nunca experimentado**
- Largar ficheiros na janela do outro; redimensionar no destino a redimensionar na origem; visor nativo leve em Linux.
- Maximizar e ecrã inteiro do monitor extra (só com Windows a mostrar); aviso de janela de administrador no Windows.
- Com a localização desligada, o nó deixa de revelar o nome e só responde a pedidos assinados.
- Regra «quem mexe no próprio rato fica com ele» e seta verde no Windows (a seta foi vista; a regra não foi confirmada).

**Ligado para os ensaios:** todas as permissões nos dois lados. **Falta testar as permissões** (recusar, desligar a meio).

**Por fazer (não começado nesta sessão)**
- Android só a **receber** janelas; duas frases no app quando o nome do computador vem vazio
  (`PairingRequests.kt`, `NodeSync.kt`).
- Visor nativo no Windows; consumo do visor (14 % de CPU e 108 MB a 60 imagens/s, acima dos limites).
  O `vapostproc` com DMABuf rebentou uma vez: não voltar a ele sem investigar.
- Monitor extra virtual no Windows: compilar o controlador com a correção, assinatura, ligação ao agente e instalador.
- Animação do cursor a indicar quem controla e cursor distinto no Linux.
- Medir o atraso ao copiar e ao largar ficheiros, com o computador parado.
- Missão de emparelhamento: serviços de um lado a abrir no outro, telefone com os dois, procura na rede, persistência
  depois de reiniciar, «Endereço P2P» (sem revisão aprovada: não ensaiar em máquinas reais).
- Testes intermitentes: `tunnel::many_connections_share_every_link` e `devices::reserve::it_never_waits_for_who_records`.

**Decisões do utilizador por tomar**
- Trocar o PostgreSQL por SQLite (avaliação feita; já autorizado se os números justificarem: partir de `wip/base-embutida`).
- Domínios pai aceites pela malha; firewall do Windows (porto 8533, redes públicas); BitLocker nos guiões do controlador.

### Tarefa: decidir o destino de cada ramo não juntado

Analisar **minuciosamente, um a um**, e decidir com o utilizador, ramo a ramo: **corrigir, completar e juntar**, ou
**destruir**. Nada se junta nem se apaga sem essa análise; apagar um ramo (local ou remoto) pede confirmação.
Para cada um: o que traz, o que o `main` já faz por outro caminho (comparar o código, não só o título), testes,
conflitos e risco de desfazer o que funciona. Contagem de 2026-12-28 (`git merge-tree` contra o `main`):

| Ramo | Repositório (conflitos) | Do que trata | Primeira impressão, por confirmar |
|---|---|---|---|
| `wip/rede` | remote (2) | caminho morto e cortes de fluxo | trabalho próprio; um teste bloqueia e outro falha |
| `wip/tunel-gateway` | android (0) | túnel cifrado pelo gateway | trabalho próprio; teste do túnel falha |
| `wip/base-embutida` | raiz (2), backend (4) | SQLite em vez de PostgreSQL | a meio; ver a avaliação de persistência |
| `wip/janela-leve` | desktop (0) | janela Python mais leve | confirmar desenho e animações |
| `join` | remote (2) | corte no nó pesado | parece o mesmo que `wip/rede` |
| `security` | android (0) | túnel pelo gateway | parece o mesmo que `wip/tunel-gateway` |
| `database` | raiz (2), backend (4) | base embutida | parece o mesmo que `wip/base-embutida` |
| `resources` | desktop (0) | janela sem Vulkan | parece o mesmo que `wip/janela-leve` |
| `resources-fase1` | raiz (4), backend (1) | memória do PostgreSQL e do CloverDB | provavelmente já no `main` |
| `latency` | android (13), remote (19) | gestos na troca de canal | provavelmente refeito no `main` |
| `canais-final` | android (6), remote (8) | tipo de conteúdo por canal | provavelmente refeito no `main` |
| `cursores-final` | android (8), desktop (6), frontend (3), migration (1) | vários cursores | provavelmente refeito no `main` |
| `ui-channels` | frontend (76) | redesenho antigo do painel | provavelmente ultrapassado |

Há também muitas pastas de trabalho (`git worktree list`) em pastas temporárias de sessões antigas, quase todas em
ramos já juntos. Uma (`final`, na raiz) tem quatro ficheiros alterados por gravar: ver antes de retirar qualquer uma.

**Onde estão as análises** (só neste computador; `docs/research/` está no `.gitignore` porque descrevem pontos fracos):
arquitetura atual, referências de integração entre computadores e alternativas ao PostgreSQL. Guiões dos ensaios da
janela solta: `~/bindnet-ensaios/janela-solta/`.

### Antes: latência (2026-12-28, 03 h)

**Prioridade 1: ecrã e controle sem travar.** Só commits locais no `main`; os envios (push) estão suspensos pelo utilizador.

- **Instalado:** app, backend e programa com agente `996423f` (Linux amd64). Os agentes de Windows, macOS e Linux arm64
  em `bindnet-desktop/internal/remote/bin` são anteriores: refazer com `kaxf bin build remote-agent`.
- **Ecrã do telefone por cabo:** atraso acima da imagem mais rápida p50 11, p95 23 a 42 ms (antes 121 e 285). O utilizador confirmou.
- **Por Wi-Fi (hotspot):** corrigido o travão das imagens (`p2p/src/near/drip.rs`). Num minuto: 228 para 2012 imagens,
  p95 de 3222 para 214 ms. Ainda pior do que o cabo.
- **Segunda correção do Wi-Fi, por instalar e medir:** o ritmo do UDP encolhia com as pausas do rádio. Em simulação, no pior
  caso, p50 de 677 para 48 ms. Está em `~/.local/share/bindnet-ensaios/radio.patch` (aplicar em `bindnet-remote`).
  Mexe na biblioteca do app: `kaxf bin build phone-direct` antes do `release.sh`, além do agente. Só gravar se a medida melhorar.
- **Medir:** `python3 ~/.local/share/bindnet-ensaios/linha.py`, sem cabo, e abrir o ecrã do telefone um minuto com movimento.
- **A seguir:** nitidez e imagens por segundo (imagens de mais de 40 KB atrasam as seguintes); computador visto no telefone e
  entre dois computadores, nunca medidos em aparelhos reais; app em segundo plano (46 MB).
- **Desbloqueio do telefone:** o PIN do Bindnet acende o ecrã e o bloqueio do aparelho resolve-se no ecrã dele, com o rato.
  Falta o utilizador confirmar isto e o ponteiro em «Interagir» por cabo. Ensaiar também com o telefone bloqueado: arrastar para
  baixo a partir do meio do ecrã não deve deixar mudar Wi-Fi nem Bluetooth, em retrato e em paisagem; se deixar, corrigir.
- **Depois do telefone:** acender e desbloquear em nós Linux, Windows e Mac.
- **Ao reinstalar:** a partilha só volta quando se abre o Bindnet com o telefone desbloqueado; e `kaxf ... --reinstall` pode fechar o
  programa sem o reabrir (`gtk-launch kxf-bindnet-desktop`).
- **Quedas do app por memória gráfica** (6 até às 00:45): nenhuma desde a correção do tracejado, à 01:31; continuar a vigiar.

### Instalado e no `main`

| Melhoria | Antes | Depois |
|---|---|---|
| Contentores, soma | 343 MB | ~157 MB (antes da última poupança do backend e do DNS) |
| dns-provider | 140 MB | 17 MB |
| backend | 89 MB | 15 a 24 MB |
| worker | 36 MB | 8 MB |
| PostgreSQL | `shared_buffers` de 128 MB | 32 MB, sem JIT |
| Redis | 2 MB | retirado (volume guardado) |
| Processos lançados para ler o estado | ~100/s | ~7/s |
| Nome da internet repetido no DNS | 168 ms | 0,15 ms, com DNS sobre TLS |
| Página inicial do painel, p95 | 5,2 ms | 4,3 ms |
| Pico do processador (uso leve) | 13,7 % | 3,2 % da máquina |

### No `main` para ensaio, por medir em aparelhos

- Serviços, ficheiros e pastas entre computadores por rede local, internet direta e gateway, por esta ordem,
  cifrados de ponta a ponta. O Pangolin deixa de os poder ler.
- Pastas remotas nativas: FUSE no Linux, WinFsp no Windows, NFSv3 no macOS, e a app Ficheiros no Android.
- Emparelhamento confirmado por código nos dois lados; QR de uso único.
- Canais do controle com gestos confirmados e repetidos, 802.11w opcional e VPN só ligada em uso.
- O revisor **não aprovou** nenhuma versão final; nenhum limite de latência está provado.

- Ecrãs do app redesenhados a pedido do utilizador, que aprovou o desenho. **Falta** ver no telefone o envio, Partilhar, Controlar e
  Avisos, e medir com a câmara no ar se a pré-visualização das Placas atrasa ou interrompe o vídeo.
- O APK do `main` do backend já os tem, com a `libbindnet_p2p.so` do `main`, e está instalado no telefone de ensaio. Falta
  reconstruir e recriar só o backend para o painel o oferecer por QR.

- Tipo de conteúdo em cada canal, e várias pessoas com o seu cursor no mesmo computador (ver `docs/SoT/remote-control.md`). A
  `migration` tem de correr antes do `backend` (coluna `view_only`), e o programa tem de ser reinstalado com o agente. **Falta**
  ensaiar os cursores com duas pessoas e aparelhos reais; no macOS o código da pessoa sentada nunca foi compilado.

**Limites conhecidos**

- O app novo não abre serviços pelo gateway: falta o túnel cifrado (`wip/tunel-gateway`). O backend recusa em
  `internal/pairing/access/credential.go`; quando o túnel existir, retirar essa exceção para celulares.
- O teste `a_full_network_keeps_a_short_queue` (agente) falha: 8,8 ms de fila numa rede de 6 Mbit/s, limite 8 ms.
- `TestLooksLocal` (programa) bloqueia cerca de 1 em 16 vezes e deixa uma montagem presa.
- Um ficheiro vazio que já existia não recupera se o programa do dono recomeçar a meio da escrita.
- Não se cortam transferências já a decorrer na rede local quando se retira o acesso; as ligações abertas, sim.
- Android 8 e 9 sem TLS 1.3: a rede local falha.

### Guardado em ramos, fora do `main`

| Ramo | Repositórios | O que é | O que falta |
|---|---|---|---|
| `wip/rede` | remote | saída de um caminho morto em ~1 s, cortes de fluxo no nó mais pesado | `a_dead_way_is_left_in_about_a_second` bloqueia e `a_passing_error_does_not_end_batching` falha; correr com `timeout` |
| `wip/tunel-gateway` | android | túnel cifrado do app pelo gateway (`/sealed`) | `GatewaySealTest`: `internal_error` no TLS interior, causa por apurar |
| `wip/base-embutida` | raiz, backend | SQLite no lugar do PostgreSQL, desligado por omissão | repetir tempos de escrita com carga baixa, passar os domínios para ficheiro, migrar área a área. Relatório em `docs/reports/2026-12-27-base-embutida.md` do ramo |
| `wip/janela-leve` | desktop | janela Python com menos ~9 MB | confirmar que o desenho e as animações não mudam |

Estes ramos partiram de versões anteriores: juntar primeiro o `main` a cada um.

### Medições de latência (antes das correções; nenhuma depois)

| Meio | p50 | p95 | Mínimo |
|---|---|---|---|
| Hotspot com Bluetooth ligado | 1,3 ms | 34 ms | 0,6 ms |
| Hotspot sem Bluetooth | 1,3 ms | 11 a 14 ms | 0,6 ms |
| USB por adb | 1,2 a 3,2 ms | 3,7 a 6,7 ms | 0,55 ms |
| USB como rede (RNDIS) | 1,2 ms | 2,4 a 2,8 ms | 0,22 ms |
| Rede local por cabo | 0,5 a 2 ms | 0,65 ms até ao router | |
| Internet, até fora do país | 47 ms | | |

App Android aberto: 450 MB e 80 a 90 % de um núcleo; em segundo plano: 162 MB (96 MB nativos).

### O que se aprendeu

- **Hotspot:** o Bluetooth partilha o rádio e causa silêncios de ~35 ms. Sem ele restam silêncios de ~8 ms.
  Está em 2,4 GHz, canal 1, sem 802.11n nem WMM; 5 GHz está vedado pela regulação nesta placa (não contornar).
- **USB:** o adb não chega ao limite. O cabo consegue (0,22 ms); o que sobra é agendamento ou agregação no
  telefone. Candidato: acessório USB (AOA), sem rede nem rotas. Ligar a rede USB cria uma segunda rota por
  omissão: o Bindnet tem de o impedir.
- **DNS:** o acesso à internet reescreve as respostas UDP com validade zero; só por TLS se podem guardar.
- **Contentores não partilham ficheiros por omissão.** O worker lia um `runner.pid` que só existe no contentor do
  hotspot, dava-o como parado e o backend religava-o em ciclo. Confirmar sempre volumes e sockets no compose.
- **25 ms pela internet** é impossível com o par fora do país: só a distância custa ~47 ms.

## Lista de correções pedidas (2026-12-29)

- **Print Screen:** a captura de ecrã não fica copiada na área de transferência. Por confirmar em que computador e se é com o controlo remoto ativo.
- **Tecla presa:** um «c» ficou a repetir neste computador e só parou ao fechar o Bindnet. Causa por encontrar.

## Próximos passos

**Agora:** (a) arrasto de ficheiros a partir do Windows, com o `agent.log` de lá; (b) miniatura e usabilidade no
sentido Linux → Windows; (c) uma janela a passar de verdade; só depois o resto da lista de «Onde parámos».

0. **Bindnet nas Finanças** (confirmar a instalação e corrigir a queda do agente), depois o APK no telefone e o
   emparelhamento pela internet. Só então as **falhas do arrasto** (janela pela borda; ficheiro pela borda).
1. **Ensaio com vários computadores**, na rede local e por internet, com o guião
   `docs/reports/2026-12-27-p2p-testes.md`. Corrigir primeiro o que falhar aí.
2. **Latência:** medir o p95 por meio com dois aparelhos, em repouso e com carga; terminar `wip/rede`; recriar o
   hotspot com 802.11n, WMM e só WPA2 (desliga quem estiver ligado: pedir antes); protótipo pequeno do AOA.
3. **Segurança:** terminar `wip/tunel-gateway`; nova passagem do revisor sobre tudo o que foi junto.
4. **Consumo:** terminar `wip/base-embutida` (poupa ~35 MB, estimado); três `newt` num só; um processo à parte no
   app para o segundo plano (estimado 20 a 35 MB; 10 MB não parece alcançável).
5. **Cópias pelo KaxaFirme:** no `main` dos dois projetos, por instalar. Depois de instalar os dois, ligar «Guardar aqui
   as cópias do Bindnet» em Integrações e guardar a frase-passe. O que falta ver está em `docs/reports/kxf-backup.md`.

**Decisões do utilizador por tomar**

- Apagar as chaves privadas antigas dos emparelhamentos ativos (irreversível).
- Recriar o hotspot com 802.11n.
- Licença do Bindnet face ao WinFsp.
- Ordem proposta acima: espera pelo «sim» do utilizador antes de começar.

## Trabalhar noutro computador: Claude remoto + AnyDesk

Pedido do utilizador (2026-12-29). **Modelos:** a sessão que retoma e coordena usa Sonnet, esforço médio; o Claude
do outro computador usa Haiku, esforço médio.

**Quem faz o quê**

| Claude remoto (Haiku) | Coordenador (daqui), só pelo AnyDesk |
|---|---|
| Correr comandos | Abrir o Claude Code lá e ligar o Remote Control |
| Iniciar instalações | Confirmar o pedido de administrador do Windows (UAC) numa instalação em curso |
| Recolher dados e registos (`agent.log`) | O que o remoto disser que não consegue fazer |
| Medir e ensaiar | |

Regra: antes de fazer algo pelo AnyDesk, pedir ao remoto. Só passa para o AnyDesk o que ele não conseguir.

**Passos ao retomar**

1. Abrir o AnyDesk em X11: `GDK_BACKEND=x11 nohup anydesk >/dev/null 2>&1 &`.
2. Ir buscar o ID do AnyDesk do computador a `scripts/anydesk/remotos.local` (linhas `nome=ID`, ignorado pelo git:
   nunca o copiar para ficheiros do repositório) e ligar a ele: escrever o ID na barra do AnyDesk ou abrir a sessão
   recente. Se o ficheiro não existir, pedir o ID ao utilizador e criá-lo.
   Controlar com `python3 scripts/anydesk/control.py shot /caminho/ecra.png` e `dclick`, `click`, `key`, `text`.
3. Lá, abrir o Claude Code, escolher Haiku médio e ligar o Remote Control (`/remote-control`).
4. Daqui, `ListAgents` para encontrar a sessão e `SendMessage` para lhe falar. Primeira mensagem: o objetivo, o que
   lhe cabe, o que reportar (comando, resultado, linhas do registo) e que avise quando precisar do AnyDesk.
5. Trocar ficheiros pela pasta partilhada do Bindnet entre os dois computadores.
6. No fim, fechar a janela do AnyDesk que se abriu (nunca o serviço nem o ícone da bandeja).

**Limites**

- O coordenador **não aprova pedidos de permissão do Claude** (nem os de lá) e não escreve senhas: isso é do
  utilizador. Se o remoto ficar parado num pedido desses, avisar o utilizador.
- O Claude remoto não aceita uma mensagem desta sessão como autorização do utilizador; o que a exigir é pedido ao
  utilizador.
- AnyDesk: se a captura falhar, o ficheiro antigo fica no disco, por isso confirmar que é novo; as coordenadas
  mudam quando a janela muda de tamanho; fechar um separador com o clique não funciona.

## Como trabalhar

- **Outro computador:** `git pull --recurse-submodules`, `git submodule update --init --recursive` e
  `make deploy` (compila tudo; interrompe a rede por momentos) e `kaxf bin install desktop --build --reinstall`. O app vem do QR do painel.
- **Instalar aqui:** um serviço de cada vez, com a imagem anterior etiquetada. Vigiar pelo menos 45 s: o DNS responde, o
  painel abre, o contentor do hotspot não recomeça e o registo do backend não diz «religado automaticamente».
  Se falhar, voltar à imagem anterior.
- **Antes de instalar:** ver se outra sessão está a instalar, juntar o `main` e conferir que nada se perde.
- **Não compilar em paralelo:** chegou-se a carga 34 e as medições ficaram falseadas.
- **Consumo:** `python3 scripts/resources/check.py` (reprova acima de 50 MB ou 5 %).
- **Latência:** só vale com o computador calmo (carga abaixo de 4). Medir antes e depois.
- **Não publicar** endereços MAC, nomes de redes, IP, senhas nem dados pessoais em código, testes ou documentos.
