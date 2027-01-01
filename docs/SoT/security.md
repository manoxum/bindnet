# Segurança e dados persistentes

Arquivos `.env` e a pasta `.kaxf/` podem conter segredos. Eles não podem
ser versionados, incluídos em exemplos reais ou impressos em logs. O fluxo
`bin/promote auth copy` garante a regra `/.kaxf/` em `.gitignore` antes de
copiar credenciais Docker.

Volumes Compose são dados de produção/localidade. Em especial, o PostgreSQL
guarda a CA local e a sua chave privada; não apague nem recrie volumes sem uma
recuperação aprovada e verificável. A lista completa de cuidados e as regras
funcionais relacionadas permanecem em [data.md](data.md),
[certificates.md](certificates.md) e [cross-cutting.md](cross-cutting.md).

O PostgreSQL fica só na rede `proxy`, sem porta publicada. Não o
ligue a redes partilhadas com outros projetos (como a `dbnet`). As senhas vêm
de `scripts/gen-secrets.sh`; os textos do `.env.example` são públicos e nunca
servem como senha. Mudar `POSTGRES_PASSWORD` num banco já criado exige também
`ALTER ROLE`, porque a imagem só lê a variável na primeira criação.

Os serviços expostos na malha só respondem a Bindnets emparelhados (token
por emparelhamento, verificado por `auth_request`), também na LAN; o
emparelhamento é mútuo e revogável a qualquer momento por qualquer lado
([pairing.md](pairing.md)).

Os serviços aceites num emparelhamento valem, por defeito, enquanto ele durar (2026-12-30): o outro fica com
acesso até ser desemparelhado, a menos que se escolha um prazo. Um celular com vários computadores fala com cada
um só com a chave desse emparelhamento; aos que não estão em uso pergunta o estado e envia ficheiros pelos canais
deles, nunca pelo túnel do computador em uso.

O controle remoto ([remote-control.md](remote-control.md)) dá a outro nó o rato, o
teclado e, se acordado, o ecrã. Exige um acordo próprio, com chave própria e fim
próprio, além do emparelhamento. O agente atende na porta 8533 com chave efémera
e recusa quem não prove o acordo; corre com os direitos da pessoa, nunca como root.
Várias pessoas podem estar no mesmo computador, cada uma pelo seu acordo e até ao limite escolhido; quem lá está
fica a saber o nome e a cor das outras, e mais nada delas.

A **internet direta** (`p2p`) vem aceite por omissão. Quem pode chamar: só um nó com acordo
ativo, depois de se apresentar pelo gateway com a assinatura do emparelhamento. O que consegue
quem não é quem diz: nada — o que não vem de um endereço dado pelo par autenticado é deitado
fora antes do QUIC, o certificado é efémero e conferido pela impressão, e o aperto de mão do
acordo corre por dentro. Depois de revogado: o canal fecha e a apresentação é recusada (o
backend corta o canal do gateway em até 2 s). O que se revela: o IP público ao outro nó e ao
servidor STUN (Cloudflare por omissão; configurável, e vazio desliga). Com só `p2p` aceite o
gateway não leva dados da sessão. Um pedido HTTP só conta como internet direta quando o agente
deste computador o confirma com a chave do emparelhamento; os cabeçalhos do pedido não contam, e o
nginx reescreve sempre os que dizem por onde entrou. Limite conhecido: enquanto um nó emparelhado
tem ligações abertas pela internet direta, um pedido seu que chegue por outro caminho com endereço
local (IPv6 pelo proxy do Docker) não se distingue; o token e a assinatura continuam a ser exigidos.
Há avisos conhecidos sobre o `noq` não ter auditoria: o filtro antes dele é
a primeira defesa. Por confirmar em aparelho real.

No **celular visto e controlado pelo app**, o ecrã só sai com a confirmação no próprio
aparelho, os toques precisam do serviço de acessibilidade (que não mexe nos ecrãs que dão
autorizações), há uma notificação com «Parar», e revogar o acordo corta logo.

Os projetos em desenvolvimento ([projects.md](projects.md)) só se abrem em redes privadas e por
emparelhados. O encaminhador atende só na ponte do Bindnet, só leva a portas que o programa de
computador detetou como projeto e fecha ao parar ou ao terminar a sessão.

O terminal do painel ([pairing.md](pairing.md#terminal-no-painel-meshsshterminal-página-terminal))
é só um cliente do SSH da malha: quem não tem a conta que o dono do outro nó deu não entra.
Quem roubar a sessão do painel não abre terminais sem a senha do painel e, se estiver ligado, sem o segundo passo; outra página não os
abre, porque a origem é conferida. Quem controlar este Bindnet pode ver as senhas e o que
passa, como em qualquer cliente SSH que corra nele. Com o painel publicado na Internet, o
terminal também fica lá.

Somente `services/bindnet-worker` tem capacidades equivalentes a root no host. Novas
operações privilegiadas devem ser rotas específicas, validadas e mínimas;
nunca disponibilize execução arbitrária por API.

## Hotspot por cabo

A porta escolhida só é usada se for Ethernet física, sem rota por omissão nem endereço de outra
rede, e se ninguém responder ao DHCP nela ([router.md](router.md)). Em dúvida não se serve nada. O
`worker` faz as primeiras recusas antes de tirar a porta ao NetworkManager; o serviço `hotspot`
repete-as e sonda o DHCP, porque um cabo mal ligado poria um segundo DHCP na rede de casa. A porta só
sai do NetworkManager em memória, nunca se tiver ligação activa, e volta a ele ao parar ou numa recusa.

## Assistente do primeiro arranque

Quem reclamar um Bindnet por configurar fica dono dele, por isso só **este computador** o pode fazer:

- Os dados só entram pela porta `8532`, publicada em `127.0.0.1` (Docker e Linux sem Docker) ou a
  escutar só em `127.0.0.1` (Windows). A porta 80 mostra apenas o formulário, que envia para
  `http://127.0.0.1:8532`: de outra máquina, isso aponta para ela própria.
- O backend confere o endereço da ligação (loopback, o próprio computador visto da rede interna,
  `10.91.0.1`, ou, só quando `SETUP_TRUSTED_NET` a indica, a rede do Docker Desktop; o assistente exige Docker 28 ou mais recente), nunca cabeçalhos; o `Host` tem de ser
  `localhost` ou `127.0.0.1` (contra DNS rebinding) e o `POST` exige um `Origin` deste computador
  (contra CSRF).
- O endereço sozinho não chegava na porta 80: em Docker, o `docker-proxy` e o Docker Desktop
  entregam pedidos de fora com o endereço da própria ponte. Daí a porta só de loopback.
- Com um hotspot já configurado o assistente recusa, porque o NAT do ponto de acesso pode mascarar
  um convidado com o endereço deste computador.
- Só o primeiro `POST` válido conta; depois a porta fecha.
- Fica fora do alcance: qualquer utilizador ou programa deste computador pode configurá-lo primeiro.

## Segundo passo do painel

O painel manda na rede, na CA e no acesso remoto, por isso a senha pode levar um segundo
passo ([admin-panel.md](admin-panel.md#segundo-passo-na-entrada)). Onde fica cada coisa:

- O segredo do código temporário vai para o Postgres cifrado (AES-256-GCM) com a chave de
  `/data/second-step.key` (0600, volume `admin_data`). Quem leia só a base não gera códigos.
  Sem esse ficheiro os códigos deixam de se confirmar e a entrada **não** volta a ser só a
  senha: usam-se os códigos de recuperação ou o comando no servidor.
- Das chaves de acesso guarda-se só a parte pública; dos códigos de recuperação (80 bits),
  só o resumo SHA-256.
- Desafios e segredos por confirmar vivem em memória 5 min, servem uma vez e só à sessão
  (ou à entrada) que os pediu.
- Quem consiga **escrever** na base desliga o segundo passo, tal como já lê a chave da CA.
- Outro Bindnet pode ter o mesmo domínio base na rede dele. Um nó malicioso cuja
  CA esteja instalada neste dispositivo pode fazer-se passar pelo painel e, na mesma rede,
  repassar a entrada em direto, mesmo com chave de acesso.

## VPN (`vpn-egress`)

- Contentor próprio com `NET_ADMIN`/`NET_RAW` e `/dev/net/tun` **só dentro
  dele** (`cap_drop: ALL`, `no-new-privileges`, `read_only`, rede `proxy` sem
  porta publicada); processa perfis `.ovpn` públicos e privados, por isso não
  recebe segredos do stack. API só com `VPN_EGRESS_TOKEN` (gerado pelo kaxf).
- Perfis reconstruídos só com diretivas permitidas; scripts, plugins e
  `remote` privado são recusados. Credenciais de perfis ficam no volume
  `vpn_egress_data` (0600/0700) e nunca voltam à API do painel.
- No host, a rota `/vpn/steer/apply` do worker valida IPv4 privado, slot 0–7 e
  DNS público; nunca aceita comando nem filtro livre.

## Rede interna (`vpn-snx`)

- Contentor próprio com `NET_ADMIN` e `/dev/net/tun`, sem `privileged` nem porta
  publicada; API só com `VPN_EGRESS_TOKEN`. Corre o cliente proprietário da Check
  Point, por isso não recebe outros segredos.
- Utilizador e palavra-passe ficam no volume `vpn_snx_data` (0600), nunca voltam à
  API nem aparecem nos logs. A impressão digital do gateway é confirmada pela
  pessoa; a palavra-passe guardada nunca vai para outro gateway.
- Da rede interna ninguém inicia ligações para os dispositivos, e os contentores
  da rede `proxy` ficam de fora. Este computador, quando escolhido, fica exposto
  como em qualquer VPN de empresa.

## Segredos de integrações do painel

- O token do bot do Telegram (`notify_config.telegram_token`) fica só no
  Postgres. A API nunca o devolve ao browser (só `telegramConfigured`);
  enviar um token vazio mantém o guardado. Os erros de envio não incluem
  o URL do Telegram, porque este leva o token.
- O URL de um tópico ntfy público funciona como segredo fraco: quem o
  souber lê os avisos. Use um nome de tópico difícil de adivinhar ou um
  servidor ntfy próprio.

- A chave privada VAPID (`push_config.vapid_private_key`) é gerada no servidor, fica
  só no Postgres e nunca sai pela API. O endereço de push e as chaves de cada browser
  (`push_subscriptions`) também não: quem os tiver sabe para onde enviar.

## Endereços de push (Web Push)

O endereço vem do browser e o `backend` liga-se a ele, por isso podia servir de porta
para a rede interna. Só entra com sessão do painel e só se aceita HTTPS na porta 443,
com nome (nunca IP) e sem utilizador no URL. **Em cada ligação, depois do DNS**, o IP
tem de ser público: privados, locais, CGNAT, reservados e IPv6 que embrulha IPv4 são
recusados, mesmo que o nome mude de IP a meio. Não segue redirecionamentos nem usa
proxy, e o tempo e o tamanho da resposta têm limite. O contacto (`sub`) que o serviço
de push vê é `https://admin.bindnet.local.com`, igual em todas as instalações; nunca o
e-mail nem o nome do dono. A cifra usa só primitivas da biblioteca padrão do Go,
conferidas com o vetor do RFC 8291.

## Partilha de ficheiros sem login

- `GET /api/files/s/{token}`, `GET /api/files/box/{token}` e
  `POST /api/files/box/{token}` são públicos por desenho. A proteção é o
  token aleatório de 192 bits (validado como 48 hex antes de tocar no
  banco) e, nas caixas, a expiração e o limite de 200 ficheiros.
- Nomes enviados são reduzidos ao nome base, sem controlo nem caminhos. A
  chave em disco leva um prefixo aleatório, e o download vai sempre como
  `attachment` com `nosniff`, para um ficheiro HTML enviado não correr no
  domínio do portal.

## O que o servidor do Pangolin consegue ver

- **Entre dois computadores emparelhados e atualizados**: quem liga a quem (id do emparelhamento e endereços
  IP), quando, durante quanto tempo e quantos bytes; e os avisos do emparelhamento que vão por HTTPS até ele
  (assinados: lê-os, mas não os altera nem os repete). Não vê ecrã, som, rato, teclado, ficheiros, pastas,
  nomes ou conteúdo dos serviços, nem tokens. Pode atrasar ou cortar.
- **Os serviços pedidos por um celular pelo gateway** e **um navegador num endereço público do Pangolin**: o
  TLS acaba no servidor dele, por isso vê o pedido e a resposta inteiros, incluindo senhas e cookies desse
  serviço, e o token do celular. Num endereço público é assim por natureza: o navegador não sabe quem é o nó.
- **Um nó antigo**: nada de conteúdo, porque pelo gateway esses pedidos deixaram de seguir.

Uma ligação da internet direta ou do gateway já aberta corta-se logo ao revogar. Na rede local, os pedidos novos são
recusados logo e uma ligação longa já aberta (WebSocket, eventos) corta-se em menos de 2 s; só uma transferência normal já a
decorrer vai até ao fim.

## Túneis e repartilha entre Bindnets

- Os túneis (`bindnet-tunnel-*`) agem em nome deste nó, por isso só servem este
  computador, os contentores e os clientes do hotspot. O nginx recusa (403) as
  redes `/24` dos IPs deste computador e os IPs dos Bindnets emparelhados: um
  vizinho que lhes apontasse o nome usaria o serviço de outro nó sem o dono saber.
  O worker só dá os IPs, sem máscara; numa rede maior que `/24` ficam de fora da
  recusa os vizinhos dos outros blocos.
- Repartilha: a entrada `/_bindnet_relay` do backend não tem sessão. Protege-a o
  token do emparelhamento de quem pede, a escolha de B e a marca de C, conferidas
  a cada pedido (até 5 s em memória, que qualquer mudança invalida). Cada par tem
  no máximo 256 pedidos em curso. **O intermediário vê o tráfego em claro**; ver
  [pairing.md](pairing.md#repartilha-abc).

## Pastas entre nós

- Quem recebe uma pasta só chega ao que está dentro dela. O backend só leva bytes cifrados entre os dois
  programas, mas conhece a chave da partilha. Revogar corta a meio de um ficheiro. Só leitura e sem gateway por
  omissão. Regras e recusas em [folders.md](folders.md#segurança).
- Um volume inteiro só se partilha se não for o do sistema, reconhecido pelo sistema operativo e não pela letra ou nome
  ([folders.md](folders.md#discos-inteiros-pens-e-discos-externos)). Partilhar unidades ao ligá-las vem desligado.
- As [permissões por item](pairing.md#permissões-por-item) são impostas por quem recebe o pedido, e recusam se a base falhar.
- No macOS a pasta é servida por NFS num socket de ficheiro `0700`, nunca numa porta. No Windows a DLL do
  WinFsp é carregada pelo caminho completo lido do registo.
- `GET /api/folders/stream/{ticket}` não pede sessão: vale o bilhete, aleatório de 128 bits, de uma só vez e de
  10 s, dado a quem já a tinha.

## Depuração do celular pedida pelo computador

Quem tem adb autorizado controla o celular, por isso ligar a depuração (ver `remote-control.md`) está desligado por
omissão, só vale pela rede local ou pelo cabo, é aceite no próprio celular com o bloqueio do aparelho e não admite
toques do computador enquanto o pedido espera. Desligar vale sempre. A autorização `WRITE_SECURE_SETTINGS` é dada à
mão e o app só a usa para `adb_enabled`.

## Cópias de segurança

- Um token de integração (`bnet_`) emite certificados e, desde a API v2, publica
  sites no nginx de borda: só a partir de campos validados (sem nginx cru, sem alias
  IP nem serviços do Bindnet, sem domínios do painel, sem tomar domínios de outros
  sites). Cada site fica ligado ao token que o criou e cada alteração é auditada
  (`integration_site_saved` e `integration_site_deleted`). Ver
  [certificates.md](certificates.md#api-de-integração-v2-sites-geridos-pelo-bindnet).
- Uma cópia contém a chave privada da CA, tokens de integração, segredos
  do Pangolin e vouchers. Por isso nunca sai em claro: AES-256-GCM com
  chave PBKDF2 a partir de uma frase-passe de pelo menos 12 caracteres.
- A frase-passe das cópias automáticas, a senha WebDAV e o client secret
  e refresh token do Google ficam em `backup_config`. A API nunca os
  devolve: só informa que estão definidos, e um campo vazio mantém o
  valor. Assim, as cópias automáticas protegem contra fugas no destino,
  **não** contra quem tenha a base de dados (que já tem a CA em claro).
- Pedir cópias pela API de integração exige uma permissão própria do token, separada da de certificados e sites; os tokens
  antigos não a têm. Quem a usa recebe só o ficheiro cifrado, até 6 por hora, e tudo fica na auditoria. A frase-passe gerada
  pelo Bindnet só sai do servidor com sessão do painel e até ser confirmada; vê-la também fica registado.
- O Google Drive usa o scope `drive.file`: o Bindnet só vê os ficheiros
  que ele próprio criou, nunca o resto do Drive.

## Telefone com vários computadores: pedidos de quem não está em uso

Aos outros computadores o telefone só pergunta se há um pedido, com a chave e os endereços de cada um. Não responde,
não confere provas de PIN nem gasta tentativas. Passar a usar o que pede exige o toque em «Aceitar e mudar», com o
ecrã desbloqueado, numa atividade não exportada: outra app não consegue mudar o computador em uso.
