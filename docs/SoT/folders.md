# Pastas entre nós emparelhados

Uma pasta de um computador aparece noutro como se fosse local: abre-se, edita-se e grava-se com qualquer
programa. **O conteúdo fica sempre na origem**; não se copia a pasta antes. A partilha é um acordo à parte
dos serviços, do controle e do ecrã.

## O que existe e o que falta

| | Partilhar uma pasta sua | Ver a pasta de outro nó | Experimentado |
| --- | --- | --- | --- |
| Linux | sim | sim, por FUSE, em `~/Bindnet-pastas/<nó>/<pasta>` | ensaios com duas pastas na mesma máquina |
| Windows | sim | sim, com o [WinFsp](#windows-winfsp) | só compilado; a tradução dos pedidos tem ensaios |
| macOS | sim | sim, por [NFSv3 num socket local](#macos-nfsv3-num-socket-local) | só compilado; o servidor NFS tem ensaios pelo protocolo |
| Android | sim, para o computador emparelhado, pelo seletor de pastas do Android | sim, na app Ficheiros e no seletor de documentos; rede local, internet direta ou gateway (ver [o celular](#7-o-celular)) | ensaios dos dois lados contra o programa de computador, não num aparelho |

A **pasta sincronizada** (a mesma pasta nos dois lados, também com um deles desligado) não está feita e não
aparece em lado nenhum. O programa do dono já responde a `tree` e `blocks`, pensados para ela.

A cache, o por-enviar, as tentativas de novo e os conflitos são os mesmos nos três sistemas
(`internal/folders/link`); só muda a camada que os mostra ao sistema (`internal/folders/mount`).

## Aceitar: explorar ou montar

Aceitar **não monta**. Quem aceita escolhe:

- **Explorar** — o programa do computador abre no navegador a sua página local (`/explore.html`, só com a
  sessão da janela): ver, guardar, enviar, criar pasta, mudar o nome e apagar, conforme a partilha. Não precisa
  de WinFsp nem de montagem. O painel web pede-o ao programa (`POST /api/folders/choose?place=explore:<id>`)
  e abre no computador do Bindnet. O descarregado vai sempre como anexo, nunca interpretado pela página.
  A página mostra os nós em cima, este computador incluído, e um lado ou dois. Regras do motor
  (`internal/folders/work`):
  - copiar e mover entre quaisquer dois locais corre no programa, não na página, com pausa e cancelar; o que já
    existe nunca se substitui sem a pessoa o pedir;
  - apagar espera uns segundos por «Anular» e vai para o lixo; se o outro nó não tiver lixo, falha, e só então se
    oferece «Apagar de vez», com confirmação própria e só enquanto o item continuar como estava;
  - só se escreve onde a partilha o permite, e isso confere-se outra vez na hora de gravar ou apagar.
- **Montar** — na pasta de sempre ou numa vazia à escolha.

No celular, a pasta aceite abre-se na app Ficheiros; não há montagem.

## Mudar uma partilha já feita

O dono muda «pode alterar», o gateway e o prazo (`POST /api/folders/{id}/terms`, mensagem `terms` entre nós;
no celular, «Ajustar»). O que tira direitos vale logo, com as ligações cortadas; o que os dá só vale depois de
o outro saber. Um Bindnet anterior responde 400 a `terms`: alargar falha com aviso para o atualizar.

## Onde aparece

Por omissão em `~/Bindnet-pastas/<nó>/<pasta>`. A pessoa pode escolher outro sítio por partilha
(guardado em `spots.json`, só neste computador): dentro da pasta pessoal, fora de pastas escondidas, sem
tocar no que este computador partilha, e vazio ou inexistente. No Windows serve também qualquer pasta vazia
fora das do Windows e dos programas, ou uma letra de unidade livre (`D:` a `Z:`). Se deixar de servir, volta ao sítio de
sempre. No sítio escolhido nada se apaga ao sair. O painel web só pede que se escolha no computador
(`POST /api/folders/choose?place=<id>`).

Na listagem, cada pasta partilhada mostra por baixo quem a vê (cada nó e, se houver, «qualquer pessoa com o
link») e ícones do que cada um pode fazer. O link público cria-se nas janelas de Linux e Windows e na página
local.

## Discos inteiros, pens e discos externos

São pastas partilhadas como as outras, com a raiz do volume. Código em `bindnet-desktop/internal/folders`: `disk`
(reconhecer volumes), `guard` (o que se pode partilhar), `removable` (acompanhar as unidades) e `absent.go`.

- **Nunca o disco do sistema.** Decide o sistema, não a letra nem o nome: no Linux, o volume onde estão `/`, `/boot`,
  `/usr`, `/var`, `/home` e afins, em qualquer sítio onde também esteja montado; no Windows, o do Windows, o de arranque
  (`SYSTEM\Setup\SystemPartition`) e os de tipo reservado, EFI ou recuperação. Uma partição de dados no mesmo disco
  físico partilha-se. Uma pasta dentro do disco do sistema continua a poder, com as regras de sempre. Por link, nenhum
  disco inteiro. Também se recusa um volume com **outro** sistema instalado (dois sistemas no mesmo computador).
- **Dentro do volume**, `System Volume Information`, `$RECYCLE.BIN`, `lost+found`, `.Trash-*` e afins, na raiz, não
  existem para o outro nó, nem por nome curto. Ligações simbólicas e junções não se seguem. Num volume inteiro também
  não aparece o que lá esteja montado de outro sítio, incluindo pastas juntadas com `mount --bind`.
- **A instalação do Bindnet** nunca se vê, por mais funda que esteja na pasta ou no volume (`guard/veil.go`).
- **Partilhar sozinho** é do acordo com cada nó ([permissões](pairing.md#permissões-por-item)): «Decidir em cada
  unidade» (por omissão), «Nunca», «Só ver» ou «Ver e alterar». «Nunca» vale sempre; fora isso, a escolha feita para uma
  unidade («Sempre para esta unidade») vale mais do que o acordo; «Parar de partilhar» cala-a até a voltar a partilhar. Mudar o acordo muda as partilhas já feitas; sem mudança não se mexe nelas. Sem acordo,
  avisa-se ao ligar («Perguntar») ou não. Só nós emparelhados diretamente, celulares incluídos; nunca pelo gateway.
- **Do outro lado**: a oferta leva `removable` e o programa aceita-a e monta-a se as permissões dele o deixarem (por
  omissão sim): no Linux em `~/Bindnet-pastas/<nó>/<nome>`, no Windows numa letra livre a partir de `Z:`. O celular
  aceita-a sozinho e ela aparece nas Pastas (desliga-se em Computador → Avançado).
- **A ligação entre os nós cai**: a unidade fica montada 35 s, mais do que uma gravação espera pela rede; depois sai, e
  nenhum programa fica preso a ela. Quando a ligação volta, monta-se outra vez. Só as unidades fazem isto: as outras
  pastas ficam montadas, como sempre.
- **Retirar ou ejetar**: a partilha acaba no outro nó. No Linux o aviso de desmontagem do GNOME (gvfs) larga os ficheiros
  antes de desmontar; no Windows é o pedido de remoção do dispositivo. Um `umount` num terminal não avisa e responde que
  está ocupada: pare primeiro a partilha.
- **Ejetar no computador que a recebe**, sem abrir o Bindnet: retira-a dali e deixa de a usar; a
  pen continua ligada ao outro. No Linux é o botão do explorador de ficheiros. No Windows, uma unidade de rede não tem
  «Ejetar»: o programa acrescenta-o ao menu do Explorador (`internal/folders/eject`, na conta da pessoa), só nas nossas. Com um
  programa a gravar nela recusa e avisa, para o ficheiro não chegar a meio.
- **Som**: ao aparecer e ao sair toca o do sistema para uma unidade ligada ou retirada (`internal/chime`), e cala-se com
  os sons do sistema. Não toca nos primeiros 15 s do programa. No macOS não há.
- **Arrancada sem ejetar**: um ficheiro a meio de ser reescrito fica como estava. O que já se deu por gravado foi antes
  forçado a ir ao disco (só nas unidades externas, por isso gravar nelas é mais lento).
- **Identificador**: o UUID ou número de série do sistema de ficheiros, guardado em `drives.json` na pasta do programa.
  Muda de porta ou de letra e é a mesma; outra no mesmo sítio não herda nada. Um disco **fixo** partilhado inteiro
  também fica preso ao seu: se sair deixa de se servir, e volta com ele, sem acabar a partilha. Quem copiar o número para
  outra unidade é tratado como ela.
- No macOS ainda não se reconhecem.

## Juntar pastas dentro de uma partilhada (Linux)

`mount --bind` de uma pasta da pessoa em `<partilhada>/<nome>`, por um auxiliar que o `pkexec` corre como
administrador (texto nos argumentos; abre cada parte do caminho sem seguir ligações e só aceita pastas da
própria pessoa). Guardado em `joins.json`; não sobrevive a reiniciar o computador. Mover um ficheiro entre
a pasta juntada e o resto da partilha não é uma mudança de nome: o programa do outro lado copia.

## Porquê cada forma de montar

- **Linux, FUSE**: o `fusermount3` já vem nas distribuições com ambiente gráfico: monta sem root e sem
  instalar nada. A biblioteca é a `go-fuse`, dentro do programa de computador.
- **sshfs/SFTP** pede um pacote a mais e uma conta ou chave SSH, que dá muito mais do que uma pasta.
- **WebDAV** não tem escrita parcial nem erros de ficheiro como os locais, e cada sistema guarda a sua cache.

### Windows (WinFsp)

A biblioteca é a `cgofuse` sem cgo: carrega a DLL do WinFsp em tempo de execução, pelo caminho completo lido
de `HKLM\SOFTWARE\WinFsp\InstallDir`, por isso a compilação cruzada não muda. Compilado com cgo no Windows, o
programa só partilha.

- **Licença** ([License.txt](https://github.com/winfsp/winfsp/blob/master/License.txt), conferida a
  2026-12-27): GPLv3 com exceção para software livre. A exceção permite usar a DLL e distribuir o instalador
  sem o alterar **só** se o programa for distribuído com uma licença livre, mostrar na interface e na
  documentação «WinFsp - Windows File System Proxy, Copyright (C) Bill Zissimopoulos» com o endereço
  <https://github.com/winfsp/winfsp>, e não for distribuído com software proprietário.
- **O Bindnet não tem hoje ficheiro de licença**, por isso a exceção não se aplica a quem o distribuir.
  **Decisão por tomar**: escolher uma licença livre ou comprar a licença comercial do WinFsp (a exceção também
  exclui distribuição junto com software proprietário: conferir os ficheiros do Visual C++ da Microsoft e o instalador KaxaFirme).
- O instalador traz o WinFsp 2.2.26323 (`winfsp-2.2.26323.msi` do GitHub, SHA-256
  `36ce01f9eedbbe6842b7fb4bedc79d7d4f71983e8aceb6877b46a07b331c7e19`), por pedido do dono a 2026-12-30.
  `BINDNET_BUNDLE_WINFSP=0` em `scripts/windows-payload.{sh,ps1}` deixa-o de fora. A instalação confere o SHA-256
  e a assinatura Authenticode antes de o instalar em silêncio. O instalador verifica a versão que já lá está:
  instala se faltar, atualiza se for mais antiga e não mexe numa igual, mais nova ou que não saiba ler. O que ele
  próprio instalou fica anotado em `HKLM\SOFTWARE\Bindnet` e sai na desinstalação. A decisão da
  licença, acima, continua por tomar antes de distribuir o instalador a terceiros.
- WinFsp - Windows File System Proxy, Copyright (C) Bill Zissimopoulos — <https://github.com/winfsp/winfsp>
- A pasta aparece com permissões só para quem iniciou sessão. Nomes que o Windows não aceita (`: * ? " < > |`,
  ponto ou espaço no fim, nomes reservados) não se mostram.
- **Formatar nunca chega ao dono.** Entre os dois só passam pedidos de ficheiros (ver o protocolo), nenhum sobre o disco.
  Uma letra monta-se como unidade de rede (`\\Bindnet-Z\<nó> <nome>`, `mount/winfsp/options.go`), porque a um disco local
  o Windows oferece «Formatar». Numa pasta, em vez de letra, o Windows não aceita a rede. Ensaio:
  `TestFormattingNeverReachesTheOwner`, só em Windows. Com «Ver e alterar» continua a poder apagar-se ficheiro a ficheiro.

### macOS (NFSv3 num socket local)

Não precisa de extensão do núcleo: o programa serve a pasta com a `go-nfs` e o `/sbin/mount_nfs` monta-a.

Um servidor NFS numa porta, mesmo só em `127.0.0.1`, estaria ao alcance de qualquer utilizador do computador,
e o NFSv3 não autentica quem liga. Por isso **não há porta**: o servidor escuta num socket de ficheiro dentro
de uma pasta temporária `0700`, que só a própria pessoa (e o root) alcança. O `mount_nfs` da Apple declara esse
transporte (`port=/caminho`, `mountport=/caminho`,
[código](https://github.com/apple-oss-distributions/NFS/blob/main/mount_nfs/mount_nfs.c)). Se um macOS o
recusar, a montagem falha com aviso; nunca se passa para uma porta de rede. As pastas `Bindnet-pastas` e a do
nó ficam `0700`, para os outros utilizadores não chegarem à pasta já montada.

Diferenças em relação ao Linux: o NFS não abre nem fecha ficheiros, por isso o que se grava chega ao dono
cerca de 1 s depois da última escrita, e uma falha é avisada pelo programa (com cópia em
`~/Bindnet-não-enviados`) e não ao programa que gravou. Numa pasta com escrita o macOS pode criar ficheiros
`._nome` e `.DS_Store`.

## Acordo (`services/bindnet-backend/internal/folders`, tabela `mesh_folders`)

1. O dono escolhe a pasta **no aparelho onde ela está** (janela do Bindnet ou app do celular), o nó, só ver ou
   alterar, e até quando.
2. O outro lado aceita. Só então a pasta passa a existir para ele.
3. Qualquer dos dois termina quando quiser; o aviso repete-se até chegar. Quem recebe pode também só
   «Desligar»: a pasta sai do computador e o acordo fica.

O caminho no disco nunca sai do programa do dono (`folders.json`, na configuração dele): nem o backend nem o
outro nó o conhecem. O painel mostra-o porque o programa deste computador lho diz.

## Por onde passa

Programa → backend → canal direto (rede local ou internet direta) → backend → programa.

- **Por omissão não passa pelo gateway (Pangolin).** Só o dono o pode permitir, por partilha, ao criá-la ou
  depois («Permitir pelo gateway»). Fechar vale logo e corta o que estiver ligado; abrir só vale depois de o
  outro nó o saber. O dono recusa uma ligação que chegue pelo gateway sem isso, mesmo que o outro a tente.
- Entre os dois programas vai HTTP/2 em TLS 1.3 (ver [o protocolo](#protocolo-entre-os-programas)).

## Predefinições

- **Só leitura** até o dono escolher o contrário.
- As pastas aceites **voltam a montar-se sozinhas** quando o programa arranca. «Desligar» (ou retirá-la no
  explorador) desliga-a até a pessoa a voltar a ligar; desligar o computador não conta.
- Ao partilhar, o programa **avisa** se a pasta tiver `.env`, chaves ou afins, mas **não os esconde**. Esconder
  ou não é uma decisão por tomar.

## Regras

- **Rede em baixo**: uma operação espera até 3 s por uma ligação que caiu agora; com o nó desligado falha
  logo («host is down»), para o explorador não prender. Uma gravação espera até 30 s.
- **Gravar sem perder** (computadores): com a rede em baixo por pouco tempo, o que ia a caminho repete-se. A
  cópia em disco (`por-enviar`) só existe para um ficheiro **reescrito por inteiro** (aberto a cortar, ou criado)
  **até 256 MB**, e só até à primeira confirmação do dono: aí a gravação continua mesmo que o programa do dono
  recomece e, se não chegar, o ficheiro fica em `~/Bindnet-não-enviados`, com aviso na janela.
  Nos outros casos (mudar no sítio, acrescentar, acima de 256 MB, escrever depois de já confirmado) o que
  falta enviar está só na memória: se não chegar, a gravação dá erro e o aviso diz que não ficou cópia; se o
  dono recomeçar a meio não se reenvia; e se o programa do Bindnet ou o computador forem abaixo, perde-se.
- **Dois a mudar o mesmo ficheiro**: ficam as duas versões, a segunda com o nome do nó e a hora.
- **Apagar** é a sério, como numa pasta local: não passa pelo lixo do dono.
- **Montar**: só em pasta vazia ou nova; se houver conteúdo usa outro nome («(2)»). Ao sair a pasta é retirada,
  mesmo com ficheiros abertos. Se o programa morrer, um vigia retira-a (Linux e macOS; no Windows é o WinFsp) e
  no arranque limpam-se as que ficaram.
- **Prioridade**: sem sessão de ecrã, de controle nem de som, usa a rede toda. Com uma, pede e envia aos bocados
  de 16 KiB, começa em 2 MB/s (256 KB/s se a sessão for por Bluetooth) e recua até 256 KB/s quando o atraso dos
  canais de controle sobe acima do menor visto mais uma folga que depende do meio: 0,2 ms por USB; 0,5 ms numa
  rede com base abaixo de 2 ms (hotspot ou cabo, que não se distinguem); 6 ms na internet direta e gateway;
  4 ms no resto. A sessão é sentida no pedaço seguinte ao estado que o agente conta (hoje de segundo a
  segundo). Limite conhecido: se só um dos lados souber da sessão, o outro pode ainda enviar até 256 KiB de
  cada pedido sem ritmo. Os tempos do controle com uma cópia em curso estão por medir.
- **Ficheiros abertos**: com a ligação viva, ficam abertos sem prazo. Perdida a ligação, o dono guarda-os 2
  minutos. Revogar fecha-os logo.

## Segurança

- Só se abre pela raiz (`os.Root`): `..`, ligações simbólicas para fora e trocas a meio não saem da pasta.
- **Caminho final:** o que se confere é o sítio onde a pasta fica mesmo, dito pelo sistema (`internal/folders/final`, o único sítio que o pergunta), e
  confirma-se outra vez com ela já aberta. Se o Windows não o souber dizer, recusa-se. Uma pasta deste computador pedida como pasta de rede também.
- Nunca passam setuid, setgid nem sticky. Só leitura é imposta pelo dono, não por quem recebe.
- **Nunca se partilham** (salvo a raiz de um volume que não seja do sistema, acima): o disco do sistema, a pasta pessoal inteira, as do sistema, as de configuração (tudo o que na
  pasta pessoal começa por ponto), as de chaves e a instalação do Bindnet. Dentro de uma pasta partilhada, os
  pastas `.ssh` e `.gnupg` não aparecem, nem por um nome alternativo (curto do Windows, outras maiúsculas).
  Um `.env` ou uma chave com outro nome aparecem, com aviso ao partilhar.
- **Revogar** corta as ligações abertas no momento, a meio de um ficheiro. Prazo, fim do emparelhamento, meio
  ou modo da malha que deixem de valer são conferidos a cada segundo.
- Contam as mesmas regras dos serviços: modo da malha e meios aceites («Por onde»).
- **O que os backends veem**: levam só bytes cifrados, mas conhecem a chave da partilha (derivam-na da do
  emparelhamento). Um backend comprometido podia fazer-se passar por um dos lados. Não é cifra ponta a ponta
  contra o próprio Bindnet.
- O meio de um pedido que chega é decidido pelo cabeçalho `X-Bindnet-Channel`, que o nginx escreve; a rota do
  painel apaga-o.
- **Limites**: 1024 ficheiros abertos e 16 sessões por partilha, 4 ligações por partilha e sentido, blocos de
  1 MiB (24 em memória ao mesmo tempo; os outros pedidos de bytes esperam, os restantes passam), pedidos JSON de
  64 KiB, árvore até 500 000 entradas com 2 pedidos pesados de cada vez, 50 partilhas
  abertas.

## Protocolo entre os programas

Para quem for fazer outro cliente ou dono (Android, por exemplo). Fonte: `internal/folders/wire`, `serve`,
`host` e `link` em `services/bindnet-desktop`; `internal/folders` em `services/bindnet-backend`.

### 1. Acordo entre os dois nós

`POST /api/mesh/pairing/{id}/folders`, assinado como os outros pedidos entre nós
([pairing.md](pairing.md)), corpo até 4 KiB:

```json
{"action":"offer","shareId":"<32 hex>","name":"Fotos","write":false,"minutes":0,"gateway":false,"removable":false}
```

`action`: `offer` (cria um pedido no destino), `accept`, `end` (recusar, cancelar ou encerrar; repete-se até
haver resposta) e `route` (o dono abre ou fecha o gateway). Respostas: 204, ou 400/401/403/409/410 (403: as permissões desse nó não o deixam); 404 quer dizer
um Bindnet sem pastas. O id é escolhido pelo programa do dono; o caminho no disco nunca é enviado.

### 2. Programa ↔ o seu Bindnet (sessão do painel)

- `GET /api/folders/agent?tag=T`: espera até 20 s por uma mudança e responde
  `{"tag","folders":[...],"calls":[{"shareId","ticket"}],"choose","drives":{"<pairingId>":{"share","mount"}}}`. Cada pasta: `id`, `pairingId`, `node`,
  `direction` (`out` = é deste computador), `name`, `write`, `gateway`, `minutes`, `state` (`pending_out`,
  `pending_in`, `active`, `declined`, `ended`), `expiresAt`, `linked` e, só ativa, `key` (64 hex). Quem não
  estiver a pedir há mais de 3 s conta como «programa fechado».
- `PUT /api/folders/agent/status`: o que o programa vê, para o painel.
- `POST /api/folders` (oferecer), `POST /api/folders/{id}/{accept|link|unlink|end|gateway-on|gateway-off}`.
  Uma pasta oferecida a vários nós são várias partilhas da mesma pasta: cada nó tem as suas permissões, o seu
  gateway e o seu prazo, e acabar com uma não mexe nas outras. A janela do computador faz um pedido por nó.
- **Quem usa** a pasta: `POST /api/folders/{id}/connect` devolve `{"ticket"}`.
- **O dono** recebe o bilhete em `calls`.
- Ambos trocam o bilhete por um fluxo de bytes: `GET /api/folders/stream/{ticket}` com
  `Connection: Upgrade` e `Upgrade: bindnet-folder`, resposta `101`. Sem sessão; o bilhete serve uma vez e dura
  10 s. Depois do `101` a ligação é o fluxo em bruto. Os computadores tentam primeiro `http://10.91.0.1:8090`
  (só existe na própria máquina) e depois o endereço do painel.

### 3. TLS e prova

Sobre o fluxo: **TLS 1.3**, quem usa é o cliente TLS e o dono é o servidor; ALPN `h2`; certificados
autoassinados de ocasião, **não verificados**; sem tickets de sessão. A autenticação é a prova seguinte, e
nada de HTTP passa antes dela (10 s no total):

1. `chave` = os 32 bytes de `key` = `HMAC-SHA256(chave do emparelhamento, "bindnet-folder-v1:" + shareId)`.
2. `material` = exportador TLS com o rótulo `EXPORTER-bindnet-folder-v1`, sem contexto, 32 bytes.
3. O cliente envia `HMAC-SHA256(chave, "client" || material)` (32 bytes).
4. O servidor confere (comparação em tempo constante); se falhar, fecha sem responder. Se não, envia
   `HMAC-SHA256(chave, "server" || material)`, que o cliente confere.

### 4. HTTP/2

Todos os pedidos levam `X-Bindnet-Session`: 32 hex minúsculos, ao acaso, um por montagem e **o mesmo nas
religações**: o dono guarda os ficheiros abertos dessa sessão enquanto houver uma ligação que a tenha usado, e
2 minutos depois de a última cair. Quem fecha as ligações paradas perde os ficheiros abertos ao fim desse
prazo. O dono aceita até 128 pedidos por ligação, com 256 KiB por ler em cada um.

JSON em `POST`: resposta 200 com JSON ou 204; falha 404 (`ENOENT`) ou 409, sempre com `{"code":"..."}`.
Códigos: `ENOENT EEXIST ENOTDIR EISDIR ENOTEMPTY EACCES EPERM EROFS EINVAL ENOSPC ENAMETOOLONG EXDEV EBUSY
EFBIG ENFILE ESTALE EIO`.

| Rota | Pedido | Resposta |
| --- | --- | --- |
| `/v1/info` | `{}` | `{"write","total","free"}` |
| `/v1/stat` | `{"path"}` | entrada |
| `/v1/list` | `{"path"}` | lista de entradas |
| `/v1/tree` | `{"skip":[],"tag"}` | `{"tag","same","entries":[]}` (caminhos em `n`) |
| `/v1/blocks` | `{"path"}` | `{"entry","sums":[base64 SHA-256 por bloco de 1 MiB]}` |
| `/v1/mkdir` | `{"path","mode"}` | 204 |
| `/v1/remove` | `{"path","dir","trash","expect"}` | 204 |
| `/v1/rename` | `{"path","to","noReplace"}` | 204 |
| `/v1/change` | `{"path","handle","size","time","mode"}` | entrada |
| `/v1/open` | `{"path","write","create","exclusive","truncate","patch","mode","expect"}` | `{"handle","entry","before"}` |
| `/v1/commit` | `{"handle","durable"}` | entrada |
| `/v1/close` | `{"handle"}` | 204 |
| `GET /v1/read?h=&o=&n=` | — | os bytes, com `Content-Length`; menos do que `n` é o fim |
| `PUT /v1/write?h=&o=[&c=close\|durable]` | os bytes (até 1 MiB) | 204, ou a entrada se vier `c` (confirma) |

`expect` (uma entrada: valem `d`, `s` e `t`; sem `t` = não existir) é uma condição que o **dono** confere ao abrir
e outra vez ao confirmar: se o ficheiro mudou, `EBUSY`; se desapareceu e não vem `create`, `ENOENT`. `before`
só vem quando o dono escreve à parte: é o ficheiro que continua no lugar até ao `commit` (`entry` é a cópia).

Entrada: `{"n":nome,"d":é pasta,"s":tamanho,"t":hora em ns,"m":permissões 0777}`; `d` e `s` omitidos quando
falsos ou zero.

### 5. Regras do dono

- Caminhos relativos com `/`; `.` é a raiz. Recusar `..`, nomes vazios, `\0`, UTF-8 inválido, nomes acima de
  255 bytes e caminhos acima de 4096. `.ssh`, `.gnupg`, `.bindnet-lixo` e o prefixo `.bindnet-parte-` respondem
  `ENOENT`, sem distinguir maiúsculas. Nunca seguir ligações para fora da pasta.
- Só leitura é imposta aqui: tudo o que muda responde `EROFS`.
- O `handle` de um ficheiro aberto é um número **ao acaso** de 62 bits, nunca em série: depois de o dono
  recomeçar, um número antigo não pode calhar a outro ficheiro. Um número desconhecido responde `ESTALE`.
- Abrir para reescrever um ficheiro com conteúdo (`truncate`, `patch` ou `expect`) escreve numa cópia à parte,
  que só o substitui em `commit` (ou `c=`). Fechar sem confirmar deita-a fora. Se o original mudou entretanto,
  fica ao lado com o nome `nome (versão de <dono> AAAA-MM-DD HH.MM.SS).ext`; com `expect`, responde `EBUSY`.
- Um ficheiro novo (`create`) também é escrito à parte: só aparece na pasta do dono quando é fechado ou
  confirmado, para ninguém lá abrir um ficheiro a meio.
- Só passam ficheiros normais e pastas.

### 6. Obrigações de quem usa

- **Não confiar no dono**: ignorar nomes inválidos, repetidos ou escondidos; tratar tamanhos negativos como 0.
- Repetir só o que não faz mal repetir; `open` com `exclusive`, `mkdir`, `remove` e `rename` não se repetem
  depois de enviados. Esperar 3 s por religar em geral e 30 s numa gravação.
- Guardar em disco o que se escreveu até ao `commit`. Com `ESTALE` (o dono recomeçou), só se reenvia se
  houver cópia inteira e o ficheiro não tiver sido apagado ou substituído por quem o grava. Reabre-se com
  `write`, `truncate`, **sem `create`** e com `expect` = `before` da abertura original (ou `entry`, se não veio
  `before`), envia-se tudo e confirma-se. Com `EBUSY` ou `ENOENT`, ou em qualquer outra falha, guarda-se a
  cópia neste aparelho e avisa-se; nunca se escreve sem a condição. Num ficheiro escrito no próprio lugar
  (novo ou vazio) e já em parte enviado, a condição falha e fica a cópia.
- O controle remoto tem prioridade: o dono modera o ritmo (`pace.go`).

### 7. O celular

O celular emparelha com um Bindnet, não é um, e **não recebe ligações**: nos dois sentidos é ele que liga ao
computador. O acordo usa as rotas entre nós, com os pedidos assinados dele:

- `GET /api/mesh/pairing/{id}/folders` (só para um celular; um nó recebe 404): resposta assinada
  `{"folders":[{"id","name","write","gateway","state":"pending"|"active","expiresAt","removable"}],"mine":[...]}`: em `folders`
  as pastas do computador, em `mine` as do celular, com os mesmos campos. O que acabou deixa de vir. Ao celular nada se envia: ele pergunta.
- `POST /api/mesh/pairing/{id}/folders` com `accept`, `end` (recusar, deixar de usar ou parar a
  partilha) ou `offer` (uma pasta do celular).
- Os bytes: `GET /_bindnet/pairing/{id}/folder/{shareId}` assinado, com `Upgrade: bindnet-folder`. A chave da
  prova deriva-a o celular da chave do emparelhamento. Os pontos 3 a 6 valem sem mudanças.

No app (`services/bindnet-android`, `core/folders` e `folders/`): um `DocumentsProvider`, exportado só com
`MANAGE_DOCUMENTS`, dá uma raiz por pasta aceite; ler e gravar passam por
`StorageManager.openProxyFileDescriptor`, por blocos, sem descarregar o ficheiro. O TLS é o da BouncyCastle
(`bctls`), porque o do Android não dá o exportador; o HTTP/2 é o do OkHttp. Os caminhos
são, por esta ordem, a rede local, a internet direta (pela sessão de serviços com o agente, se os dois a
aceitarem) e o gateway, só se o dono o permitir. O que se escreve num ficheiro novo ou reescrito fica em
disco (até 512 MiB) até o dono confirmar; se falhar, vai para `Transferências/Bindnet`, com notificação, e fica
na lista do app até a pessoa a dispensar. Uma alteração parcial que falhe não deixa cópia: a notificação pede
para gravar de novo.

**Ritmo no celular** (`core/folders/files/Pace.kt`). Sem sessão, pedaços de 64 KiB e a rede toda. Com ecrã,
controle ou som, cada pedaço (4 a 16 KiB, um de cada vez por ficheiro, sem leitura adiantada) só pode ocupar o
canal a folga do meio, como no computador (`pace.go`): 0,2 ms por USB, 0,5 ms numa rede com base abaixo de
2 ms (hotspot), 6 ms na internet direta e pelo gateway, 4 ms no resto. O débito mede-se pelos próprios pedaços
e o atraso é o do canal do controle; o ritmo recua quando o atraso sobe e nunca passa de metade do débito
visto. Se nem 4 KiB couberem, a cópia espera enquanto houver gestos nos últimos 2 s, sem falhar a gravação. Os
limites que isto serve (ida e volta, p95) só se confirmam medindo com carga.

**Por que meio chegou o pedido.** O dono não acredita no que o pedido diz:

| Como chega ao computador | Meio que conta |
| --- | --- |
| Ao nginx, pela rede | o do endereço visto pelo nginx (rede, USB ou Bluetooth) |
| Ao nginx, pelo gateway | gateway: só com a partilha aberta ao gateway |
| Pela sessão com o agente | o que o agente disser ao painel, numa resposta autenticada: o meio por onde chegam agora as ligações desse celular, e o mais aberto se forem vários (gateway, internet direta, rede local, Bluetooth, USB) |
| Direto ao nginx, com o endereço do celular escondido pelo Docker, e o agente a responder que não traz nada dele | rede local, como nos outros serviços: o que vem pelo gateway traz a marca do nginx |
| Pela sessão com o agente, sem essa resposta (agente antigo ou fechado) | nenhum: recusado |

Uma recusa só por causa do meio é um `421`: por outro caminho ainda pode valer.

O app tem de: (1) abrir a ligação na sessão de serviços com o nome `mesh-direct.bindnet.internal`, como as
outras; (2) assinar o pedido como nos outros caminhos, sem dizer o meio; (3) passar ao caminho seguinte com um
`421`, e parar logo com um `403` ou `410` que traga `X-Bindnet-Final` igual ao identificador do emparelhamento
(sem o cabeçalho pode ser outro servidor no mesmo endereço); um `429` não é definitivo: volta a tentar mais
tarde; (4) com o gateway fechado na partilha, não aceitar segmentos por ele. O
dono impõe a mesma regra do gateway sem depender do app.

**As pastas do celular** (`core/folders/owner`, `folders/own`). A pasta escolhe-se em Ferramentas → Pastas, no
seletor do Android: o app só chega ao que está dentro dela, e a permissão devolve-se quando a partilha acaba. No
computador aparece como as outras, em `~/Bindnet-pastas/<celular>/<pasta>`.

- `GET /api/mesh/pairing/{id}/folders/calls` (assinado, só para um celular): espera até 10 s que o computador
  queira abrir uma pasta e responde `{"calls":["<shareId>"]}`. O app só pergunta enquanto tiver uma partilha
  aceite.
  Com `?wait=0` responde logo (a chamada continua pendente): o celular usa-o, de 6 em 6 s e só pelos endereços
  deles, com os computadores que não estão em uso e com quem tem pastas suas, para não lhes ficar com um pedido
  preso. Cada computador só abre as pastas que lhe foram partilhadas, com a chave dele; a internet direta só com o
  que está em uso. Um Bindnet anterior ignora o parâmetro e segura o pedido até 10 s.
- O celular abre então a mesma rota dos bytes, `GET /_bindnet/pairing/{id}/folder/{shareId}`, e é ele o servidor TLS
  e HTTP/2 (pontos 3 a 5). `409` quer dizer que já ninguém está à espera; `421` e `410` como no outro sentido.
- Diferenças do ponto 5: não há `tree`, `blocks` nem lixo (respondem com erro); a hora e as permissões não se
  mudam; até 256 ficheiros abertos; uma pasta com conteúdo nunca se apaga de uma vez, porque o Android levava tudo.
- Ao partilhar escolhe-se, por pasta, se passa também pela internet direta (P2P, ligada de origem) e pelo gateway
  (desligado de origem). O P2P é só do celular, que é quem abre a ligação: sem ele, a pasta não usa a sessão com o
  agente, que muda de canal sozinha, e vai só pela rede local e pelo gateway, se deixado. Não passa no protocolo.
- Uma pasta do celular só se abre com o app a correr. O Android pode pará-lo; com a ligação do Bindnet ligada, o
  serviço dela mantém-no. Sem resposta em poucos segundos o computador mostra que o celular não respondeu.
- O Android não deixa escolher a raiz do armazenamento, `Transferências` nem `Android/data`.

O app pergunta de minuto a minuto se há pastas oferecidas pelo computador (com a ligação do Bindnet ligada) e avisa
com uma notificação.

## Ensaios

`go test ./internal/folders/...` em `services/bindnet-desktop`: dois nós na mesma máquina, com rede que se
atrasa, cala e corta, e só pastas temporárias. A tradução dos pedidos do WinFsp e o servidor NFS têm ensaios
próprios que correm no Linux. No Linux, o processo de ensaio que abre ficheiros na sua própria pasta montada já
ficou preso uma vez, ao lançar outro processo: é do ensaio, porque o programa não abre ficheiros nas pastas que
monta.

Para ensaiar outro cliente contra o dono verdadeiro (serve, TLS e prova), sem o resto do Bindnet:
`go run ./internal/folders/serve/testowner -dir D -key HEX -share ID -listen 127.0.0.1:0 [-write]`. Escreve
`READY <porta>`; depois de ligar por TCP começa logo o TLS da pasta. Uma linha `restart` na entrada recomeça o
dono (responde `RESTARTED`); o fim da entrada termina-o. No sentido contrário, `internal/folders/link/testuser
-connect 127.0.0.1:PORTA -key HEX` usa a pasta de outro dono com o cliente verdadeiro; `PhoneOwnerTest`, no app,
corre-o se `BINDNET_TEST_USER` apontar para ele.
