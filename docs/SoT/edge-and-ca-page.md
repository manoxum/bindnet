# Serviço `nginx` (nginx de borda, `services/bindnet-nginx/`)

- Nginx oficial (Debian, mesma base do antigo `nginx-ui`, que ele
  substitui). É o **único serviço com portas publicadas: 80 e 443**.
  Detalhes da gestão e das aplicações integradas em
  [edge-nginx-and-apps.md](edge-nginx-and-apps.md).
- Não monta `/var/run/docker.sock`: validar (`nginx -t`) e recarregar é
  feito pelo `worker` (`/edge/activate`, `/edge/check`), que procura o
  serviço `nginx` e, numa instalação ainda não migrada, `nginx-ui`.
- Estado (sites, certificados, arquivos servidos) fica nos volumes
  `nginx_config` e `www_data`. O backend monta `nginx_config` com escrita
  para gravar sites e certificados. `nginx_ui_data` (dados do antigo
  `nginx-ui`) fica declarado sem uso. Esses volumes são preservados entre
  implantações; nunca devem ser apagados para aplicar configurações.
- Num volume novo, a imagem fornece um `nginx.conf` que inclui
  `conf.d/*.conf`, `sites-enabled/*` e `streams-enabled/*`; num volume
  existente o `nginx.conf` deixado pelo `nginx-ui` é preservado (é o
  mesmo nginx oficial).

## Serviço `gateway` (`services/bindnet-gateway/`)

Nginx puro (sem aplicação) que decide **qual serviço interno atende cada
domínio** do Bindnet. Não é exposto ao host nem à rede do hotspot: a
única porta pública continua sendo a do nginx de borda.

- **Cadeia**: o nginx de borda termina o TLS e repassa `bindnet.local.com`,
  `admin.bindnet.local.com` e `nginx.local.com` para o `gateway` pela rede
  `wnet`, usando o alias `${STAGE:-main}.gateway.bindnet.wnet` (mesmo
  padrão de `${STAGE:-main}.nginx.bindnet.wnet`). O `gateway` roteia por
  `Host`; `nginx.local.com` é a superfície administrativa aberta na
  página Nginx.
- **Roteamento**:
  - `admin.bindnet.local.com` → painel de administração (SPA na raiz);
  - `bindnet.local.com` → portal cativo diretamente na raiz para outros
    dispositivos; no próprio host, a raiz redireciona ao painel conforme
    a opção abaixo;
  - `/api/` em ambos → direto ao `backend`;
  - qualquer outro `Host` → `444` (fecha a conexão). Sem esse
    `default_server`, um Host desconhecido cairia no primeiro `server`
    e receberia o painel por engano.
- **Acesso no próprio servidor**: com
  `PORTAL_HOST_REDIRECT_ENABLED=true` (padrão), a raiz de
  `bindnet.local.com` responde `302` para `admin.bindnet.local.com/`,
  conservando HTTP/HTTPS. O `gateway` faz uma subconsulta `auth_request`
  a `GET /api/portal/access`; o backend consulta
  `GET /network/local-client?ip=...` no socket interno do worker. O worker
  compara o último IP da cadeia `X-Forwarded-For` com os endereços
  atuais das interfaces do host (incluindo bridges Docker) ou loopback,
  em IPv4/IPv6. A comparação é por endereço exato, nunca por sub-rede:
  clientes do hotspot e da LAN continuam no portal. Não há mudança de
  rede nem dependência de sessão administrativa nessa identificação.
  A decisão e o redirect não são cacheados. Se o worker estiver
  indisponível, conserva o portal. Definir a variável como `false`
  conserva o portal também no host; valor inválido impede o backend de
  iniciar. `/ca`, assets, `/api/` e o domínio administrativo mantêm seu
  roteamento; `/portal` continua indo à raiz por compatibilidade.
  Para ver o portal no próprio host sem desligar a opção, abra
  `bindnet.local.com/portal`: o gateway grava o cookie de sessão
  `bindnet_portal_view=1` e, enquanto ele existir, a raiz serve o portal
  sem a subconsulta.
- **Separação no frontend**: o hostname escolhe a superfície antes do
  roteamento React. `PortalApp` e `AdminApp` são imports dinâmicos
  distintos; o domínio público não carrega as páginas administrativas.
  O pathname `/portal` não seleciona mais a aplicação e só permanece no
  gateway como redirect de compatibilidade para a raiz.
- **`X-Forwarded-For` é obrigatório em todo salto**
  (`services/bindnet-gateway/bindnet-proxy.conf`, incluído em cada `location`):
  o backend descobre o MAC do dispositivo do hotspot a partir do IP de
  origem (`resolvePortalMAC`), que lê **no fim** da cadeia: os primeiros
  endereços pode tê-los escrito o próprio cliente. O gateway acrescenta aí quem
  o nginx de borda viu (`$visitor`), sem substituir o que já lá está — perder isso
  faria o portal cativo deixar de reconhecer quem está conectado.
- **Redes**: fica em `wnet` (por onde o nginx de borda o alcança por nome) e
  em `proxy` (por onde alcança o host em `10.91.0.1`, já que `frontend`
  e `backend` rodam com `network_mode: host` e não têm nome de serviço
  Docker).
- O site `@` (herdado do `nginx-ui`) vive no volume `bindnet_nginx_config`, fora
  deste repositório; há uma cópia versionada em
  `services/bindnet-gateway/nginx-ui-site.conf` como referência. A página Nginx
  do painel pode editá-la.
- **Cache do `index.html` é `no-cache`; os assets são `immutable`**
  (`services/bindnet-frontend/nginx.conf.template`). O `index.html` é o único
  arquivo com nome fixo e é ele que aponta para o bundle atual —
  servido sem `Cache-Control` (como estava), o browser aplica cache
  heurístico a partir do `Last-Modified` e pode **nem revalidar**,
  continuando a carregar uma versão antiga da aplicação inteira. Foi
  exatamente isso que fez `bindnet.local.com` continuar a abrir a área
  administrativa **depois** de o frontend já separar as superfícies por
  hostname: o servidor estava correto, o browser é que servia o HTML
  velho. Os arquivos em `/assets/` levam hash no nome, então podem ser
  `immutable` sem risco — qualquer mudança gera um nome novo.

## Página pública da CA no portal cativo (`bindnet.local.com/ca`)

- Rota **sem sessão**, como a raiz do portal: quem acabou de entrar na rede
  precisa instalar a CA local **antes** de navegar nos endereços
  internos sem aviso de certificado, e nessa altura não tem conta
  nenhuma no painel.
- O download reusa `GET /api/mesh/ca`, a única rota de certificado que
  já era pública por desenho — devolve só o certificado **público** da
  CA (nunca a chave privada) e já vem com
  `Content-Disposition: attachment`, por isso é um `<a href>` direto,
  sem `fetch`/blob.
- Traz instruções de instalação por sistema (Android, iOS, Windows,
  Linux) em `PortalCaInstructions.tsx`. O passo de "Definições de
  confiança em certificados" no iOS é destacado de propósito: sem ele o
  certificado fica instalado mas não é confiado, e o sintoma é
  idêntico ao de não ter instalado nada.
- `GET /api/mesh/ca.mobileconfig` (também sem sessão) devolve a mesma CA
  num perfil de configuração Apple (`com.apple.security.root`, sem
  assinatura): no iPhone/iPad, aberto no Safari, leva direto ao ecrã de
  instalação. Os UUIDs do perfil derivam da impressão digital da CA, por
  isso reinstalar substitui o perfil em vez de o duplicar. A página tem
  um botão próprio «Perfil para iPhone / iPad».
- No painel, a opção «Telemóvel (QR)» de *Instalar CA* mostra um QR que
  o telemóvel lê para abrir `http://bindnet.local.com/ca` (ou o `.crt`
  para Android, ou o perfil iOS). É HTTP de propósito: antes de confiar
  na CA, HTTPS daria aviso. O nome resolve para quem está no Wi-Fi/LAN
  do Bindnet ou usa o seu DNS. Para a CA de outro Bindnet, o QR aponta
  para o URL público dessa CA.
- O link aparece na raiz de `bindnet.local.com` **fora** do bloco que depende da
  identificação do dispositivo: instalar o certificado é útil mesmo
  quando o portal ainda não conseguiu identificar o MAC.


## Pré-visualização para integrações

`POST /api/integrations/publications/preview` exige sessão administrativa e
valida nome, domínios, alias e porta, gerando uma configuração Nginx sem
aplicá-la. O upstream usa variável e o resolvedor Docker; no modo
`letsencrypt`, o bloco HTTP conserva a rota de desafio em `127.0.0.1:9180`.
Os caminhos de certificado exibidos são ilustrativos: esta rota não emite
certificados, não cria sites e não publica domínios.

## Endereços HTTPS dos serviços locais

- `https://bindnet.local.com`: portal; no próprio servidor redireciona para o painel.
- `https://admin.bindnet.local.com`: painel administrativo Bindnet.
- `https://nginx.local.com`: gestão do nginx de borda (página Nginx do painel, login do painel).

O backend provisiona esses endereços automaticamente em cada arranque,
sem configuração manual, em `internal/localservices`. Reutiliza a CA persistida
e emite somente certificados ausentes: um com SANs `bindnet.local.com` e
`admin.bindnet.local.com`, e um por serviço restante. Certificados já existentes
são reutilizados; revogados, expirados ou incompatíveis exigem revisão pelo
operador e não são reemitidos silenciosamente. Não existe emissão por SNI.

O backend grava os certificados em `/etc/nginx/ssl/<nome>/` e cria os sites
ausentes em `sites-available` com links relativos em `sites-enabled`, pelo
volume `nginx_config`; funciona já no primeiro arranque. O provisionamento
aguarda o nginx de borda, repetindo falhas a cada 10 segundos sem bloquear a API.
Configurações ativas que já atendam um dos nomes, inclusive em outro arquivo
ou por wildcard, são preservadas. Arquivos existentes não são sobrescritos e
sites desativados pelo operador não são reativados. Conflitos que deixem algum
endereço sem HTTPS precisam de revisão na página Nginx do painel.

Os destinos usam os nomes privados `gateway:80` (painel, portal e
`nginx.local.com`), sem depender do nome do projeto ou estágio.
O site `nginx.local.com` gerado por versões antigas (destino `127.0.0.1:9000`,
a UI do `nginx-ui`) é reescrito no arranque se o conteúdo ainda for
exatamente o gerado; um site editado pelo operador é preservado.
`services/bindnet-gateway/*nginx-ui-site.conf` continuam como referências manuais;
a geração usada no arranque está em `internal/localservices/sites.go`.
HTTP redireciona para HTTPS em `nginx.local.com`; o portal conserva HTTP para
bootstrap e download da CA. WebSockets e a cadeia X-Forwarded-For são mantidos.

A rota interna fixa `POST /edge/activate` do worker executa `nginx -t` antes de
`nginx -s reload` no serviço `nginx`; só depois sincroniza as rotas DNS do
host, preservando as zonas do operador. Não aceita comandos ou caminhos.
Não inicia/reinicia containers, não liga o hotspot nem altera a placa Wi-Fi.
O DNS reconhece os três nomes como locais mesmo sem `local.com` nos TLDs e
sem anúncio de peer. As rotas `~bindnet.local.com`, `~admin.bindnet.local.com`,
e `~nginx.local.com` são mantidas no resolved a cada aplicação.
Clientes precisam usar o DNS Bindnet e confiar na CA da instalação; o download
público está em `http://bindnet.local.com/ca`. Os serviços mantêm seus logins.

## Inspetor de pedidos HTTP (`services/bindnet-backend/internal/httplog`)

- **Onde fica e porquê:** no Bindnet, porque é o nginx de borda
  (`bindnet-nginx`) que serve o tráfego de todos os domínios locais,
  incluindo as apps publicadas pelo KaxaFirme. Para o servidor local, o
  KaxaFirme escreve os sites dele no mesmo `/etc/nginx` (volume
  `nginx_config`) por `docker exec` e não define `access_log`. Implementar
  no KaxaFirme exigiria editar cada site gerado e não cobriria os sites
  do Bindnet.
- **Desenvolvimento → Pedidos HTTP** liga o registo. O backend escreve
  `conf.d/bindnet-request-log.conf` (`log_format` com `escape=json` e um
  `access_log` ao nível `http`, `buffer=16k flush=1s`) e recarrega o nginx
  pelo worker (`/edge/activate`, que corre `nginx -t`). Se o nginx recusar,
  o ficheiro é retirado e recarrega-se outra vez. Desligar apaga a
  configuração e o log. Um site com `access_log` próprio não é coberto.
- O log fica em `/etc/nginx/bindnet-logs/requests.jsonl` (o master do
  nginx abre-o como root) e é lido pelo backend em `/nginx-config/...`.
  Guarda hora, cliente, esquema, host, método, URI, estado, bytes, tempo
  total, tempo e endereço do upstream, referer e user-agent. Não guarda
  cabeçalhos nem corpos.
- `GET /api/http-log?cursor=&host=&q=&status=` devolve só as linhas novas
  desde o cursor (offset no ficheiro; no primeiro pedido, só os últimos
  2 MB). A página consulta a cada 2 s e mostra no máximo 500 linhas.
  Acima de 50 MB o ficheiro é truncado: o nginx escreve com `O_APPEND` e
  continua sem reabrir. `DELETE /api/http-log` esvazia-o.
- Privacidade: os URLs podem levar tokens (por exemplo, links de
  ficheiros partilhados). Só o administrador vê o log, a mudança fica no
  audit (`http_log_toggled`), e a página recomenda desligar fora da
  depuração.
