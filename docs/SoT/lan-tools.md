# Ferramentas de rede local

Funcionalidades da área **Rede local** que não fazem parte do hotspot em si.
Todas as operações privilegiadas passam por rotas específicas e validadas do
`worker`; nenhuma aceita comando ou filtro livre vindo do backend.

> A página **Diagnóstico** (simular rede má com `netem` e captura de pacotes com
> `tcpdump`) foi removida: sem rotas no backend, sem endpoints no worker e sem
> `tcpdump` na imagem do worker. A tabela `hotspot_device_impairments` (migração
> `20261222194000_device_impairments`) fica por apagar numa migração futura; o
> worker ainda retira qualquer `netem` antiga da classe de um dispositivo com limite.

## Estatísticas de consumo (`services/bindnet-backend/internal/hotspot/hotspot_daily_usage*.go`)

- A amostragem de 1 s por dispositivo do hotspot passa a somar os deltas
  de download/upload num acumulador em memória, gravado a cada minuto em
  `hotspot_device_daily_usage` (uma linha por MAC e dia, no fuso de
  operação; migração `20261222195000_device_daily_usage`). Deltas
  negativos (contador reiniciado) não descontam. Um reinício do backend
  perde no máximo o último minuto.
- **Rede local → Estatísticas** mostra o consumo total por dia (7, 30 ou
  90 dias, com os dias sem consumo a zero) e os 10 dispositivos que mais
  consumiram no período (`GET /api/hotspot/usage/daily?days=&mac=`).
- Os alertas de consumo vêm do monitor de notificações (ver
  [operations.md](operations.md#monitor-e-notificações)).

> Para usar uma pasta de outro computador sem copiar ficheiros, ver [folders.md](folders.md).

## Partilha de ficheiros (`services/bindnet-backend/internal/files`)

Substitui o LocalSend para o uso comum, sem instalar nada nos
dispositivos:

- **Serviços → Ficheiros**: envia ficheiros (até 128 MB, o mesmo
  `client_max_body_size` do nginx de borda) para a pasta `bindnet-files`
  do volume Docker `blob_data` (montado em `/blobs` no `backend`, pacote
  `internal/blobstore`: grava num temporário e renomeia, recusa chaves que
  saiam da pasta). Metadados em `shared_files` (migração
  `20261222197000_shared_files`).
- Cada ficheiro tem um link público `http://bindnet.local.com/api/files/s/<token>`
  (token de 48 hex, com QR no painel). Quem tiver o link descarrega sem
  login. «Gerar link novo» troca o token e revoga o anterior.
- **Página do link de um ficheiro** (`files/pages/single`, desenho C de
  `docs/propose/designer/explorador-publico`): a mesma para os ficheiros
  guardados (`/s/<token>`) e para os que passam pela aba de quem partilha
  (`/r/<token>`). Um browser recebe a página; `curl`, `wget` e `?download=1`
  recebem o ficheiro. `?view=1` mostra-o sem contar como descarga: o tipo sai
  da extensão, HTML vai como texto, e uma CSP com `sandbox` impede que o
  conteúdo corra (o PDF fica sem ela, senão o browser não o abre). A página não
  mostra caminhos nem nomes de nós.
- **Página do link de uma pasta** (`files/relay/viewer`, desenho D): Início,
  Galeria e Lista com a mesma doca. As miniaturas fazem-se no browser de
  quem vê, três de cada vez e só até 8 MB. Os escolhidos vão por
  `POST /r/<token>` (`p` = ficheiro, `d` = pasta) e voltam num .zip; só
  entra o que está na lista da partilha. Com a página à vista pergunta-se de
  5 em 5 s se há mudanças.
- **Senha e prazo de um link** (`files/linkrules`, tabela `file_link_rules`,
  migração `20270101220000_file_link_rules`): valem para qualquer link de
  ficheiro ou pasta, na rede local e fora dela, e mudam-se no painel
  (`PUT /api/files/links/<token>` com `password` e `hours`; o que não vier
  fica como está). Guarda-se só o resumo bcrypt. Quem acerta recebe um cookie
  de 12 h que só serve àquele link e deixa de valer se a senha mudar. Na
  rede local, cinco tentativas por minuto e endereço; pelo gateway, onde todos
  chegam com o mesmo endereço, 60 por minuto e link. A senha tem 6 caracteres
  ou mais. Antes da senha não se diz o nome da
  partilha. Se a base não responder, o link não abre. «Gerar link novo» leva
  a senha e o prazo para o link novo. `curl` não abre um link com senha.
- **Caixas de receção** (`file_drop_boxes`): link/QR temporário (1–168 h)
  para `http://bindnet.local.com/enviar/<token>`, uma página do portal onde
  um telemóvel envia ficheiros sem login (máx. 200 ficheiros por caixa).
  Fechar a caixa não apaga o que já chegou.
- **Pasta de destino da caixa** (`file_drop_boxes.host_folder`, migração
  `20261222235000_drop_box_host_folder`): ao criar a caixa escolhe-se (ou
  cria-se) uma subpasta de `BINDNET_HOST_FILES_DIR` (por omissão
  `$HOME/Bindnet`), montada em `/host-files` no `backend`. Cada ficheiro
  recebido continua no painel e é também copiado para essa pasta do host
  (`files/hostdir.go`): nunca substitui um ficheiro existente («nome (1).ext»),
  só escreve dentro da raiz (caminhos relativos, sem `..`, ligações
  simbólicas para fora recusadas) e dá aos ficheiros o dono da raiz. Uma
  falha na cópia fica só no log. `""` = só no painel, `"."` = a própria raiz.
- O envio é corpo cru (`POST ...?name=`), passado em fluxo para o disco. O
  nginx do frontend tem um `location /api/files` próprio, com
  `client_max_body_size 128m` e `proxy_request_buffering off`.
- Os links funcionam para quem resolve `bindnet.local.com` para este
  servidor (DNS do Bindnet), o mesmo requisito da página da CA.

### Relay do browser, painéis e histórico (`files/relay*.go`, `files/history.go`)

- **Enviar não guarda nada no Bindnet.** O painel («Enviar») aceita largar, colar
  (Ctrl+V) e escolher ficheiros e pastas (`webkitdirectory`). Cada ficheiro solto
  é uma partilha; cada pasta é uma partilha com os seus ficheiros (até 5000).
  A partilha (`POST /api/files/relay/shares`) vive **só em memória** no backend
  (`Hub`) e o `File` fica na aba que a criou.
- **Pipe sob pedido**: `GET /api/files/r/<token>` (sem login; 48 hex) faz o backend
  enviar um evento `pull` (início/fim) pelo SSE da aba dona; a aba lê
  `file.slice()` e envia blocos de ≤ 1 MiB com `PUT /api/files/relay/transfers/{id}?offset=`,
  e o backend só responde ao bloco depois de o escrever no cliente (contrapressão).
  Há `Range` (um intervalo), `HEAD` sem tocar na aba, 30 s de limite entre blocos e
  503 se a aba estiver offline. Pasta: `.zip` sem compressão gerado em fluxo
  (entradas pedidas uma a uma) ou `?p=<caminho>&download=1` por ficheiro; a página do
  link lista até 300 ficheiros.
- **A pasta acompanha o disco.** Cada pedido da página do link (abrir, `?status=1`, descarregar) faz o
  backend enviar `rescan` à aba dona (no máximo um a cada 4 s); a aba volta a percorrer a pasta (e espera
  nove vezes o tempo que isso demorou) e, se algo mudou, envia `PUT /api/files/relay/shares/{id}` com a
  validação e os limites do registo. Só a aba dona pode; id e link mantêm-se, e a pasta pode ficar vazia.
  A página compara a revisão da lista e pede `?list=1`, sem recarregar. Os ficheiros pedem-se pelo caminho
  (`?p=`), não pela posição. Sem handle (`webkitdirectory`, HTTP, outros browsers) a lista é a do momento
  da escolha e o cartão da partilha di-lo. Os ocultos (nome começado por ponto) nunca entram. As ligações
  simbólicas não são detetáveis pela API; o Chrome em Linux não as lista (experimentado). Uma pasta guardada
  antes disto só passa a ser acompanhada depois de a pessoa o aceitar no cartão.
- **Um pedido sem resposta não fica calado.** Se a aba não consegue servir um `pull` ou um `rescan`, envia
  `POST /api/files/relay/shares/{id}/refuse` com o motivo (fica no registo do backend e no cartão): a descarga
  falha logo e, se a aba não tem a partilha, esta fica offline até uma a retomar. Sem um único byte em 30 s,
  o backend fecha o canal de eventos dessa aba, que volta a abrir um. O painel também o reabre depois de um
  502.
- **Sobrevive a recarregar e a fechar o painel.** Em Chromium as partilhas usam
  handles da File System Access API (`showOpenFilePicker`/`showDirectoryPicker`,
  ou o handle de um item largado), guardados no IndexedDB (`lib/relay-store.ts`).
  Ao abrir o painel (`startRelay` no `AppLayout`) e a cada 8 s, o browser retoma
  as guardadas com o **mesmo id e link** (`POST /api/files/relay/shares` com `id` e
  `token`; também repõe as que um reinício do backend apagou). Se o browser pede
  permissão de leitura, a partilha mostra «Permitir leitura» (precisa de um clique).
  Com o painel fechado o link continua válido mas responde 503 («em espera») até
  um browser do dono o reabrir: o Bindnet não lê o disco do dono sem o browser.
  Ficheiros colados e browsers sem a API dão partilhas **temporárias** (só vivem
  enquanto a aba estiver aberta). Se outra aba já serve a partilha, a nova recebe
  409 e tenta de novo; uma partilha retirada de propósito fica com lápide no
  backend (410) e nenhum browser a ressuscita. Os links de abas offline duram 7
  dias. Até 200 partilhas por aba e 4 pedidos servidos em paralelo.
- **Link público pela malha (Pangolin)**: cada partilha tem o interruptor «Link público»
  (`POST /api/files/relay/shares/{id}/public`, exige o gateway configurado):
  `https://<gateway>/_bindnet/files/r/<token>` → `/api/files/pub/r/<token>`, que só
  serve o que está marcado (location própria no nginx do gateway, sem buffering).
  Envio a pares não existe para partilhas por relay.
- **Nome no caminho**: os links de descarga/pré-visualização usam `…/r/<token>/<nome>` (o nome é ignorado pelo servidor; serve só para o browser guardar com o nome certo se faltar o `Content-Disposition`).
- **Página do link** (`relay_viewer*.go`): ocupa a janela toda, paleta calma e três
  modos — *árvore* (com pré-visualização ao lado), *lista* e *grelha* com
  miniaturas (só imagens até 6 MB, carregadas quando ficam visíveis, 3 de cada vez)
  — com pesquisa, ordenação, navegação por pastas, ecrã cheio (setas, Esc) e
  pré-visualização direta de imagem, vídeo, áudio, PDF e texto (primeiros 256 KB),
  por `?view=1` (tipo fixado pela extensão, texto sempre `text/plain`, CSP com
  `sandbox`; não entra no histórico nem conta como download). `?status=1` devolve
  `{found, online}`: a página mostra «offline» e retoma sozinha.
- **Destino e origem** (`DevicePicker.tsx`): em Enviar e em Receber escolhe-se «Link ou
  QR»/«Caixa com QR» ou um computador ou celular da malha; não há separador próprio
  da malha (`#mesh`, de avisos antigos, abre Receber). Com um destino escolhido,
  largar, colar ou escolher envia logo para lá (`useDirectSend.ts`), um ficheiro de
  cada vez até 128 MB; uma pasta segue como os ficheiros que tem dentro.
- **Receber**: no topo, o que espera aceitação; depois a origem (caixa de receção, ou
  o que o computador escolhido partilha), os ficheiros guardados no servidor e o
  histórico.
- **Histórico** (`file_history`, migração `20261223220000_file_history`): `sent`
  regista a criação da partilha (`shared`) e cada descarga (`completed`/`failed`, IP,
  bytes; os pedidos com `Range` entram no histórico mas não contam como download);
  `received` regista cada ficheiro chegado por uma caixa (IP e nome da caixa).
  `GET|DELETE /api/files/history?direction=sent|received` (sessão). Apagar um
  ficheiro recebido não apaga a sua entrada.
- O SSE precisa de `proxy_buffering off` nos proxies (já está no frontend e nos sites
  gerados) e o backend envia `X-Accel-Buffering: no`.

### Partilhas do programa de computador (`bindnet-desktop/internal/links`)

O programa de computador usa o mesmo relay que a aba do painel, no lugar dela: regista a partilha, ouve
os pedidos em `relay/events` e envia os blocos pedidos. Nada se copia para o Bindnet.

- O link responde enquanto o programa estiver aberto e com sessão; guarda id e token em `links.json` (só a
  pessoa lê) e volta a registar-se com o mesmo endereço. Retirada no painel web, não volta.
- **Quem pode ler**: quem tiver o link, na rede local; de qualquer rede só com «Link público (Pangolin)»,
  desligado de origem. Só leitura. Retirar a partilha corta logo, também descargas a meio.
- **O que sai**: só ficheiros normais, dentro da pasta escolhida (`os.Root`). Ficam de fora os começados por
  ponto, as pastas de chaves (`.ssh`, `.gnupg`) e as ligações simbólicas; aplicam-se as recusas de pastas de
  [folders.md](folders.md). Um pedido só se serve se o caminho e o tamanho estiverem na lista feita no
  computador: o que vem do servidor não se toma como caminho.
- Até 5000 ficheiros por pasta. P2P entre nós continua a ser o das [pastas](folders.md), não o do link.

### Partilhas da pasta do servidor (`files/relay/hostshare`)

O backend faz de dono no relay para ficheiros e pastas de `BINDNET_HOST_FILES_DIR` (`/host-files`):
«Partilhar do servidor», no painel. Guardadas em `file_host_shares`, voltam com o mesmo link.

- **Quem cria**: só uma sessão do painel. **Quem lê**: quem tiver o link, na rede local; pela web só com
  «Link público (Pangolin)». Retirar corta logo.
- **O que sai**: ficheiros normais dentro da pasta montada (`os.Root`); nomes começados por ponto e ligações
  simbólicas ficam de fora. Até 5000 ficheiros.
- **Outras pastas do servidor**: monta-se lá dentro (`sudo mount --bind /caminho ~/Bindnet/nome`); o volume
  usa propagação `rslave`, por isso aparece sem reiniciar. O painel não monta nada no host.
- Não há envio P2P destas partilhas a nós: para isso há as [pastas](folders.md).

### Páginas públicas e malha (migração `20261222232000_file_peers`)

- O link de um ficheiro (`/api/files/s/<token>`) e o da caixa
  (`/api/files/box/<id>`) mostram, num browser (`Accept: text/html`), uma
  página própria e autocontida (`files/pages*.go`: CSS inline, claro/escuro,
  animações com `prefers-reduced-motion`, CSP restrita); `curl`/`wget` e
  `?download=1` continuam a receber o ficheiro. A caixa envia por XHR com
  progresso e largar-e-enviar.
- **Link público (Pangolin)**: «Link público» num ficheiro ou numa caixa
  (`public_link`) disponibiliza-o pelo gateway da malha
  (`https://<gateway>/_bindnet/files/s|box/<id>`, reescrito para
  `/api/files/pub/...`, que só serve o que está marcado). Exige o gateway
  configurado (Bindnets) e o nginx do gateway re-renderizado.
- **Entre Bindnets emparelhados ativos** (rotas de par em
  `/api/mesh/pairing/{id}/files/...`, assinadas como o resto do
  emparelhamento; pelo gateway: `/_bindnet/pairing/<id>/files/`, 128 MB):
  - *enviar* a um par (`PUT .../inbox`, corpo em fluxo; a assinatura cobre
    nome, tamanho e SHA-256, confirmados no fim): fica em `peer_files_in`
    como pendente e só entra em `shared_files` quando o operador do outro
    lado o aceita (ou é descartado e o blob apagado). Limites por par: 20
    pendentes, 1 GiB pendente, um envio de cada vez.
  - *visível para pares* (`shared_files.peer_visible`): os pares ativos
    listam-no e «Guardam aqui» (copiam-no, 128 MB).
- **Celulares emparelhados** (`files/peer_phone.go`) usam as mesmas rotas. O que
  enviam segue a regra dos pares (espera aceitação). No outro sentido o celular
  não recebe ligações: Enviar, «Enviar ficheiro» no cartão do celular
  (`POST /api/files/peers/{pid}/upload`) ou «Enviar a um par» deixam-no em
  `phone_files_out`, e é ele que lista e descarrega em `.../files/shared`. Cada
  celular só vê o que lhe foi enviado e o que é visível para pares.
- **O computador como ponte da malha** (`files/mesh_*.go`): um celular troca
  ficheiros com os outros nós através do seu computador, sem se emparelhar com eles.
  - Só para celulares a quem o dono libertou **tudo** (`OfferAll`); os outros
    recebem 403 e não veem os nós.
  - Celular → computador: `GET .../files/nodes` (nós, serviços de cada um e
    celulares a que se chega), `GET .../files/nodes/{nó}/shared[/{ficheiro}]` (em
    fluxo, sem guardar), `POST .../files/visibility` e `PUT .../inbox?to=<nó>`.
    O destino entra na assinatura.
  - Entre computadores: `GET .../files/phones` lista os celulares que aceitam a
    malha, e `PUT .../inbox?to=<celular>` entrega-lhes. Um computador nunca usa
    outro para chegar a um terceiro.
  - Um celular de outro nó tem o id `<emparelhamento>:<celular>`; a lista fica 30 s
    em memória.
  - Receber da malha é escolha do celular (`phone_mesh_visibility`, desligada por
    omissão). O remetente fica em `phone_files_out.from_*`, com os mesmos limites
    por remetente (20 ficheiros e 1 GiB por receber).
  - Migração `20261225160000_phone_mesh_files`.
- **Para a área de transferência**: quem partilha escolhe entre entregar um ficheiro e
  deixá-lo pronto a colar no destino, em qualquer sentido (celular, computador, outros
  nós e celulares deles). Segue pelo mesmo caminho dos ficheiros.
  - *Marca*: `clip=<prova>` no `PUT .../inbox`. A prova é um HMAC com a chave do
    emparelhamento sobre o que a assinatura do envio já cobre; errada, dá 401. Vai à
    parte para um nó antigo a ignorar e receber um ficheiro normal. No painel é
    `POST /api/files/peers/{pid}/upload?clipboard=1`. Coluna `clipboard` em
    `peer_files_in` e `phone_files_out` (migração `20261227070000_file_clipboard`).
  - *Nada se copia sem a pessoa saber*: o destino mostra «Copiar» na lista e no aviso
    do sistema. «Copiar sozinho» é escolha de cada aparelho, desligada por omissão; no
    celular só abrange o que vem do seu computador. No computador abrange todos os nós
    emparelhados.
  - *O que se cola*: `.txt` até 1 MB como texto (400 KB no Android); PNG e JPEG até
    16 MB como imagem; o resto fica na pasta de descargas e cola-se como ficheiro. Vários
    ficheiros do mesmo nó copiados com menos de 10 s entre si colam-se juntos. O painel
    no navegador só copia texto e imagens.
  - *Não fica guardado*: o computador lê com `GET /api/files/inbox/{id}/content` e apaga;
    o celular confirma com `DELETE .../files/shared/{id}`. O que ninguém copia apaga-se ao
    fim de 24 horas (limpeza de hora a hora). Nunca aparece na lista de ficheiros nem o
    conteúdo nos registos.
  - No Linux usa `xclip` ou `wl-clipboard`; no Windows, o PowerShell (compilado, não
    experimentado); no macOS só texto.
- Não testado com dois Bindnets reais.
