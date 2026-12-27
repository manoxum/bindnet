# VPN do hotspot (`services/bindnet-vpn-egress`)

Porte do gateway VPN do tomato-apk (`services/bindnet-vpn-egress`), adaptado ao Bindnet:
em vez de servir pedidos HTTP de extensões, **encaminha o tráfego dos
dispositivos do hotspot** por túneis OpenVPN, e também serve a API HTTP de saída
(`/vpn/request`, `/vpn/resource`, `CONNECT /vpn/connect`) para serviços do stack.

## Desenho

- **`vpn-egress`** (contentor próprio, sem `network_mode: host`): OpenVPN, `ip`,
  `nftables`, NET_ADMIN/NET_RAW e `/dev/net/tun` **só dentro dele**, no IP fixo
  `VPN_EGRESS_IP` (padrão `10.91.0.30`) da bridge `proxy`. Sem porta publicada;
  API com Bearer `VPN_EGRESS_TOKEN` (gerado pelo kaxf; sem ele o serviço fica inativo).
  Volume `vpn_egress_data` (perfis `.ovpn`, catálogo, saúde): **não** entra nas
  cópias de segurança e não deve ser apagado.
- **Pool**: até `VPN_MAX_TUNNELS` (1–8) túneis, um por política distinta
  (`automatic`, `profile`, `server`, `countries`). Cada um tem `tunN`, marca de
  socket, tabela de rotas e geração próprias; a tabela principal do contentor
  nunca é alterada. Um túnel só serve depois de a sonda HTTPS provar um IP
  público diferente do direto (renova a cada 30 s, vence em 1 min).
- **Perfis** (`.ovpn` carregados no painel, VPN Gate, VPNBook, RiseupVPN, CoopVPN): reconstruídos só
  com diretivas permitidas; scripts/plugins e `remote` privado são recusados.
- **Encaminhamento de clientes** (`internal/forward`): `PUT /vpn/clients` recebe
  o estado completo `[{ip, policy}]`, reserva um túnel por política e instala,
  dentro do contentor, `ip rule from <ip> lookup <tabela do slot>` mais
  `from <ip> prohibit` (sem túnel não há saída direta). `nft` com `policy drop`
  no forward, só `eth*→tun*` e NAT apenas por `tun*`.
- **Worker** (`services/bindnet-worker/controller/internal/vpnsteer`,
  `POST /vpn/steer/apply`): no host, por cliente, `ip rule` em faixa própria
  (prioridades 16990–17100): `prohibit` (sem túnel não há saída direta),
  `lookup main suppress_prefixlength 0` (rotas específicas — LAN, docker, AP —
  vencem a VPN; só a rota padrão é desviada) e `lookup 19xx`, com rota
  `default via <VPN_EGRESS_IP>` por slot. Nunca toca na tabela principal.
  Firewall, via `iptables-restore` atómico, estado completo e idempotente:
  `BINDNET-VPN-KILL` (1.ª regra do FORWARD: destinos privados passam; o resto
  do cliente que não vá para a bridge do `vpn-egress` é DROP), `BINDNET-VPN-FWD`
  (logo **depois** do gate `BINDNET-HOTSPOT`: só ACCEPT AP↔bridge) e
  `BINDNET-VPN-DNS` (nat/PREROUTING, 1.ª regra: DNS :53 do cliente vai para o
  resolver público, pelo túnel). Sem o chain do hotspot, falha: fica sem saída.
  Valida IPv4 privado, slot 0–7 ou −1 e DNS público.
- **Backend** (`internal/vpn`): `/api/vpn/*` passa ao `vpn-egress` por lista
  fechada de rotas; política em Postgres (`vpn_settings`, `hotspot_device_vpn`,
  migração `20261222211000_vpn_policies`, incluídas nas cópias). O ciclo de 15 s
  do hotspot chama o gancho `Steerer.Reconcile`: política efetiva = própria do
  dispositivo > padrão; pede túneis (prazo de 8 s por ciclo) e manda o
  encaminhamento ao worker. Se o `vpn-egress` cair, os clientes com VPN ficam
  **bloqueados** (slot −1), nunca diretos. Dispositivos bloqueados (manual,
  crédito, cota, tempo) nunca são encaminhados. No arranque faz um teardown
  idempotente, para limpar regras de um reinício anterior.
- **Túneis só a pedido**: o pool não liga nenhum túnel sozinho; uma instalação
  sem VPN nunca contacta relays públicos. A exceção é o **teste de servidores**
  (abaixo), que só corre depois de o operador pedir a descoberta ou o «Repetir».
- **Teste de servidores** (`internal/gateway/tester.go`): depois de uma descoberta
  pedida pelo operador (`POST /vpn/providers/refresh`) testam-se, do melhor para o
  pior, até 30 servidores de provedores ativos que nunca foram testados ou cujo
  teste tem mais de 30 min; o «Repetir» (`POST /vpn/servers/{id}/retry`) retira a
  espera **e** testa esse servidor. Cada teste liga um túnel verdadeiro por um
  worker de política `server` obtido no mesmo alocador dos clientes (`Hold`),
  espera até 60 s pela sonda HTTPS (IP de saída diferente do direto), grava o
  resultado **pelo ID do servidor** (`catalog.Store.RecordTest`, com o motivo da
  falha) e para o worker. No máximo 2 em simultâneo; nunca partilha um slot com um
  worker em uso e, havendo clientes do hotspot ligados, só usa um slot se sobrar
  outro livre (um cliente nunca fica sem túnel por causa de testes). Sem slot
  livre dentro do prazo, o servidor fica «Por testar». O progresso sai em
  `GET /vpn/discovery` (`tests`) e `GET /vpn/overview` (`tests`, `testing`/`queued`
  por servidor) e o painel mostra-o como a operação «Testar servidores VPN». O
  estado «Funciona» significa que o último teste passou, não que haja um túnel
  ligado agora.
- **Painel**: Rede local → VPN (Hotspot, Túneis, Perfis, Fontes).
- **Usar um servidor** (aba Fontes, botão «Usar»; `POST /api/vpn/use`
  `{serverId, hotspot, all, macs}`): aplica a política `server` ao padrão do
  hotspot (`hotspot`), a dispositivos concretos (`macs`, política própria) ou a
  todos (`all` = padrão + apaga as políticas próprias). Liga a VPN se estiver
  desligada. Só grava política; quem encaminha continua a ser o ciclo de 15 s.

## Ligados a pedido

`vpn-egress` e `vpn-snx` só correm com uma VPN em uso. O backend
(`internal/vpn/ondemand`) pede o arranque ao worker (lista fechada em
`/containers/{nome}`) antes de um pedido do painel, de um cliente do hotspot com
VPN ou de um celular, e para o contentor ao fim de 10 minutos sem uso. Impedem a
paragem: um canal de celular aberto, e uma ligação SNX que não esteja desligada
ou por configurar (um arranque novo repetiria o início de sessão). As leituras de
fundo não arrancam nada; a lista de países do celular fica guardada no backend. O
primeiro pedido depois de parado espera o arranque (até 10 s). Sem
`VPN_EGRESS_TOKEN` nada é arrancado nem parado.

## Limites conhecidos

- **Os controlos do hotspot não vêem o tráfego da VPN.** Bloqueios por
  crédito/cota/tempo/manual, a política da zona WAN, os contadores de consumo e
  os limites de velocidade casam `-o <uplink>` (e o shaping vive no uplink); o
  tráfego que sai pela bridge do `vpn-egress` escapa a eles. Por isso: (1) um
  dispositivo bloqueado nunca é encaminhado (ciclo de 15 s); (2) **limites de
  velocidade e contagem de dados não se aplicam a quem usa VPN**. Estender
  `shaping/marks.go`/`traffic_block.go` à bridge é trabalho futuro.
- Dispositivo novo (ou recém-desbloqueado) pode sair direto até 15 s, até ao
  primeiro ciclo.
- DNS dos clientes com VPN vai ao resolver público pelo túnel: perdem domínios
  locais, split-horizon e filtros de conteúdo do Bindnet.
- IPv6 no AP não é encaminhado pela VPN (o contentor desativa IPv6); confirme
  que o hotspot não distribui IPv6, senão há desvio.
- Servidores públicos (VPN Gate/VPNBook) são instáveis; perfis privados são mais fiáveis.
- Desligar a VPN com o hotspot parado não desfaz as regras do worker até o
  hotspot voltar (ficam só `ip rule`/chains sem tráfego).
- **Não validado em hardware**: só `go vet`/`go test`, `tsc` e `docker compose
  config`. Ver «Validação pendente».

## Validação pendente (precisa de confirmação do operador)

Subir o `vpn-egress` e testar um dispositivo real mexe em rotas do host e do
hotspot (ver `AGENTS.md`). Reconstruir as imagens do worker e do `vpn-egress`,
definir `VPN_EGRESS_TOKEN`, subir o serviço (precisa de `/dev/net/tun`) e ligar
a VPN para **um** dispositivo de teste:

1. o IP de saída é o da VPN e o DNS vai pelo túnel;
2. parar o túnel deixa o dispositivo sem internet (nunca direto);
3. o portal, a LAN e o painel continuam acessíveis;
4. um dispositivo sem crédito/bloqueado não passa a navegar via VPN;
5. IPv6 no AP não contorna o túnel;
6. `sudo iptables -S FORWARD` mostra `BINDNET-VPN-KILL` primeiro e
   `BINDNET-VPN-FWD` logo a seguir a `BINDNET-HOTSPOT`.

## Perfis dinâmicos

Um perfil dinâmico (`vpn_dynamic_profiles`, CRUD em `/api/vpn/dynamic-profiles`) é uma lista ordenada de fontes (`country` = código de 2 letras, `profile` = id de um `.ovpn` importado) mais os provedores públicos permitidos (`vpngate`, `vpnbook`, `riseup`, `coopvpn`; vazio = todos; só filtra fontes de país). A posição na lista é a prioridade.

- Dispositivo ou padrão do hotspot usam-no com a política `{mode:"dynamic", dynamicId}`. A cada ciclo o backend resolve-a em `{mode:"ordered", sources, providers}` para o vpn-egress (`selection.Policy`); a ordem faz parte da chave, por isso a mesma lista partilha o túnel.
- No egress, `NextAllowed` percorre as fontes por ordem e escolhe a primeira com candidato fora de quarentena; só desce à seguinte se nenhum servir. Um túnel já ligado numa fonte de menor prioridade não volta à maior sozinho: só ao rodar/recriar.
- Perfil apagado ou em falta: o cliente fica sem saída (slot -1), nunca direto. Apagar um perfil em uso (padrão ou dispositivo) é recusado com 409.
- Escolha por dispositivo: cartão «VPN» na página de detalhe do dispositivo (e a tabela da página VPN).

## Contas VPN Jantit

A aba **Fontes → VPN Jantit → Adicionar conta** consulta as localizações e os
servidores OpenVPN gratuitos no site oficial, apenas depois de o operador abrir
o fluxo. A escolha de servidor e a aceitação dos termos iniciam uma sessão de
15 minutos no backend, com utilizador e palavra-passe aleatórios. No máximo oito
sessões ficam pendentes; reiniciar o backend perde as sessões em curso, mas
preserva os perfis já importados.

O painel carrega a API oficial do hCaptcha e chama `execute` uma vez. Esta é uma
tentativa de validação nativa do navegador, **não um resolvedor de imagens ou
serviço pago**. Se o hCaptcha exigir um desafio, o operador resolve-o. A chave
pertence ao Jantit: restrições de domínio, políticas do navegador ou rejeição do
token podem impedir a resolução no painel. Nesse caso, **Resolver no site
oficial e continuar** abre a criação no Jantit; o operador usa as credenciais
indicadas, resolve o desafio e confirma o utilizador completo da VPN no painel.
Não há promessa de resolução automática de todos os CAPTCHAs.

Rotas autenticadas: `GET /api/vpn/jantit/locations`,
`GET /api/vpn/jantit/servers/{location}`, `POST /api/vpn/jantit/sessions`
(`{server, country?}`) e `POST /api/vpn/jantit/sessions/{id}/complete`
(`{token}` ou `{manual:true,username,password}`). Cookies e campos ocultos do
formulário são mantidos por sessão; o token é enviado nos dois campos que o
SDK oficial coloca no formulário (`h-captcha-response` e
`g-recaptcha-response`, de compatibilidade); destinos HTTPS ficam limitados ao host
oficial. Não há proxy genérico. Credenciais e tokens não entram na auditoria;
respostas que contêm dados de sessão usam `Cache-Control: no-store`.

Após criação confirmada (ou confirmação manual), o backend descarrega o ZIP em
memória e importa um `.ovpn`, preferindo UDP, pela API de perfis existente. O ZIP
não é extraído no disco: há limites de tamanho e de entradas. Os remotes
alternativos do fornecedor são removidos, mantendo o primeiro para a validação
e fixação de IPv4 público já existentes. Scripts, plugins e demais diretivas
não permitidas continuam recusados. As credenciais ficam com o perfil no volume
`vpn_egress_data`, disponível também como fonte de um perfil dinâmico.

As recusas explícitas do CAPTCHA são identificadas separadamente de respostas
incertas. A API devolve `{code,message,retryable,accountCreated?}` com HTTP 422
(ou 502 na falha de importação). A UI mostra o motivo em português e oferece
**Tentar CAPTCHA novamente** somente quando o provedor recusou o desafio.
Cada tentativa exige um token diferente, com no máximo três envios por sessão;
os campos ocultos são atualizados a partir do formulário devolvido pelo Jantit.
Não há repetição automática em ciclo. Quando a conta já está confirmada e só o
download/importação falhou, **Repetir importação** retoma sem nova criação.

Um POST de criação com resultado incerto nunca é repetido automaticamente:
o operador verifica no site antes de confirmar manualmente. Os logs guardam
apenas servidor, código de resultado e possibilidade de tentar novamente, sem
HTML, tokens ou credenciais. A sessão guarda o
resultado de uma importação concluída, para pedidos repetidos devolverem o mesmo
perfil. Antes de importar consulta os perfis pelo nome exclusivo da sessão,
recuperando uma importação cuja resposta se tenha perdido. Importar não liga túneis nem altera a política dos dispositivos. Não há
renovação periódica ou criação em massa: quando a conta gratuita expirar, crie
uma nova e ajuste a fonte usada. A validade é a indicada pelo fornecedor.

Validação local cobre formulário/cookies, confirmação de criação, ZIP, limites
e concorrência com respostas simuladas. CAPTCHA, criação real e ligação por um
dispositivo continuam pendentes de validação no ambiente do operador.

## Novos provedores automáticos: RiseupVPN e CoopVPN

O registo em `services/bindnet-vpn-egress/internal/providers/registry.go` reúne as fontes
suportadas e alimenta descoberta, nomes, preferências e filtros. VPN Gate e
VPNBook mantêm os padrões existentes. **RiseupVPN (`riseup`) e CoopVPN
(`coopvpn`, beta) começam desativados**, incluindo instalações com um
`providers.json` antigo: o operador ativa-os em **Fontes** e pede **Atualizar
descoberta**. Importações Jantit e perfis privados mantêm o fluxo anterior.

- RiseupVPN: API LEAP v3 oficial, catálogo em
  `https://api.black.riseup.net/3/config/eip-service.json`, CA em
  `https://black.riseup.net/ca.crt` e credencial em
  `https://api.black.riseup.net/3/cert`.
- CoopVPN: API LEAP v5 oficial, metadados e parâmetros em
  `https://beta.coopvpn.net/api/5/service`, servidores em
  `https://beta.coopvpn.net/api/5/gateways` e credencial com CA em
  `https://beta.coopvpn.net/api/5/openvpn/cert`. O serviço anuncia-se como beta.

Ambos usam emissão anónima de certificados, sem criar contas ou pedir CAPTCHA.
As URLs são fixas na implementação; redirects são recusados e HTTPS usa a PKI
normal do sistema. As respostas têm limites de tamanho e de entradas. Só
servidores IPv4 públicos com transporte OpenVPN TCP/UDP são candidatos; obfs4 e
outros transportes ficam excluídos. Em v5 ignoram-se gateways anunciados como
indisponíveis ou sobrecarregados. Países vêm dos metadados oficiais, sem deduzir
localizações que o provedor não anuncia.

Uma consulta emite uma credencial por provedor e reutiliza-a nos seus candidatos.
PEM simples e os blocos inline `<key>/<cert>/<ca>` da API v5 são validados;
certificado e chave têm de corresponder, e certificados fora da validade ou a
menos de cinco minutos de expirar são recusados. CA, certificado, chave e prazo
ficam no catálogo privado do `vpn_egress_data` (ficheiros 0600). A projeção pública
não expõe esses materiais. Perfis LEAP usam autenticação TLS por certificado:
o worker OpenVPN não cria nem envia ficheiros de utilizador/palavra-passe para
eles. Os restantes provedores conservam a autenticação existente.

Os parâmetros de autenticação e cifras são reconstruídos pela mesma allowlist
de perfis, preservando o mínimo TLS 1.2/1.3 e as suites TLS modernas suportadas.
Não se passam diretivas de execução, nem se desliga a validação de certificados.
O prazo da credencial impede selecionar candidatos expirados. A redescoberta
renova as credenciais; IDs e histórico são preservados. A identidade distingue
provedor e transporte, inclusive TCP/UDP na mesma porta.

**Filtrar por provedor** torna as fontes acessíveis mesmo quando o catálogo
ultrapassa as 100 linhas apresentadas. Os perfis dinâmicos recebem os provedores
do catálogo, incluindo os novos IDs. O lote de testes reserva primeiro um
servidor elegível por provedor, depois completa os lugares pela classificação.
A indicação de saúde do provedor nunca substitui o teste HTTPS do Bindnet.

Validação sem túnel: `BINDNET_TEST_LIVE_PROVIDERS=1 go test ./internal/providers
-run TestLiveLEAPDiscovery -count=1 -v` no módulo `services/bindnet-vpn-egress` consulta
as APIs e valida os perfis reais. A suíte normal usa respostas simuladas e não
contacta estas fontes. Não foi validado tráfego real por estes provedores; esse
teste exige a operação de rede autorizada descrita em «Validação pendente».

## Teste, uso e validade dos perfis importados

- Um perfil `.ovpn` importado (`POST /vpn/profiles`) é testado automaticamente: o `vpn-egress` mete-o na fila de testes dos servidores (`QueueTests`) e liga um túnel de política `profile`; o veredicto (`test`: `checkedAt`, `healthy`, `error`) é gravado no perfil. `POST /api/vpn/profiles/{id}/test` repete o teste; `POST /api/vpn/use` aceita `profileId` em vez de `serverId`.
- Perfil com `expiresAt` (contas gratuitas, p. ex. VPN Jantit, `JANTIT_ACCOUNT_DAYS`, 7 por omissão) é removido pelo `vpn-egress` quando a data passa (verificação a cada 10 min). Quem o usava fica sem saída (nunca direto), como num perfil apagado.
- O perfil Jantit leva o país (código ISO do servidor) para mostrar a bandeira.

## Rede interna (SNX)

Leva as redes internas de um gateway Check Point aos dispositivos escolhidos.
Painel: Rede local → VPN → **Rede interna (SNX)**. Só essas redes passam por lá;
o resto da internet segue como estava, mesmo para quem usa a VPN do hotspot.

- `services/bindnet-vpn-snx` liga, vigia e volta a ligar o cliente
  ([README](../../services/bindnet-vpn-snx/README.md)). Uma palavra-passe errada pára logo,
  para não bloquear a conta.
- O backend (`internal/snx`, ciclo próprio de 10 s) manda ao worker
  (`POST /vpn/snx/apply`) as redes anunciadas e quem tem acesso. Sem ligação, o
  encaminhamento é retirado.
- No host: `ip rule` 16980/16981 e tabela 1910; para o hotspot, chains
  `BINDNET-SNX-FWD`/`-NET` depois do gate do hotspot, por isso bloqueios por
  crédito e tempo valem.
- Este computador não depende do hotspot. Celulares e Bindnets emparelhados não
  têm acesso.
- Uma rede local com os mesmos endereços ganha à interna; o painel avisa.

Limites: os nomes internos não são resolvidos (os DNS internos só são mostrados);
sem códigos OTP nem perguntas extra; gateways que levam toda a internet não são
suportados; só amd64. **Ainda não testado contra um gateway real.**

