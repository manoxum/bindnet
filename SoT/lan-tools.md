# Ferramentas de rede local

Funcionalidades da área **Rede local** que não fazem parte do hotspot em si.
Todas as operações privilegiadas passam por rotas específicas e validadas do
`worker`; nenhuma aceita comando ou filtro livre vindo do backend.

## Inventário e Wake-on-LAN (`services/backend/internal/inventory`, `services/worker/controller/internal/lan`)

- O backend lê a tabela ARP do host a cada minuto (`GET /lan/neighbors` do
  worker, que lê `/proc/net/arp`). Só conta entradas completas e ignora
  `lo`, `docker0`, `br-*` e `veth*`. É só leitura: não há varrimento
  ativo da rede, por isso um dispositivo só aparece depois de trocar
  tráfego com o servidor ou passar por ele.
- Cada MAC visto fica em `lan_devices` (migração
  `20261222190000_lan_inventory`) com IP e interface mais recentes, data
  da primeira e da última vez visto, e fabricante pela base OUI local da
  imagem (`/usr/local/share/bindnet/oui.csv`, sem consulta externa). O
  fabricante só é preenchido uma vez. «Ligado» significa visto há menos
  de 3 minutos.
- O operador pode dar um nome amigável (até 80 caracteres) e remover
  linhas; um dispositivo removido volta a aparecer se for visto de novo.
- **Wake-on-LAN** (`POST /api/inventory/devices/{mac}/wake` → worker
  `POST /lan/wake`): envia o magic packet (6×`0xFF` + MAC ×16, UDP 9) para
  `255.255.255.255` e para o broadcast dirigido de cada interface IPv4
  ativa do host. O dispositivo tem de ter WoL ativo na BIOS/placa e estar
  num segmento ligado ao servidor. Cada envio fica na auditoria
  (`lan_device_wake`).

## Simular rede má (`services/worker/controller/internal/shaping/impairment.go`, `services/backend/internal/hotspot/hotspot_impairment*.go`)

- Página **Rede local → Diagnóstico**. Para um dispositivo ligado ao
  hotspot, acrescenta atraso (0–5000 ms), variação (≤ atraso,
  distribuição normal), perda (0–100 %) e taxa máxima (kbit/s) com uma
  qdisc `netem` pendurada na classe HTB do dispositivo, na interface do
  AP. Afeta só o sentido servidor → dispositivo (downloads e respostas);
  o atraso soma-se ao RTT. Há predefinições (3G, 2G/EDGE, Wi-Fi fraco,
  satélite, perda 10 %).
- É sempre temporária: `hotspot_device_impairments` (migração
  `20261222194000_device_impairments`) guarda os valores com `expires_at`
  (1 a 1440 minutos). Não há estado no worker: a simulação viaja no mesmo
  pedido de shaping por dispositivo (`POST /hotspot/shaping/device`,
  campo `impairment`) que o ciclo de reconciliação reenvia a cada 15 s.
  Depois de expirar, o próximo ciclo retira a `netem`. Ativar ou repor
  aplica na hora.
- Sem limite de taxa configurado, o worker cria a classe do dispositivo
  sem teto só para pendurar a `netem`, e remove-a quando a simulação
  acaba. O worker valida todos os valores; nada chega ao `tc` como texto
  livre. Cada ativação e reposição fica na auditoria.

## Captura de pacotes (`services/worker/controller/internal/capture`, `services/backend/internal/diagnostics`)

- Na mesma página: grava o tráfego de um dispositivo do hotspot
  (`tcpdump host <IP>`) ou de todo o hotspot, na interface real do AP,
  durante 5–120 s e no máximo 100 000 pacotes, para um `.pcap` que o
  painel descarrega (para abrir no Wireshark). O filtro é montado no
  worker a partir de um IP validado; não existe filtro livre.
- Só uma captura de cada vez; o worker guarda as últimas 10 em
  `/var/lib/bindnet-captures` (sistema de ficheiros do container, sem
  volume: perdem-se ao recriar o worker). O backend transmite o ficheiro
  sem o carregar inteiro em memória. Cada captura iniciada fica na
  auditoria (`packet_capture_started`).
- A imagem do worker passa a instalar `tcpdump`; é preciso reconstruir a
  imagem para a captura funcionar.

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
  `client_max_body_size` do nginx de borda) para o bucket `bindnet-files`
  do MinIO do stack. O backend fala S3 com assinatura SigV4 feita só com a
  biblioteca padrão (`files/s3.go`, testada contra o vetor oficial da
  AWS), com as credenciais `MINIO_ROOT_USER`/`MINIO_ROOT_PASSWORD`. O
  bucket é criado no arranque. Metadados em `shared_files` (migração
  `20261222197000_shared_files`).
- Cada ficheiro tem um link público `http://bindnet.local.com/api/files/s/<token>`
  (token de 48 hex, com QR no painel). Quem tiver o link descarrega sem
  login. «Gerar link novo» troca o token e revoga o anterior.
- **Caixas de receção** (`file_drop_boxes`): link/QR temporário (1–168 h)
  para `http://bindnet.local.com/enviar/<token>`, uma página do portal onde
  um telemóvel envia ficheiros sem login (máx. 200 ficheiros por caixa).
  Fechar a caixa não apaga o que já chegou.
- O envio é corpo cru (`POST ...?name=`), passado em fluxo ao MinIO. O
  nginx do frontend tem um `location /api/files` próprio, com
  `client_max_body_size 128m` e `proxy_request_buffering off`.
- **Depende de um MinIO que aceite S3:** a imagem `aistor` atual, sem
  licença, recusa tudo (ver «Cópias de segurança» em
  [operations.md](operations.md)).
- Os links funcionam para quem resolve `bindnet.local.com` para este
  servidor (DNS do Bindnet), o mesmo requisito da página da CA.
