# bindnet

Stack Docker Compose de infraestrutura de rede local: hotspot Wi-Fi
compartilhado, DNS split-horizon para domínios locais, uma UI para
administrar sites (nginx de borda, gerido pelo painel em `nginx.local.com`), e um painel web próprio
(`services/bindnet-frontend` + `services/bindnet-backend` + `services/bindnet-worker`) para
gerenciar hotspot/DNS e emitir/gerenciar certificados TLS assinados por
uma CA local, sem precisar mexer em shell/`.env` manualmente. O painel
também é a porta de entrada para o banco de dados principal
(PostgreSQL), a trilha de auditoria (CloverDB embutida no backend) e armazenamento
de arquivos em disco (volume Docker).

> Regras de negócio detalhadas por serviço: veja [docs/SoT/](docs/SoT/README.md).
> Diretrizes para ferramentas de IA trabalhando neste repo:
> veja [AGENTS.md](AGENTS.md).

## Os dois maiores desafios do projeto

Tudo o que se faz aqui é medido por estes dois pontos, antes de qualquer função nova:

1. **Latência e qualidade**: imagem, som, rato e teclado com o menor atraso possível e a
   maior nitidez, em qualquer sentido e em qualquer canal. O atraso é o que mais incomoda
   nas soluções que já existem; aqui nenhuma alteração o pode piorar.
2. **Segurança**: o Bindnet abre o ecrã, o teclado, os ficheiros e a rede de uma pessoa.
   Sem acordo válido não há ligação, e cada sessão dá só o que foi combinado.

São desafios permanentes, nunca dados por concluídos. As regras que daí resultam estão em
[AGENTS.md](AGENTS.md).

## Arquitetura

```
                 (clientes Wi-Fi: celular, notebook, etc.)
                                │
                          rede "xCosta" (WIFI_SSID)
                                │
                    ┌───────────────────────┐
                    │   hotspot (create_ap) │  privileged, network_mode: host
                    │   WIFI_INTERFACE → AP │
                    └───────────┬───────────┘
                                │ NAT para internet via uplink virtual
                                │
                    ┌───────────────────────┐
                    │  dns-provider (Go)    │  network_mode: host
                    │  split-horizon TLDs   │  3 sockets: host/
                    │  locais, 3 views      │  container/hotspot
                    └───────────────────────┘

                    ┌───────────────┐   unica porta publica: 80/443
                    │  nginx (borda)│◄──┐ admin.bindnet.local.com, bindnet.
                    │  80 / 443     │   │ local.com, nginx.local.com, apps
                    └───────────────┘   │
                                        │
      ┌──────────┐   ┌──────────┐   ┌──────────┐   ┌───────────────────────────┐
      │ frontend │──►│ backend  │──►│  worker  │   │ postgres             │
      │10.91.0.1 │   │10.91.0.1 │   │ (socket) │   │  (rede interna, sem porta)│
      └──────────┘   └────┬─────┘   └──────────┘   └───────────────────────────┘
                          │              ▲
                          └──────────────┘
                     backend fala com o postgres direto (rede "proxy");
                     dns-provider fala com o postgres por IP fixo (nao
                     enxerga a DNS do Docker em network_mode:host); so o
                     nginx de borda publica portas (80/443)
```

- **hotspot** (`services/bindnet-worker/hotspot/`) — cria o ponto de acesso
  Wi-Fi (via `create_ap`), compartilhando a internet de
  `INTERNET_INTERFACE`.
- **dns-provider** (`services/bindnet-worker/dns/`) — servidor DNS Go próprio
  (não usa CoreDNS): resolve TLDs locais (`DNS_LOCAL_TLDS`) de forma
  diferente conforme quem pergunta (host/container/hotspot, ver
  [docs/SoT/edge-and-ca-page.md](docs/SoT/edge-and-ca-page.md)), usa `server_name` declarados no nginx de borda como
  anúncios locais, trata zonas concretas de discover (`DOMAINS`, ex.:
  `costa.bnet`) como domínios locais anunciados aos peers, e roteia
  domínios remotos conhecidos por próximo salto entre servidores
  Bindnet vizinhos cadastrados no Postgres pelo painel: domínio local resolve
  normalmente, domínio remoto conhecido é encaminhado (proxy real) para
  o próximo salto, e o resto é encaminhado para DNS público.
- **nginx** (`services/bindnet-nginx/`) — nginx de borda (imagem oficial
  Debian), **único serviço com portas publicadas (80/443)**. Substituiu o
  antigo `nginx-ui`: usa o mesmo volume `nginx_config`; os sites são
  geridos pela página **Nginx** do painel (`https://nginx.local.com`:
  listar, editar, ativar/desativar, validar com `nginx -t`) e pelas
  publicações do KaxaFirme. Não recebe `/var/run/docker.sock`; validar e
  recarregar passa pelo `worker` (`/edge/activate`, `/edge/check`).
- **nginx-migrate** — job one-shot que corre antes do `nginx` em cada deploy:
  remove pelo `worker` o container órfão do antigo `nginx-ui` (que ocupava
  80/443), passa `proxy_pass` com nomes fixos a resolução por pedido e põe em
  quarentena sites que impeçam o `nginx -t`. Ver
  [docs/SoT/edge-nginx-and-apps.md](docs/SoT/edge-nginx-and-apps.md).
- **worker** (`services/bindnet-worker/controller/`) — único serviço com
  acesso privilegiado ao host (`docker.sock`, NetworkManager,
  `network_mode: host`); orquestra hotspot/dns-provider e expõe uma
  API interna restrita via socket Unix, usada só pelo `backend`.
- **backend** (`services/bindnet-backend/`) — API pública do painel de gestão
  (login, regras de negócio, agrega status, emite/gerencia
  certificados assinados por uma CA local armazenada no Postgres);
  nunca toca o host diretamente, delega tudo privilegiado ao `worker`.
- **frontend** (`services/bindnet-frontend/`) — interface web (React) do
  painel de gestão, consumida pelo navegador.
- **postgres** — banco de dados principal do stack (dados de
  certificados, ver [docs/SoT/certificates.md](docs/SoT/certificates.md)); imagem oficial, sem pasta
  própria em `services/`.
- **CloverDB** — banco de documentos embutido no `backend` (volume `clover_data`): trilha de auditoria do painel e trace de consumo de crédito. Sem container próprio.
- **migration** (`services/bindnet-migration/`) — job Node.js/Prisma que roda
  `prisma migrate deploy` no Postgres e encerra; `backend` só sobe
  depois dele terminar com sucesso.

## Pré-requisitos

- Linux com Docker Engine + Docker Compose v2 (`docker compose ...`).
- Para o hotspot: placa Wi-Fi compatível com modo AP e NetworkManager
  instalado — o `worker` (que roda com `network_mode: host` e acesso a
  `/run/dbus`) reconfigura o NetworkManager por dentro do container via
  `nmcli`; não é mais necessário `sudo` no host nem scripts externos, o
  painel faz isso pelos botões "Iniciar"/"Parar" do hotspot.
- Opcional: Go 1.25+ e Node 22+ apenas se quiser compilar/rodar
  `backend`/`worker`/`migration` fora do Docker.

## Configuração inicial

1. Ajuste o arquivo de ambiente principal para a sua máquina
   (interfaces de rede, SSID, senha, etc.):

   ```bash
   cp .env.example .env.main
   $EDITOR .env.main
   ```

   Veja os comentários em [.env.example](.env.example) para o
   significado, obrigatoriedade e valor padrão de cada variável.
   O fluxo oficial usa `promote.yml` + `.env.main`; `.env` continua
   reservado como fallback local/legado e não deve ser commitado.

2. Os volumes Docker do stack (`nginx_config`,
   `nginx_ui_data`, `www_data`, `cert_proxy_data`,
   `admin_data`, `postgres_data`, `clover_data`,
   `blob_data`) são volumes gerenciados pelo Docker Compose,
   sem `name:` fixo e sem `external: true` — o próprio
   `docker compose up` cria cada um automaticamente na primeira vez
   que sobe o stack, dentro do projeto Compose em uso. Não é preciso
   rodar `docker volume create` manualmente.

   `cert_proxy_data` é legado (do antigo `cert-proxy`, já
   removido): hoje só é usado, uma única vez, para o `backend` importar
   a CA existente para o Postgres. `postgres_data` passa a
   guardar a chave privada dessa CA — trate-o com o mesmo cuidado que o
   volume antigo (nunca apagar/recriar sem entender que isso invalida a
   confiança já estabelecida nos dispositivos do usuário). **Como esses
   volumes não são `external`, `docker compose down -v` os apaga —
   nunca rode `down -v` neste stack.**

   (`worker_ipc`, usado só para o socket Unix entre `backend` e
   `worker`, também não precisa ser criado manualmente — é recriado a
   cada subida.)

## Subindo os serviços

### Nginx de borda (sem mexer na rede/Wi-Fi do host)

```bash
docker compose up -d nginx
```

### Hotspot Wi-Fi completo (hotspot + DNS split-horizon)

Ligar/desligar o hotspot é feito pelo painel de gestão web (botões
"Iniciar"/"Parar" na tela "Hotspot"), não por scripts externos — o
`worker` já reconfigura o NetworkManager (marca/desmarca
`WIFI_INTERFACE` como não-gerenciada) e sobe/derruba `hotspot` +
`dns-provider` internamente, exatamente como um script `sudo` faria,
mas por dentro do container privilegiado. Suba pelo menos
`worker`/`backend`/`frontend` (veja "Painel de gestão web" abaixo) e
use a UI; subir o painel sozinho não inicia `hotspot` nem
`dns-provider`.

⚠️ Iniciar o hotspot desconecta a placa Wi-Fi (`WIFI_INTERFACE`) do uso
normal como cliente enquanto estiver ativo. Use o botão "Parar" para
reverter isso de forma limpa. Se o host continuar mostrando "No Wi-Fi
Adapter Found" depois de uma queda/restart fora do painel, use
"Recuperar Wi-Fi" na tela "Hotspot Wi-Fi".

### Painel de gestão web

O painel depende de `postgres`/`migration` estarem prontos
antes do `backend` subir (o Compose já garante essa ordem via
`depends_on`):

```bash
docker compose up -d postgres migration worker backend frontend
```

Numa instalação nova, abra **http://localhost** no próprio computador e escolha utilizador,
senha e domínio base ([assistente](docs/SoT/admin-panel.md#primeiro-arranque-assistente); num
servidor sem ecrã, `ssh -L 8532:127.0.0.1:8532 servidor` e `http://localhost:8532`). O painel fica em
`https://admin.bindnet.<domínio>`; nas instalações anteriores o domínio é `local.com`, usado nos
exemplos abaixo. Quem preferir sem assistente define `ADMIN_USERNAME`/`ADMIN_PASSWORD` (e
`BASE_DOMAIN`) no ambiente; se mudarem, o hash persistido é atualizado no arranque seguinte. Pelo painel dá para ligar/desligar o
hotspot, editar SSID/senha/canal, ver clientes conectados, editar TLDs
locais do DNS e emitir/listar/revogar/baixar certificados TLS assinados
por uma CA local — sem precisar rodar `docker compose`/editar `.env`
manualmente no dia a dia.

O login permanece entre visitas e reinícios: a sessão não expira no
servidor, e o cookie persistente é renovado a cada visita ao painel.
Sair, apagar os cookies ou trocar as credenciais exige novo login.

Ao abrir `bindnet.local.com` no próprio computador que hospeda o Bindnet,
a raiz redireciona para `admin.bindnet.local.com`; nos outros dispositivos,
continua sendo o portal cativo. Para manter o portal também no host, defina
`PORTAL_HOST_REDIRECT_ENABLED=false` no ambiente de implantação. O padrão
é `true`; a opção é lida pelo backend na inicialização. Para espreitar o portal
no host sem mudar a opção, abra `bindnet.local.com/portal` (vale até fechar o
navegador).

### Tudo junto

```bash
docker compose up -d
```

## Variáveis de ambiente

Referência completa e comentada em [.env.example](.env.example).
Resumo das mais relevantes:

| Variável | Obrigatória | Padrão | Descrição |
|---|---|---|---|
| `WIFI_INTERFACE` | sim | — | interface Wi-Fi física que vira o AP |
| `INTERNET_INTERFACE` | sim | — | interface real com saída para a internet, ou `auto` (melhor interface real entre as rotas padrão, por velocidade reportada); pode ser igual a `WIFI_INTERFACE` se a placa suportar AP+STA concorrente |
| `BINDNET_UPLINK_INTERFACE` | não | `bn-uplink` | interface dummy estável entregue ao `create_ap`; o Bindnet alimenta essa interface com NAT/forward da interface real escolhida |
| `UPLINK_MONITOR_INTERVAL` | não | `10` | intervalo, em segundos, para reavaliar a melhor fonte quando `INTERNET_INTERFACE=auto` |
| `WIFI_SSID` | sim | — | nome da rede Wi-Fi criada |
| `WIFI_PASSWORD` | sim | — | senha WPA2 da rede |
| `WIFI_COUNTRY` | não | `ST` | código regulatório de país |
| `WIFI_CHANNEL` | não | `auto` | canal fixo ou seleção automática por varredura |
| `WIFI_CHANNEL_CANDIDATES` | não | por banda | candidatos avaliados na seleção automática |
| `WIFI_FREQ_BAND` | não | `auto` | `2.4`, `5` ou seleção automática por capacidade da placa |
| `HOTSPOT_GATEWAY` | não | `192.168.12.1` | IP do hotspot na rede local |
| `HOTSPOT_DNS_FALLBACKS` | não | `1.1.1.1,8.8.8.8` | DNS públicos entregues depois do gateway Bindnet no DHCP, para navegação continuar se o `dns-provider` reiniciar |
| `HOST_SOURCE_CIDR` | não | vazio | IP/CIDR da interface LAN onde o `dns-provider` escuta consultas encaminhadas por peers Bindnet |
| `DNS_LOCAL_TLDS` | não | `<domínio base>,local,test,example` | TLDs resolvidos como locais pelo `dns-provider` |
| `DOMAINS` | não | vazio | TLDs/raízes amplas ou zonas concretas que participam do discover mode; zonas concretas como `costa.bnet` são anunciadas como locais |
| `DISCOVER_REMOTE_ROUTES` | não | `auto` | `auto` aprende vizinhos remotos anunciados pelo peer direto; `manual` exige adicionar esses vizinhos pelo painel |
| `DISCOVER_NODE_NAME` | não | hostname do container | nome deste servidor na malha de descoberta |
| `DISCOVER_PORT` | não | `8531` | porta HTTP onde este nó expõe sua tabela de rotas aos peers |
| `ADMIN_USERNAME` / `ADMIN_PASSWORD` | não | — | administrador sem passar pelo assistente |
| `BASE_DOMAIN` | não | `local.com` | domínio base, só quando o administrador vem do ambiente |
| `SETUP_PORT` | não | `8532` | porta do assistente, publicada só em `127.0.0.1` |
| `BACKEND_PORT` | não | `8090` | porta interna da API (publicada só em `10.91.0.1`, a bridge `proxy`) |
| `FRONTEND_PORT` | não | `9090` | porta interna do frontend (escuta só em `10.91.0.1`) |
| `PORTAL_HOST_REDIRECT_ENABLED` | não | `true` | redireciona a raiz do portal ao painel somente no próprio host |
| `POSTGRES_USER` / `POSTGRES_PASSWORD` / `POSTGRES_DB` | sim | — | credenciais do banco principal (dados de certificados) |
| `CA_COMMON_NAME` | não | `Bindnet Local Development CA` | nome (CN) da CA local, só na primeira geração |
| `TZ` | não | `UTC` | só sobrepõe o fuso dos containers; o fuso de operação é pedido no setup inicial (tabela `panel_config`) |

As regras de resolução automática de canal/banda do hotspot estão
detalhadas em [docs/SoT/hotspot-radio.md](docs/SoT/hotspot-radio.md).

## Domínios locais automáticos

Ao iniciar a versão atualizada do stack, o backend cria automaticamente os
sites e certificados HTTPS ausentes, usando a CA local da instalação:

- Painel: **https://admin.bindnet.local.com**
- Portal: **https://bindnet.local.com**
- Gestão do nginx: **https://nginx.local.com**

Os quatro nomes resolvem pelo DNS Bindnet sem cadastro manual. `local.com` é o domínio das
instalações antigas; numa nova é o escolhido no assistente. Sites e
certificados existentes são preservados. O arranque aguarda o nginx de borda e
recarrega sua configuração após `nginx -t`, sem reiniciar os serviços de rede.
A zona local padrão é o domínio base (`DNS_LOCAL_TLDS`), ativa logo depois do assistente.
Cada dispositivo precisa usar o DNS Bindnet e instalar a CA da instalação
para acessar sem avisos. A página **http://bindnet.local.com/ca** orienta a
instalação. A gestão do nginx usa o login do painel.

## Aplicações compatíveis (Integrações → Aplicações)

O separador **Aplicações** lista as aplicações compatíveis com o Bindnet,
começando pelo KaxaFirme. O backend pede ao `worker` um varrimento da rede
`wnet` (containers com a etiqueta `io.bindnet.app`, ou o frontend de um
KaxaFirme antigo) e marca cada aplicação como *sem deploy*, *com deploy e
sem integração* ou *integrada*. **Integrar** faz tudo sozinho:

1. reserva `<subdomínio>.local.com` (ex.: `kaxafirme.local.com`) e emite o
   certificado pela CA local;
2. cria o site no nginx de borda apontando para o container pela `wnet`
   (validado com `nginx -t`, desfeito se falhar);
3. se a aplicação consome a API do Bindnet (etiqueta
   `io.bindnet.app.pair`), emite um token de integração **sem expiração
   (revogável)** e entrega-o, com a CA e o endereço
   `https://admin.bindnet.local.com`, no endpoint de emparelhamento da
   aplicação — já pelo domínio novo.

Remover a integração apaga o site e revoga o token. Etiquetas que uma
aplicação nova declara no compose do seu frontend: `io.bindnet.app`
(id do catálogo), `io.bindnet.app.port`, `io.bindnet.app.subdomain` e,
opcionalmente, `io.bindnet.app.pair`.

## Confiando na CA local (HTTPS sem avisos)

A gestão de certificados agora é feita pelo painel de gestão web
(`services/bindnet-backend`), não mais por um proxy público anônimo — o nginx de
borda termina HTTPS nas portas 80/443. Para baixar a CA:

1. Acesse o painel (`https://admin.bindnet.local.com`, ou
   `http://bindnet.local.com/ca` antes de confiar na CA) e faça login.
2. Vá em "Certificados" e clique em "Baixar CA" ou, no próprio servidor
   Linux onde o Bindnet roda, clique em "Instalar localmente".

Importe o arquivo baixado (`bindnet-local-ca.crt`) no armazém de
confiança do sistema operacional ou do navegador que for acessar
sites assinados por essa CA. A instalação local pelo painel é delegada
ao `worker`: ele grava a CA em
`/usr/local/share/ca-certificates/bindnet-local-ca.crt` e executa
`update-ca-certificates` no host Linux. Diferente do antigo `cert-proxy`,
certificados para domínios específicos não são mais emitidos
automaticamente por SNI — use o formulário "Emitir certificado" na
mesma tela para gerar um certificado para um domínio/IP específico.

Se você está migrando de uma instalação anterior com `cert-proxy`: a
CA já existente (e já confiada nos seus dispositivos) é importada
automaticamente para o Postgres no primeiro boot do `backend`, desde
que o volume `cert_proxy_data` ainda exista — nenhuma ação
manual é necessária, e os dispositivos que já confiam na CA antiga
continuam funcionando sem precisar reimportar nada (veja
[docs/SoT/certificates.md](docs/SoT/certificates.md)).

## Operação

Sem alvo, `make` executa `docker compose --env-file .env.main up --build -d`
(também disponível em `make up`). Os restantes alvos mantêm o fluxo do
submódulo `bin/promote`; `promote.yml` define estágio atual, arquivos Compose,
volumes/overlays de dev e segredos declarados.

Comandos principais:

```bash
make            # docker compose --env-file .env.main up --build -d
make dev        # bin/promote dev
make run-local  # service
make run-infra
make run-service
make stop-all
make dist       # resolve includes para deployment/
```

### Instalar neste computador

```bash
make deploy                                        # implanta em Docker
kaxf bin install desktop --build --reinstall       # instala o programa no menu
kaxf bin installer desktop --build                 # instaladores do programa: Linux, Windows e macOS
kaxf bin installer native --build -p linux-amd64   # Bindnet completo para Linux, sem Docker
```

`make deploy` compila as imagens e inicia o stack (o que pode interromper a rede
em uso); `kaxf bin install desktop` instala o **Bindnet** no menu: ícone na bandeja, pedidos, ficheiros e
controlo do serviço ([docs/SoT/desktop.md](docs/SoT/desktop.md)). Com ele aberto, um só rato e
teclado servem os computadores e celulares emparelhados, e vê-se o ecrã do outro
([docs/SoT/remote-control.md](docs/SoT/remote-control.md)). Os instaladores ficam em
`dist/` e exigem o KaxaFirme (`kaxf`). Para usar o Bindnet num Linux sem Docker,
ver [docs/SoT/native.md](docs/SoT/native.md).

### Atalho de desenvolvimento no Linux

Como no Wharnex, `make install-dev` instala um launcher ligado a este
checkout, sem sudo. Requer Python 3 com Tk (`python3-tk` em Debian/Ubuntu),
Docker Engine, o plugin Docker Compose v2 e `xdg-open`.

```bash
make install-dev
```

Abra **Bindnet (desenvolvimento)** no menu de aplicações ou execute
`make start-dev`. A tela de abertura apresenta a versão, valida Docker e
o ambiente existente (`.env.<current_stage>` de `promote.yml`, com fallback
para `.env`) e pede confirmação antes de compilar/iniciar o stack. O Docker
deve estar iniciado e acessível ao utilizador sem sudo. Nenhum serviço é
iniciado durante a instalação do atalho.

Depois da confirmação, o launcher compila as imagens com os Dockerfiles
normais (incluindo o build React/TypeScript e os binários Go), reutilizando
o cache do Docker. Cria as redes externas `wnet`/`dbnet` apenas se faltarem,
sobe o projeto Compose `bindnet` e aguarda o painel e a API através de
**https://admin.bindnet.local.com** antes de abrir esse endereço no
navegador padrão. O arranque pode reativar o hotspot conforme a configuração
guardada no painel e interromper a rede em uso.

O domínio deve resolver para esta máquina, com o site HTTPS do nginx de borda
configurado para o gateway e a CA local já confiada pelo sistema/navegador
(veja [docs/SoT/edge-and-ca-page.md](docs/SoT/edge-and-ca-page.md)). Numa instalação
nova, prepare o ambiente com `scripts/gen-secrets.sh --out .env.main` e
revise-o. Se DNS/TLS ainda não estiverem configurados, o launcher indica
o acesso direto ao painel por `http://10.91.0.1:9090` (só no próprio host;
ou `FRONTEND_PORT`)
para concluir essa configuração; os serviços permanecem ativos.

O launcher preserva ambientes, configurações e volumes existentes. Os
registos ficam em `.harness/logs/launcher.log` e também podem ser consultados
na tela de abertura. Reexecutar `make install-dev` atualiza o atalho para o
checkout atual. Para desenvolvimento com recarregamento de código, continua
disponível o fluxo `make dev`/`make watch` do `bin/promote`.

`make check-launcher` valida instalação e ciclo de arranque com comandos
Docker simulados, sem iniciar containers ou tocar na rede física.

O compose é dividido em camadas:

- `docker-compose.infra.yml`: Postgres (o nginx de borda e o `nginx-migrate` estão em `docker-compose.services.yml`).
- `docker-compose.services.yml`: migration, dns-provider, hotspot, worker, backend e frontend.
- `docker-compose.assets.build.yml`: contextos de build dos serviços próprios.
- `docker-compose.deploy.yml`: agregador de infra + services.
- `docker-compose.yml`: agregador principal usado por `bin/promote`.

## Estrutura do repositório

```
bin/                    # submodulo docker-cli; fornece bin/promote
promote.yml             # configuracao operacional do bin/promote
Makefile                # atalhos oficiais para bin/promote
docker-compose*.yml     # camadas Compose (infra/services/assets/deploy)
.env.example            # template documentado de variáveis (versionado)
.env.main               # ambiente principal usado por promote.yml/current_stage
scripts/                # utilitarios especificos do Bindnet
services/
  bindnet-frontend/       # React (Vite) - UI do painel de gestão, container próprio
  bindnet-backend/        # Go - API pública do painel (auth, hotspot/DNS, certificados)
  bindnet-remote/         # Rust - agente de controle remoto, embutido no programa de computador
  bindnet-migration/      # Node/TS + Prisma - roda "prisma migrate deploy" no Postgres e encerra
  worker/
    controller/             # Go - único serviço com docker.sock/NetworkManager/host network
    hotspot/                # Dockerfile + entrypoint.sh do serviço "hotspot" (create_ap)
    dns/                    # Go - servidor DNS split-horizon proprio do "dns-provider" (sem CoreDNS)
docs/SoT/                   # fonte de verdade e regras de negócio do projeto
AGENTS.md                   # diretrizes para ferramentas de IA neste repo
```

`postgres` é uma imagem oficial configurada só no
`docker-compose.infra.yml`/`.env.main` — não tem pasta própria em
`services/`.

## Troubleshooting

- **Rede Wi-Fi não aparece depois de clicar em "Iniciar" no painel**:
  confira `docker compose logs hotspot`; verifique se `WIFI_INTERFACE`
  suporta modo AP (`iw list` deve listar `AP` em "Supported interface
  modes").
- **Ubuntu/GNOME mostra "No Wi-Fi Adapter Found" após usar o hotspot**:
  na tela "Hotspot Wi-Fi", clique em "Recuperar Wi-Fi". O painel para
  `hotspot`/`dns-provider`, recarrega o NetworkManager e devolve
  `WIFI_INTERFACE` ao controle normal do sistema.
- **`dns-provider` não sobe / fica esperando IPs**: ele detecta os
  gateways das bridges Docker existentes no host, lê os IPs de
  `HOST_SOURCE_CIDR`, espera esses IPs e `127.0.0.1` existirem como IPs
  na máquina antes de iniciar. O listener de `HOTSPOT_GATEWAY` é aberto
  depois, automaticamente, quando o hotspot criar esse IP.
- **Domínio local não resolve no host**: ao aplicar o DNS, o worker cria
  ou atualiza a conexão dummy `bindnet-dns` no NetworkManager, apontando
  `DNS_LOCAL_TLDS` e `DOMAINS` como rotas DNS (`~dominio`) para
  `127.0.0.1`. Confirme o estado efetivo com `resolvectl status bn-dns`.
- **Domínio local não resolve dentro de containers de outros projetos**:
  o deploy (`docker compose --env-file .env.main up --build -d`) já
  roda o job `docker-host-config`, que grava o DNS do `bindnet` em
  `/etc/docker/daemon.json` e, na primeira vez, reinicia o Docker do
  host e retoma o deploy sozinho (acompanhe com
  `journalctl -u bindnet-docker-dns-apply`). Para só editar o arquivo sem
  reiniciar, use `DOCKER_DNS_RESTART=false`. Alternativa manual:
  `sudo scripts/configure-docker-dns.sh`. O mesmo job registra o runtime
  `bindnet-runc`, que injeta a CA local (`NODE_EXTRA_CA_CERTS` + bundle) em
  todo container **criado depois**: containers antigos precisam ser
  recriados para confiar na CA (erro típico:
  `unable to verify the first certificate`). Sem
  isso, o DNS embutido do Docker (`127.0.0.11`) encaminha para o
  resolver do host e recebe a resposta da view host (`127.x.y.z`) em
  vez da view container (gateway Docker detectado no host).
- **O painel não abre numa instalação nova**: falta o assistente, em `http://localhost` neste
  computador. Com `ADMIN_USERNAME`/`ADMIN_PASSWORD` no `.env.main`, manter ambas definidas
  faz o backend sincronizar o login com o env principal a cada boot; deixar
  ambas vazias reaproveita o `/data/admin.json` já persistido.
- Quem ligou o segundo passo na entrada e perdeu o telefone e os códigos de recuperação
  desliga-o com `docker compose --env-file .env.main exec backend backend second-step reset`
  (ver [docs/SoT/admin-panel.md](docs/SoT/admin-panel.md#saída-de-emergência)).
- **`backend` não sobe / erro ao conectar no Postgres**:
  confirme que `POSTGRES_PASSWORD` estão definidos no
  `.env.main` e que os containers `postgres` está rodando e
  saudáveis (`docker compose ps`); o `backend` só sobe depois do
  `migration` terminar com sucesso, então também vale checar
  `docker compose logs migration`.

## Nota de segurança do painel de gestão

- `/var/run/docker.sock` (montado só no `worker`) dá acesso
  root-equivalente ao host — por isso `backend` e `frontend` nunca o
  montam, e a API interna do `worker` é uma lista fechada de ações
  (nunca "exec arbitrário").
- Zero exposição de portas: só o nginx de borda publica 80/443. O
  `backend` é publicado apenas em `10.91.0.1` (gateway da bridge
  `proxy`) e o `frontend` escuta só nesse IP; o Postgres
  não publica nada. Exceções inerentes ao `network_mode: host`:
  DNS (53) e DHCP do `dns-provider`/`hotspot` e a porta de descoberta da
  malha (`DISCOVER_PORT`, 8531).
- O painel (`admin.bindnet.local.com`, `nginx.local.com`) exige login e
  fica atrás do nginx de borda; o portal (`bindnet.local.com`) é a única
  superfície anónima.

## Túneis Pangolin Cloud

Em **Túneis**, cadastre uma ou mais contas e escolha **Sites → Novo site**.
O modal pede nome público e domínio DNS local do nginx. O Bindnet cria site,
recurso e alvo pela API oficial e inicia automaticamente um container Newt:
**Pangolin → Bindnet → nginx → aplicação**. Não precisa informar o IP da app.

A interface aceita domínios próprios e namespaces gratuitos. Algumas rotas de
disponibilidade aparecem no OpenAPI, mas retornam 404 no Cloud; nesse caso,
combina recursos existentes com o catálogo Cloud confirmado (`hostlocal.app`,
`tunneled.to`, `tunnelmy.app` e `visitmy.app`), inclusive para contas vazias.
A disponibilidade do nome é confirmada pelo Pangolin na criação.

Recursos têm edição de destino, proxy, autenticação, acesso e manutenção.
Chaves e credenciais ficam no PostgreSQL. As migrations preservam a integração
anterior como conta principal. Consulte pré-requisitos, limitações e operação
em [docs/SoT/pangolin.md](docs/SoT/pangolin.md).

Configuração unificada: [`kaxf.yml`](kaxf.yml); binários e compatibilidade de promoção: [guia KXF](docs/kxf-binaries.md).
