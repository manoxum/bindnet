# Bindnet sem Docker

Há uma versão para [Linux](#linux), outra para [Windows](#windows) e outra para [macOS](#macos). Como se gera e
lança o instalador de Windows: [abaixo](#instalador-de-windows-como-se-gera-entrega-e-lança).
Em todas, o programa `bindnet-native` (`services/bindnet-desktop/cmd/bindnet-native`) traz os
serviços dentro; o Docker só é preciso na máquina que gera os instaladores.

```sh
kaxf bin installer native --build -p linux-amd64     # também windows-amd64, darwin-amd64 e darwin-arm64
```

O instalador fica em
`~/kaxf-apps/releases/bindnet/<versão>/bindnet-native-<versão>-<sistema>-<arquitetura>-installer`
(`.exe` no Windows), um só ficheiro por sistema e arquitetura. O programa instalado mostra os
passos na janela do próprio sistema (GTK 4 no Linux, Cocoa no macOS, WPF no Windows) ou, sem
ecrã, no terminal; só dá a instalação por feita quando `http://localhost` responde e, se falhar,
mostra o motivo e os registos. Antes de instalar confirma, sem escutar na rede, que as portas
estão livres. Não há domínio nem senha predefinidos: abre-se o
[assistente](admin-panel.md#primeiro-arranque-assistente) em `http://localhost`. O programa de
computador (ícone e janela) vai dentro e segue o domínio escolhido, depois de o provar pelo
certificado da CA local. O registo da instalação fica na pasta temporária
(`bindnet-instalacao-*.log`).

## Linux

Para Linux com systemd e NetworkManager, em `amd64`. Instala os serviços como unidades systemd.
`arm64` ainda não se gera: o pacote sai das imagens Docker, e as de `arm64` pedem emulação
(binfmt) ou uma máquina `arm64`.

### Como funciona

- **Uma só definição**: os serviços são os do `docker-compose`. O gerador
  (`kaxf bin build native-payload`) junta o compose, com as variáveis por resolver, e o
  sistema de ficheiros de cada imagem. A instalação converte-os em
  `bindnet-<serviço>.service`, agrupados em `bindnet.target`. Mudar um serviço no
  compose muda também esta versão; não há segunda lista para manter.
- **Isolamento**: cada serviço corre com `RootDirectory` na sua imagem, as
  capacidades que teria no Docker e, fora do `network_mode: host`, um espaço de
  rede próprio ligado à ponte `br-bindnet` (`10.91.0.1/24`), com os mesmos endereços.
- **Rede**: as portas publicadas são regras de `iptables` nas cadeias
  `BINDNET-NATIVE*`. Da rede local só entram as portas publicadas. A da descoberta e do
  emparelhamento (8531) é aceite das redes locais à frente da firewall do sistema, também pela
  partilha por cabo de um telemóvel; com `firewalld` pode ser preciso abri-la à mão.
- **Nomes**: `bindnet-names@<serviço>` responde em `127.0.0.11`, como o DNS do
  Docker, e passa o resto ao DNS do Bindnet.
- **Ordem**: `bindnet-ready@<serviço>` repete a verificação de saúde do compose e
  é por ela que os dependentes esperam.
- **Worker**: com `BINDNET_RUNTIME=native` usa `systemctl` e `nsenter` em vez do
  Docker (`internal/compose/native.go`). As ações continuam fixas: não há
  execução arbitrária pela API.
- **Túneis Pangolin**: uma unidade `bindnet-newt@<nome>` por site.

Uma instalação ou atualização fecha o programa de computador e volta a abri-lo a quem o tinha aberto,
pela unidade do arranque automático (`app-bindnet\x2dserver@autostart.service`), para o GNOME manter as
permissões dadas.

### Ficheiros

| Caminho | Conteúdo |
| --- | --- |
| `/etc/bindnet/bindnet.env` | configuração e senhas dos serviços, geradas na instalação (só root) |
| `/var/lib/bindnet/volumes/` | dados: PostgreSQL, nginx, certificados, ficheiros. **Nunca apagar** |
| `/var/lib/bindnet/rootfs/` | os serviços; substituídos em cada atualização |
| `/usr/local/lib/bindnet/` | o programa (também em `/usr/local/bin/bindnet-native`), o programa de computador e a CA local (`authority.crt`) |
| `/etc/xdg/autostart/bindnet-server.desktop` | abre o ícone em cada sessão |

### Usar

`bindnet-native` sem argumentos instala, se for preciso, e abre o programa de computador. A
autorização é pedida pelo sistema (`pkexec`) ou, sem ecrã, pelo `sudo`. Com `sudo`: `install`,
`uninstall`, `start`, `stop`, `restart`, `status` e `apply` (depois de editar `bindnet.env`).
A CA local fica nas raízes de confiança do sistema e nos navegadores de quem instalou (com
`certutil`, se existir). Os registos estão em
`journalctl -u 'bindnet-*'`.

- Atualizar mantém os dados e as senhas. Só se apagam os serviços antigos depois
  de todos terem parado, para o PostgreSQL fechar sem recuperação.
- `uninstall` guarda os dados e, num terminal, pergunta se os apaga; `uninstall --purge` apaga-os. Retirar o atalho
  pelo KaxaFirme também retira os serviços (os dados ficam).
- Saem também, de cada conta, o arranque com a sessão, o ícone, a extensão do GNOME, a autorização e a CA
  nos navegadores (só a desta instalação), o que o programa volta a criar (agente, registos, perfil da janela),
  o `adb` do instalador e a ligação `bindnet-dns` do NetworkManager. Ficam as definições e a sessão no
  porta-chaves; com `--purge` saem as definições de cada conta (a sessão só quando é o KaxaFirme a pedir, que
  corre como a pessoa). Os ficheiros recebidos ficam sempre.

### adb incluído

O `adb` (Android SDK platform-tools 37.0.4, SHA-256 fixado em `scripts/payload-common.sh` e
`scripts/windows-payload.ps1`) vai dentro dos instaladores de Windows e Linux, numa pasta `platform-tools` ao
lado do programa de computador. O programa de computador instalado sozinho (alvo `desktop`) leva-o dentro do
próprio executável (`scripts/desktop-tools.sh`, etiqueta `bundleadb`) e extrai-o para a sua pasta de
definições; não há o de Linux arm64, que a Google não publica. O programa acrescenta-o ao fim do `PATH` do
agente: um `adb` que a pessoa já tenha continua a ser o usado. `BINDNET_BUNDLE_ADB=0` deixa-o de fora.

No macOS o caminho está feito (instalador e programa sozinho), mas **o `adb` ainda não vai**: falta fixar em
`ADB_DARWIN_SHA` o SHA-256 de `platform-tools_r37.0.4-darwin.zip`
(<https://dl.google.com/android/repository/>).

**Licença por decidir antes de distribuir a terceiros** (inclui publicar uma versão do alvo `desktop`): o
binário da Google vem sob a
[licença do Android SDK](https://developer.android.com/studio/terms), cuja secção 3.4 não permite copiar nem
redistribuir o SDK ou partes dele, salvo o que as licenças de código aberto de terceiros exijam; o código do
adb é Apache 2.0 e compilá-lo a partir da fonte é a alternativa.

### USB no Linux

O instalador grava `/etc/udev/rules.d/70-bindnet-android.rules`, que dá à sessão local ativa (`uaccess`) só a
interface do adb (`ff4201`, presente apenas com a depuração USB ligada), e a desinstalação retira-a. O
programa instalado sozinho não tem administrador e usa as regras da distribuição. No Windows o `adb` precisa
de um controlador WinUSB para essa interface: muitos telefones pedem-no ao próprio Windows; os outros precisam
do controlador do fabricante ou do «Google USB Driver», que o Bindnet não traz.

### Limites

- Não coexiste com o Bindnet em Docker no mesmo computador (mesmas portas e
  endereços); a instalação recusa-se. Também não traz os dados do Docker: usar a
  cópia de segurança do painel.
- As aplicações integradas da rede `wnet` são contentores e não aparecem aqui.
- Um serviço novo no compose que use uma opção que `internal/native` não conhece
  tem de ser tratado lá.

## Windows

Para Windows 10/11 ou Server, `amd64`. Já foi instalado num Windows real (2026-12-31); a maior parte das funções está por experimentar.

Depois de
o programa copiado, o assistente KaxaFirme pede logo a autorização de
administrador e instala o serviço. Não há senha gerada: abre-se o
[assistente](admin-panel.md#primeiro-arranque-assistente) em `http://localhost`. Depois dele, o ícone na bandeja
pede autorização para juntar o domínio escolhido ao ficheiro `hosts`. Uma janela mostra os passos da instalação (registo em
`%TEMP%\bindnet-instalacao-*.log`) e fica um ícone na bandeja para abrir o painel, ver o estado. O atalho chama-se «Bindnet», como o do programa de computador: no mesmo PC, um
substitui o outro no menu Iniciar.

### Como funciona

- **Um serviço**, `Bindnet`, na conta virtual `NT SERVICE\Bindnet`, sem privilégios.
  Vigia o PostgreSQL, o `dns-provider`, o `backend` e o nginx e volta a arrancá-los.
- **Nomes dos outros Bindnets**: um segundo serviço, `BindnetNames` (SYSTEM), põe e retira as regras
  NRPT (ver [dns.md](dns.md)). Uma falha dele não faz falhar a instalação. Regista em
  `C:\Program Files\Bindnet\names.log`.
- **Programa na bandeja**: a instalação fecha-o e volta a abri-lo logo que o serviço arranca, também
  quando falha a meio, sem esperar pela janela de instalação (quem instala à distância ficaria sem
  controlo para a fechar).
- **Registos**: três ficheiros de 1 MB por registo, sem chaves, endereços nem certificados. Do
  programa, do agente de controlo e da janela em `%APPDATA%\bindnet-desktop` (`bindnet-desktop.log`,
  `agent.log`, `window.log`); do serviço em `C:\ProgramData\Bindnet\logs` (só administradores). O
  `access.log` e o `error.log` que o nginx escreve sozinho não passam por este filtro.
- **Migrações**: aplicadas pelo próprio serviço (sem Node), registadas em `_bindnet_migrations`.
- **Painel**: o nginx de borda serve-o com os modelos dos contentores `frontend` e `gateway`,
  a escutar só em `127.0.0.1`.
- **No lugar do `worker`**: uma API mínima num socket Unix (endereços do computador, validar e
  recarregar o nginx). O resto responde «não disponível no Windows».
- **Rede**: firewall só para a sub-rede local: painel e DNS (TCP 80, 443, 53 e UDP 53) em redes
  privadas ou de domínio; a descoberta e o emparelhamento (8531) em qualquer perfil, porque o
  Windows marca como pública a partilha por cabo de um telemóvel. PostgreSQL (5433) e backend (8090) só em `127.0.0.1`. Os três nomes do painel
  ficam no ficheiro `hosts` e a CA local nas raízes de confiança do computador.
- **Origem dos binários**: PostgreSQL (pacote zonky, Maven Central), nginx (nginx.org) e Visual
  C++ Runtime (Microsoft), com SHA-256 fixado em `scripts/windows-payload.sh` (e em
  `scripts/windows-payload.ps1`, usado quando se compila num Windows, sem Docker: os dois mudam juntos).

### Ficheiros

| Caminho | Conteúdo |
| --- | --- |
| `C:\Program Files\Bindnet` | programa e serviços; substituídos em cada atualização |
| `C:\ProgramData\Bindnet` | senhas (`settings.env`), base de dados, certificados, ficheiros e registos (`logs`) |

O Bindnet instalado sem o KaxaFirme fica em «Aplicações instaladas», e desinstalar daí chega: pede a
autorização de administrador sozinho. `bindnet-native.exe uninstall` faz o mesmo; os dados ficam, e
`uninstall --purge` apaga-os. Desinstalar pelo KaxaFirme também retira o serviço (os dados ficam), e nesse
caso o Bindnet não junta outra entrada.

Saem os serviços, as regras NRPT, as regras da firewall (as do Bindnet e as que o Windows criou para os
programas dele), as entradas do `hosts`, a CA local, o arranque com a sessão, o WinFsp que o próprio Bindnet
instalou (fica se já cá estava, se foi atualizado por outro ou se outro programa lá tem um serviço) e a pasta
do programa. De cada conta saem sempre o agente, os registos e a janela em `%APPDATA%\bindnet-desktop`.
Quem desinstala sem o KaxaFirme é perguntado se apaga também os dados («Não» vem escolhido): com sim, ou com
`--purge`, saem `C:\ProgramData\Bindnet`, a pasta `%APPDATA%\bindnet-desktop` de cada conta e a sessão no Gestor
de Credenciais de quem desinstala. Ficam sempre os ficheiros recebidos e, onde uma versão
anterior o instalou, o Microsoft Visual C++, que é partilhado.

A instalação e a remoção pelo KaxaFirme não têm configuração no `kaxf.yml`: o programa traz a marca
`kxf-self-service/v1` (`cmd/bindnet-native/kxf.go`) e responde a `kxf-setup` e `kxf-remove`. Exige um `kaxf`
que a reconheça; um mais antigo instala só o programa e o serviço é instalado ao abrir «Bindnet».

### Não há no Windows

Hotspot, VPN (`vpn-egress`, `vpn-snx`), túneis Pangolin, `docker-host-config`, instalação da CA
pelo painel, procura de Bindnets na rede e aplicações integradas. O programa de computador
(bandeja, controlo remoto) instala-se à parte: `kaxf bin installer desktop --build`.

## Instalador de Windows: como se gera, entrega e lança

Fonte de verdade da estratégia (2026-12-31).

### Gerar

```sh
kaxf bin installer native --build -p windows-amd64
```

- O Windows não usa contentores: o PostgreSQL, o nginx, o Visual C++ Runtime, o WinFsp, o `adb` e a app Android vão
  dentro do pacote; o `backend`, o `dns-provider`, o programa de computador e o agente são compilados para Windows.
  `scripts/windows-payload.sh` junta tudo (`scripts/windows-payload.ps1` quando se compila num Windows). O Docker só
  serve para compilar.
- Compila-se uma coisa de cada vez: nunca dois `kaxf bin` ao mesmo tempo.
- Num Windows, as etapas estão em `scripts/build/windows` e correm ao mesmo tempo, com prioridade baixa: compilar atrasava
  a imagem de uma projeção em curso. Uma que falhe mostra o seu registo e para as outras; `BINDNET_BUILD_SERIAL=1`
  corre-as uma a uma. O painel só se recompila quando muda, e o `npm ci` só quando mudam as dependências
  (`%LOCALAPPDATA%\bindnet-windows\panel.key` e `panel.deps`).
- O pacote é `payload-windows/bindnet.tar.zst`, feito por `cmd/windows-pack` e lido por `internal/winserver/pack`:
  comprimido num só bloco, guarda uma vez o que os programas têm em comum. A janela da instalação vai à cabeça.
- Do Visual C++ da Microsoft vão só os três ficheiros que o PostgreSQL usa, em `postgres\bin`. `scripts/build/vc-runtime.mjs`
  tira-os do instalador oficial e confere o SHA-256. O agente e o ajudante do UAC levam-no dentro (`crt-static`). O Windows
  Update não atualiza estas cópias: uma correção da Microsoft entra mudando os SHA-256 e compilando de novo.
- Os mapas do código do painel não se entregam. Ficam os das últimas 5 compilações em `panel-maps`, na cache de quem
  compila (`%LOCALAPPDATA%\bindnet-windows`), para traduzir um erro visto no navegador; nas imagens, na etapa `build`.
- As páginas do programa de computador (`internal/panel/static`) vão minificadas: `scripts/build/minify-pages.mjs` faz
  as cópias com o esbuild que o painel já traz e o `go build -overlay` troca-as, sem tocar nos originais. O alvo
  `desktop` do `kaxf.yml`, sozinho, ainda leva os originais: é o `kaxf` que o compila.
- Fora dos pacotes, por não terem uso: no Windows, as bibliotecas gráficas do PostgreSQL (StackBuilder), as
  traduções das suas mensagens (`initdb --no-locale`), os `.lib` e os módulos dos testes dele; no Linux, os módulos `-debug` do nginx e o yarn, o corepack
  e os cabeçalhos do Node das migrações. O pacote de Linux comprime-se no nível máximo do zstd: demora cerca de
  40 s a mais e fica um quarto menor.
- Quem compila e envia é só a sessão coordenadora, no Linux.

### Que instalador usar

**Em Windows usa-se sempre `bindnet-native-<versão>-windows-amd64-installer.exe`**, na compilação mais recente, aberto
com duplo clique (assistente). Atualiza o serviço em `C:\Program Files\Bindnet` e também o programa de secretária.
O `bindnet-desktop-…-installer.exe` não atualiza o serviço e não se envia para atualizar um Bindnet.

### Instalação em dois passos

1. O assistente KaxaFirme copia o programa para `%LOCALAPPDATA%\Programs\kxf-bindnet-native\kxf-bindnet-native.exe`.
2. O programa instala o próprio serviço (`kxf-setup`) em `C:\Program Files\Bindnet`, de onde o Bindnet corre.

Os dois ficheiros são iguais (mesmo SHA-256). Todas as compilações levam o mesmo número de versão: **um instalador
identifica-se pelo SHA-256**, não pela versão.

### Entregar e lançar

1. Copiar o instalador e o `.kxf.json` para uma pasta nova da partilha (`instalador-<etiqueta>`) e conferir o SHA-256
   da cópia.
2. Enviar à sessão de cada Windows: caminho, SHA-256, tamanho e commits de origem.
3. Só o utilizador, à frente do ecrã, aprova o UAC.
4. Lançar com duplo clique, sem argumentos (janela do assistente). A linha de comando é só recurso, num PowerShell de
   administrador, e há um caso em que saiu com 0 sem instalar nada (conferir sempre o que ficou instalado):

```powershell
& cmd /c "`"$instalador`" --cli --reinstall --result-file `"$env:TEMP\bnx-res.txt`" 2> `"$env:TEMP\bnx-err.txt`" 1> `"$env:TEMP\bnx-out.txt`""
```

**Nunca passar `install` como argumento:** o instalador do kxf não o conhece e sai com código 2, sem janela nem
registo. `bindnet-native.exe install` só serve para o programa compilado diretamente no Windows, sem instalador.

### Quando não instala

- O instalador não tem consola: sem redirecionar a saída para ficheiros, o erro perde-se. Com elevação, o
  redirecionamento faz-se dentro do PowerShell já elevado.
- `--help`, sem elevação, mostra se o programa arranca sem instalar nada.
- Por explicar: num computador, o instalador lançado sem argumentos e sem elevação saiu com 0 sem abrir janela.

## macOS

Para macOS 12 (Monterey) ou mais recente, `arm64` (Apple Silicon) e `amd64` (Intel).
**Ainda não foi experimentado num Mac verdadeiro.**

### Como funciona

- **Um serviço launchd**, `com.bindnet.server`, na conta `_bindnet`, sem privilégios, sessão nem
  senha. É o mesmo servidor do Windows: vigia o PostgreSQL, o `dns-provider`, o `backend` e o
  nginx, aplica as migrações e responde no lugar do `worker`.
- **Ícone**: `com.bindnet.Desktop.server` abre o programa de computador em cada sessão; o ícone
  da barra de menus é um guião Cocoa (a biblioteca da bandeja precisa de cgo).
- **Portas**: sem root, o macOS só deixa abrir portas baixas em todos os endereços. O
  `dns-provider` usa por isso um só socket na porta 53 e responde apenas a este computador e às
  redes a que está ligado.
- **Firewall**: a do macOS decide por programa; a instalação autoriza o nginx, o `dns-provider` e o
  `backend` (ligações diretas entre nós), por isso o emparelhamento também funciona pela
  partilha por cabo de um telemóvel.
- **Nomes e certificado**: a CA local, lida da base de dados, junta-se ao porta-chaves do sistema;
  depois do assistente, o ícone pede autorização para juntar o domínio ao `/etc/hosts`.
- **Administrador**: pedido pelo diálogo do sistema (ou `sudo`, sem ecrã). Nada corre como root a
  partir de uma pasta da pessoa: é copiado para uma pasta do sistema e conferido pelo SHA-256.
- **Origem dos binários**: PostgreSQL 16 (pacote zonky, Maven Central) e nginx com OpenSSL, PCRE2,
  zlib e libiconv (conda-forge, porque a nginx.org não publica binários de macOS), com SHA-256
  fixado em `scripts/darwin-payload.sh`. As licenças vão em `app/licenses`.

### Ficheiros

| Caminho | Conteúdo |
| --- | --- |
| `/Library/Bindnet/app` | programas e serviços; substituídos em cada atualização |
| `/Library/Bindnet/data` | senhas (`settings.env`), base de dados, certificados, ficheiros e registos (`logs`) |

`sudo bindnet-native uninstall` retira o serviço e mantém os dados; `--purge` apaga-os e à conta.

### Assinatura

Os instaladores não são assinados pela Apple nem notarizados: o Gatekeeper bloqueia a primeira
abertura de um ficheiro descarregado, e é preciso autorizá-lo em Definições › Privacidade e
segurança. O `kaxf` junta uma assinatura própria (`.sig`), que o macOS não reconhece.

### Não há no macOS

Hotspot, VPN, túneis Pangolin, `docker-host-config`, instalação da CA pelo painel, procura de
Bindnets na rede e aplicações integradas, como no Windows.
