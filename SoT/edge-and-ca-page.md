# Serviço `nginx-ui`

- Interface administrativa para configurar sites, disponível na porta `9080`
  e em `https://nginx.local.com`. O próprio Nginx termina TLS nas portas
  públicas 80/443 e encaminha a UI para `127.0.0.1:9000`.
- Não monta `/var/run/docker.sock`: essa capacidade fica exclusivamente
  no `worker`. O container define `NGINX_UI_IGNORE_DOCKER_SOCKET=true`
  para a instalação do Nginx UI aceitar esse desenho de segurança.
- Estado (configuração de sites, dados da UI, arquivos servidos) é
  persistido nos volumes gerenciados pelo Compose `nginx_config`, `nginx_ui_data` e
  `www_data`. O backend também monta `nginx_config` e `nginx_ui_data`
  com escrita para importar os certificados emitidos no painel Bindnet
  para a lista do `nginx-ui`. Esses volumes são preservados entre implantações; nunca devem ser apagados
  para aplicar configurações de sites.

## Serviço `gateway` (`services/gateway/`)

Nginx puro (sem aplicação) que decide **qual serviço interno atende cada
domínio** do Bindnet. Não é exposto ao host nem à rede do hotspot: a
única porta pública continua sendo a do `nginx-ui`.

- **Cadeia**: `nginx-ui` termina o TLS e repassa `bindnet.local.com` e
  `admin.bindnet.local.com` para o `gateway` pela rede `wnet`, usando o
  alias `${STAGE:-main}.gateway.bindnet.wnet` (mesmo padrão de
  `${STAGE:-main}.nginx-ui.bindnet.wnet`). O `gateway` roteia por `Host`.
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
  compara o IP original da cadeia `X-Forwarded-For` com os endereços
  atuais das interfaces do host (incluindo bridges Docker) ou loopback,
  em IPv4/IPv6. A comparação é por endereço exato, nunca por sub-rede:
  clientes do hotspot e da LAN continuam no portal. Não há mudança de
  rede nem dependência de sessão administrativa nessa identificação.
  A decisão e o redirect não são cacheados. Se o worker estiver
  indisponível, conserva o portal. Definir a variável como `false`
  conserva o portal também no host; valor inválido impede o backend de
  iniciar. `/ca`, assets, `/api/` e o domínio administrativo mantêm seu
  roteamento; `/portal` continua indo à raiz por compatibilidade.
- **Separação no frontend**: o hostname escolhe a superfície antes do
  roteamento React. `PortalApp` e `AdminApp` são imports dinâmicos
  distintos; o domínio público não carrega as páginas administrativas.
  O pathname `/portal` não seleciona mais a aplicação e só permanece no
  gateway como redirect de compatibilidade para a raiz.
- **`X-Forwarded-For` é obrigatório em todo salto**
  (`services/gateway/bindnet-proxy.conf`, incluído em cada `location`):
  o backend descobre o MAC do dispositivo do hotspot a partir do IP de
  origem (`resolvePortalMAC`). `$proxy_add_x_forwarded_for` **acrescenta**
  o IP do salto anterior à cadeia em vez de substituir — perder isso
  faria o portal cativo deixar de reconhecer quem está conectado.
- **Redes**: fica em `wnet` (por onde o `nginx-ui` o alcança por nome) e
  em `proxy` (por onde alcança o host em `10.91.0.1`, já que `frontend`
  e `backend` rodam com `network_mode: host` e não têm nome de serviço
  Docker).
- O site `@` do `nginx-ui` vive no volume `bindnet_nginx_config`, fora
  deste repositório; há uma cópia versionada em
  `services/gateway/nginx-ui-site.conf` como referência. A UI do
  `nginx-ui` pode sobrescrevê-la.
- **Cache do `index.html` é `no-cache`; os assets são `immutable`**
  (`services/frontend/nginx.conf.template`). O `index.html` é o único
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
- `https://nginx.local.com`: administração Nginx UI, mantendo seu login.
- `https://minio.local.com`: console MinIO na porta interna 9001, mantendo seu login.

O backend provisiona esses endereços automaticamente em cada arranque,
sem configuração manual, em `internal/localservices`. Reutiliza a CA persistida
e emite somente certificados ausentes: um com SANs `bindnet.local.com` e
`admin.bindnet.local.com`, e um por serviço restante. Certificados já existentes
são reutilizados; revogados, expirados ou incompatíveis exigem revisão pelo
operador e não são reemitidos silenciosamente. Não existe emissão por SNI.

O backend usa os volumes já compartilhados para importar certificados pelo
fluxo existente e criar os sites ausentes em `sites-available` com links
relativos em `sites-enabled`. Não precisa de login ou token Nginx UI: funciona
também durante o primeiro arranque. O provisionamento aguarda a inicialização
do banco do Nginx UI, repetindo falhas a cada 10 segundos sem bloquear a API.
Configurações ativas que já atendam um dos nomes, inclusive em outro arquivo
ou por wildcard, são preservadas. Arquivos existentes não são sobrescritos e
sites desativados pelo operador não são reativados. Conflitos que deixem algum
endereço sem HTTPS precisam de revisão no Nginx UI.

Os destinos usam os nomes privados `gateway:80`, `minio:9001` e, dentro do
próprio Nginx UI, `127.0.0.1:9000`, sem depender do nome do projeto ou estágio.
`services/gateway/*nginx-ui-site.conf` continuam como referências manuais;
a geração usada no arranque está em `internal/localservices/sites.go`.
HTTP redireciona para HTTPS no Nginx UI e MinIO; o portal conserva HTTP para
bootstrap e download da CA. WebSockets e a cadeia X-Forwarded-For são mantidos.

A rota interna fixa `POST /edge/activate` do worker executa `nginx -t` antes de
`nginx -s reload` no serviço `nginx-ui`; só depois sincroniza as rotas DNS do
host, preservando as zonas do operador. Não aceita comandos ou caminhos.
Não inicia/reinicia containers, não liga o hotspot nem altera a placa Wi-Fi.
O DNS reconhece os quatro nomes como locais mesmo sem `local.com` nos TLDs e
sem anúncio de peer. As rotas `~bindnet.local.com`, `~admin.bindnet.local.com`,
`~nginx.local.com` e `~minio.local.com` são mantidas no resolved a cada aplicação.
Clientes precisam usar o DNS Bindnet e confiar na CA da instalação; o download
público está em `http://bindnet.local.com/ca`. Os serviços mantêm seus logins.
