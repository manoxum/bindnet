# Gestão de certificados (`services/bindnet-backend/certificates.go`)

Substitui o antigo `services/bindnet-worker/cert-proxy` (removido). A emissão
de certificados normalmente é uma ação explícita, disparada por
request HTTP autenticado no painel. Não existe emissão automática por SNI;
o Nginx UI termina TLS nas portas 80/443.

Exceção no arranque: os certificados ausentes dos quatro serviços internos
são provisionados automaticamente usando a CA existente, conforme
[edge-and-ca-page.md](edge-and-ca-page.md). Certificados existentes e a CA
não são substituídos por esse provisionamento.

Regras:

- `loadOrImportCA` roda uma vez, no boot do `backend`, com
  precedência de 3 níveis:
  1. Já existe uma linha na tabela `ca` do Postgres → usa essa, nunca
     regenera.
  2. Senão, se o volume legado `cert_proxy_data` (montado
     somente leitura em `/certproxy-data`) tiver `ca.crt`+`ca.key` →
     importa para o Postgres (`source='imported'`). Isso preserva a
     confiança já estabelecida nos dispositivos que já importaram essa
     CA quando o stack ainda usava `cert-proxy`.
  3. Senão → gera uma CA nova (`source='generated'`): RSA 4096, válida 10
     anos, CN vindo de `panel_config.CA_COMMON_NAME` (definido no painel
     em Configurações; padrão "Bindnet Local Development CA"). Mesmos
     parâmetros criptográficos do antigo `cert-proxy`. Trocar o CN depois
     não renomeia nem reemite a CA já criada — só valeria para uma CA
     gerada do zero.
- `POST /api/certificates` emite um certificado *leaf* (RSA 2048) com
  um `name` amigável obrigatório, separado dos `domains` (lista de
  domínios/IPs) — todos os itens viram
  SAN (Subject Alternative Name) de um único certificado; o primeiro
  item normalizado é o domínio/CN primário, salvo na coluna `domain`;
  `name` identifica a linha nas listagens e o diretório
  `/etc/nginx/ssl/<nome>/` no nginx de borda. Não pode haver dois certificados ativos com o mesmo
  nome. Um item pode ser um domínio curinga (`*.mydomain`) —
  cobre o caso de emitir um certificado para `*.mydomain` junto com
  `app.mydomain`, `app2.mydomain` etc. em uma única emissão. Sempre
  cria uma linha nova em `certificates` — sem cache/reuso por domínio,
  já que emitir é agora uma ação explícita do usuário, não um lookup
  implícito por SNI. `validityQuantity` (inteiro) e `validityUnit`
  (`days`|`weeks`|`months`|`years`) definem `NotAfter`; ausentes ou
  inválidos caem para o padrão fixo anterior (2 anos), e o resultado
  nunca ultrapassa a validade da própria CA local.
- `PUT /api/certificates/{id}` reemite um certificado ativo: preserva
  seu nome amigável, gera uma chave e um certificado completamente
  novos com os novos `domains`/período de validade e move a versão
  anterior para os revogados. O material novo substitui o anterior no
  nginx de borda; eliminar definitivamente a versão antiga não remove esse
  material enquanto a nova versão com o mesmo nome continuar ativa.
- Após persistir no Postgres, o backend grava os PEMs em
  `/etc/nginx/ssl/<nome>/server.crt|server.key` (volume `nginx_config`,
  escrita atômica, chave com modo `0600`), que os sites do nginx de
  borda referenciam. No arranque, todos os certificados ativos são
  regravados (cobre um volume recriado e a migração do antigo
  `nginx-ui`, cujo `database.db`/API deixaram de ser usados).
- Cada domínio/IP é normalizado antes de emitir: minúsculas, sem
  porta, sem `.` final; o primeiro rótulo pode ser `*` (curinga); se
  algum rótulo restante não passar numa validação básica de caracteres
  (`[a-z0-9-]`), aquela entrada cai para `localhost.local` em vez de
  emitir certificado para um valor não sanitizado — mesma regra do
  antigo `cert-proxy`, agora aplicada item a item da lista.
- `DELETE /api/certificates/{id}` revoga: seta `revoked_at`, **nunca
  deleta a linha** — o certificado revogado continua aparecendo na
  listagem dedicada de revogados do Bindnet, com status "revogado", e
  sai da lista principal de certificados emitidos. A mesma chamada
  apaga os PEMs em `/etc/nginx/ssl/<nome>/`.
- `DELETE /api/certificates/{id}/permanent` elimina definitivamente
  uma linha **somente se ela já estiver revogada**; certificados ativos
  precisam passar primeiro pela revogação para sair do nginx de borda.
- `GET /api/certificates/ca` e `GET /api/certificates/{id}/download`
  servem os PEMs para download e exigem sessão autenticada, igual às
  demais rotas de `/api/certificates/*`. **Exceção deliberada**:
  `GET /api/mesh/ca` devolve o mesmo PEM da CA (só o certificado
  público, nunca a chave privada) **sem sessão**, com
  `Access-Control-Allow-Origin: *` — usada pela tela "Servidores
  Bindnet" do painel (`services/bindnet-frontend/src/components/bindnets/`)
  para buscar a CA de outros nós da malha direto do navegador, sem
  autenticação entre backends. É seguro porque uma CA raiz é feita
  para ser distribuída publicamente (mesmo papel do antigo
  `cert-proxy`, que servia `/ca.crt` anonimamente na porta 80 — só que
  agora escopado só a essa rota, em vez de todo o cert-proxy).
- `POST /api/certificates/ca/install-local` instala uma CA no próprio
  host Linux onde o stack está rodando. Por padrão usa a CA deste
  backend; aceita um corpo opcional `{"certificatePem": "..."}` para
  instalar a CA de **outro** servidor Bindnet (buscada via
  `GET /api/mesh/ca` dele, pelo backend deste nó: `GET /api/mesh/peers/ca?address=<ip>[&address=…][&port=8090]`
  — sem sessão, como `/api/mesh/ca`, só para hosts que este nó já conhece
  como peers configurados ou canais de rotas, só ao caminho fixo da CA e
  só devolve um PEM de CA; o browser não pode pedir diretamente
  `http://<peer>:8090` porque o painel corre em HTTPS e isso seria
  conteúdo misto) — usado pelo card de CA de nós remotos em
  "Servidores Bindnet". Em qualquer um dos casos o backend só repassa
  o PEM para o `worker`; o `worker` valida que é uma CA, grava
  `/usr/local/share/ca-certificates/bindnet-local-ca.crt` (se esse
  ficheiro já guarda esta mesma CA) ou
  `bindnet-ca-<16 hex da impressão SHA-256>.crt` para qualquer outra —
  a CA de um nó remoto nunca substitui a deste nó; o apelido NSS segue
  a mesma regra (`Bindnet Local CA` / `Bindnet CA <impressão>`) — e executa a
  ação fixa `update-ca-certificates` (mais a importação nas stores
  NSS do Chrome/Chromium e Firefox de cada usuário do host, ver
  `services/bindnet-worker/controller/browser_trust.go`). Essa rota não aceita
  caminho nem comando vindo do frontend/backend, só o conteúdo do
  certificado.
- A chave privada da CA (`private_key_pem` na tabela `ca`) fica no
  `postgres_data` — apagar/recriar esse volume tem o mesmo
  efeito que apagar o antigo `cert_proxy_data`: invalida a CA e todos
  os certificados já confiados nos dispositivos do usuário.


Os certificados `bindnet-project-<nome>` são dos projetos em desenvolvimento: emitidos ao publicar,
renovados pelo backend e apagados ao parar ([projects.md](projects.md)).

## API de integração v1

A página **API Token** permite emitir vários tokens independentes, com nome,
validade (1 a 365 dias), prefixo visível, último uso e revogação individual.
GET/POST `/api/integrations/tokens` e DELETE `/api/integrations/tokens/{id}`
exigem sessão administrativa. O POST mostra o segredo uma única vez.
Os tokens têm formato `bnet_` seguido de 43 caracteres base64url (256 bits
aleatórios); só SHA-256 é guardado em `integration_tokens`. Um novo token não
invalida os anteriores. A migration importa a chave única anterior como Token
legado, com validade de 90 dias. Tokens do protótipo sem prefixo precisam ser
reemitidos.

GET `/api/integrations/v1/status` e POST `/api/integrations/v1/certificates`
exigem `Authorization: Bearer TOKEN`. Revogação e validade são consultadas a
cada pedido. O token não autoriza hotspot, DNS nem gestão de outros tokens.

A emissão recebe `name` e `domains`, validados estritamente, e devolve
`certificatePem` e `privateKeyPem` com `Cache-Control: no-store`. A API não
sincroniza implicitamente o material com um Nginx local: a aplicação cliente
importa-o na instância Nginx UI que configurou. O painel de certificados mantém
seu fluxo de sincronização normal. Repetir um pedido reutiliza somente um
certificado ativo emitido pelo mesmo token, com validade e SANs compatíveis.
Certificados externos a esta API não têm chaves privadas exportadas por ela.
O vínculo entre certificado e token fica em `panel_config`; as ações são
auditadas com o identificador do token. Revogar um token não revoga certificados.

## API de integração v2: sites geridos pelo Bindnet

`/status` devolve `version: 2` e `capabilities: ["certificates","sites","dns-check","site-replace"]`.
Com `sites`, a aplicação integrada (KaxaFirme) deixa de escrever no nginx de borda
por `docker exec`: pede o site e o Bindnet faz o resto
(`internal/integrationsites`). Todas as rotas exigem o Bearer `bnet_`.

- `PUT /api/integrations/v1/sites/{ref}`: `ref` é o id da publicação na aplicação.
  O corpo (`domains`, `alias`, `port`, `ssl` none|bindnet, `forceHttps`, limites
  numéricos, `websocket`, `routes` com perfis http/sse/websocket/static/upload e
  `wildcard` opcional) é validado e o Bindnet gera o site `kxf-<ref>`. Nunca aceita
  nginx cru nem diretivas livres, nem rotas para outro destino. Também recusa um
  alias IP ou um serviço do próprio Bindnet, domínios do painel
  (`bindnet.local.com`, `admin.…`, `nginx.local.com`) e curingas sobre um TLD
  (`*.local.com`). Um domínio que já seja `server_name` de outro site ativo dá
  409. O site é gravado pelo mesmo `nginxsites.Manager` da página Nginx, com
  `nginx -t` e reversão, e sob o `flock` `.kxf-publication.lock`, que é o mesmo das
  versões do KaxaFirme que ainda escrevem por `docker exec`. A resposta traz o site,
  a configuração gerada e a verificação DNS.
- `POST /api/integrations/v1/sites/availability` recebe `{domains, ref?}` e diz, por
  domínio, se está livre (`available`), se é do painel (`reserved`) e que sites ativos
  o servem (`sites`: `name`, `serverNames`, `replaceable`, `reason`). `ref` exclui o
  site da própria publicação. O 409 do `PUT` traz os mesmos dados em `conflicts`.
- Substituição (`site-replace`): o `PUT` aceita `replace: ["<site>"]`, os nomes que o
  utilizador confirmou. O Bindnet desativa-os, guarda os ficheiros e reativa-os se o
  nginx recusar o site novo. Um site em conflito fora da lista dá 409. Nunca substitui
  sites gerados pelo Bindnet (`bindnet`), aplicações integradas (`app`), `conf.d`
  (`config`) nem sites de outro token ainda válido (`integration`). Remover o site novo
  não reativa os substituídos: faz-se na página Nginx.
- `DELETE /api/integrations/v1/sites/{ref}` remove o site, o registo e o certificado.
- `GET /api/integrations/v1/sites` lista os sites do token.
- `POST /api/integrations/v1/dns-check` recebe `{domains, service?, stack?}`.
  Diz, por domínio, se resolve para este Bindnet: sob um TLD local
  (`DNS_LOCAL_TLDS`/`local_dns_tlds`) ou sob uma entrada de `DOMAINS`, que o
  `dns-provider` anuncia pelo `server_name`. Fora disso precisa de DNS público.
  Devolve também as zonas locais e a sugestão `<serviço>.<stack>.<zona>`. Não há
  registo DNS a criar: o `server_name` do site já é o registo.

Certificados: com `ssl: bindnet`, o site usa um certificado da CA local com o
nome `kxf-<ref>`. Com `wildcard: "*.<base>"`, usa o certificado `kxf-wild-<base>`,
partilhado pelos sites da stack e removido com o último deles. Validade de 1 ano,
em `/etc/nginx/ssl/<nome>/`. Um ciclo de 12 em 12 horas reemite os que têm menos
de 30 dias e recarrega o nginx. Trocar os domínios também reemite. As versões
anteriores ficam revogadas.

Sites antigos: um ficheiro cuja primeira linha seja `# kaxafirme-publication:<ref>`
é adotado no primeiro `PUT` ou `DELETE` dessa publicação. O Bindnet desativa-o,
grava o novo site e apaga o antigo. As pastas `ssl/kxf-<sha256>` e
`ssl/kaxafirme-<id>` que já nenhum site referencia são apagadas.

Registo em `integration_sites`, que entra nas cópias de segurança. Revogar um token
não apaga os seus sites, que continuam a funcionar. Uma aplicação emparelhada de
novo (outro token) pode retomá-los, porque o token anterior já não é válido.

Os padrões `bnet_[A-Za-z0-9_-]{43}` e `kxf_[A-Za-z0-9_-]{43}` também estão
configurados em `.gitleaks.toml`. O hook `.githooks/pre-commit` bloqueia segredos
completos no índice sem imprimir os valores. Num clone novo, habilite-o com
`git config core.hooksPath .githooks`. A deteção pelo alojamento Git exige regras
personalizadas equivalentes; o prefixo sozinho não ativa proteção no fornecedor.
