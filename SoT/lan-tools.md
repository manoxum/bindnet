# Ferramentas de rede local

Funcionalidades da área **Rede local** que não fazem parte do hotspot em si.
Todas as operações privilegiadas passam por rotas específicas e validadas do
`worker`; nenhuma aceita comando ou filtro livre vindo do backend.

> A página **Diagnóstico** (simular rede má com `netem` e captura de pacotes com
> `tcpdump`) foi removida: sem rotas no backend, sem endpoints no worker e sem
> `tcpdump` na imagem do worker. A tabela `hotspot_device_impairments` (migração
> `20261222194000_device_impairments`) fica por apagar numa migração futura; o
> worker ainda retira qualquer `netem` antiga da classe de um dispositivo com limite.

## Estatísticas de consumo (`services/backend/internal/hotspot/hotspot_daily_usage*.go`)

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

## Partilha de ficheiros (`services/backend/internal/files`)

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
- Não testado com dois Bindnets reais.
