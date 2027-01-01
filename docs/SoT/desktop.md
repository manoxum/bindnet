# Programa de computador (bandeja)

`services/bindnet-desktop` (`cmd/bindnet-desktop`) é um programa Go para Linux, Windows e
macOS: um ícone na bandeja e uma janela pequena para o que se faz depressa. O
painel web continua a ser o sítio de toda a administração.

## O que faz

- **Pedidos**: mostra, aceita e rejeita pedidos de emparelhamento, SSH e VPN, com
  aviso do sistema quando chega um novo.
- **Ficheiros**: envia para outro computador, um celular ou por link, e recebe
  para `Downloads/Bindnet`. Também entrega na área de transferência do destino e copia
  o que chega para aqui, com «Copiar» no aviso ([lan-tools.md](lan-tools.md)). Em cada ficheiro
  guardado no Bindnet escolhe-se por onde se chega a ele: rede local, link público (Pangolin) ou nós
  emparelhados.
- **Serviço**: inicia, reinicia e para o Bindnet deste computador. Parar e
  reiniciar pedem confirmação, porque cortam a rede do hotspot e o DNS.
- **Controle remoto**: lança o agente que partilha rato, teclado e ecrã com os
  outros nós ([remote-control.md](remote-control.md)). Os ficheiros para um nó com
  ligação direta seguem por ele.
- **Projetos**: encontra os projetos em desenvolvimento a correr aqui e publica-os com
  HTTPS e código QR ([projects.md](projects.md)).
- **Pastas**: mostra as pastas de outros nós como locais (Linux) e partilha as deste
  computador ([folders.md](folders.md)), ou dá-lhes um link para qualquer pessoa
  ([lan-tools.md](lan-tools.md)).
- Abrir ao iniciar sessão existe, mas está desligado por omissão.

## Regras

- Fala com o Bindnet só pela API do painel, com uma sessão normal. Não há rotas
  próprias nem acesso ao banco ou ao `.env`.
- A sessão fica no porta-chaves do sistema; a senha não é guardada.
- Se o Bindnet tiver o [segundo passo](admin-panel.md#segundo-passo-na-entrada) ligado, a
  janela mostra o campo do código (temporário ou de recuperação) depois da senha. As chaves
  de acesso só funcionam no navegador. Um programa anterior a isto mostra um aviso para
  atualizar e mantém a sessão que já tinha.
- A janela é uma página servida em `127.0.0.1`, numa porta ao acaso: endereço de
  abertura de uso único, cookie `HttpOnly` e `Host` verificado.
- Em Docker, iniciar e parar usam `docker compose start|stop` no projeto
  `bindnet`: nunca recria contentores nem toca em volumes. Sem Docker
  ([native.md](native.md)) usa o systemd, que pede autorização de administrador.
- No Linux, ao abrir, vê se o Docker de que o Bindnet deste computador depende está parado e
  inicia-o; o sistema pede a autorização. Sem ela, a janela mostra «O Docker está parado» e o
  botão «Iniciar» volta a tentar. Os contentores que a pessoa parou ficam parados. No Windows
  não existe: a ideia é o Bindnet correr lá sem Docker.
- Só há uma instância; abrir outra vez mostra a que já existe.

## Janela

No Linux e no Windows a janela é nativa, sem motor web, e fala com a mesma API local:

- Linux: GTK 4 e libadwaita (`internal/window/native/linux`).
- Windows: WPF no .NET Framework 4.8, que vem com o sistema (`native-window/windows`,
  compilada em Docker por `kaxf bin build native-window`). Só foi experimentada em Wine, não num
  Windows real.

Sem ela, e no macOS, usa o motor web do sistema: WebView2 (Windows), WKWebView (macOS),
WebKitGTK (Linux, pacote `gir1.2-webkit-6.0`). Se faltar, abre um navegador Chromium em modo
de aplicação e, por fim, o navegador normal. No macOS não há ícone na bandeja: o
programa termina quando a janela fecha. O programa de macOS leva o agente de controle remoto
(macOS 13 ou posterior), ainda não experimentado num Mac real.

## Hotspot na janela nativa

Em **Definições**, no Linux e no Windows, com sessão iniciada: estado, ligar e desligar (com confirmação), nome da rede,
«Mostrar senha», mudar nome e senha e os dispositivos ligados. Usa as rotas `/api/hotspot/*` que o painel web já usa
(`internal/hotspot`); a senha só se pede quando a pessoa a quer ver ou mudar. Com o hotspot desligado, guardar não o
liga; por cabo, o nome e a senha mudam-se no router. A janela web local (macOS) não a tem.

## Instalar e gerar

- O agente (`services/bindnet-remote`) é compilado em Docker por `kaxf bin build desktop` (ou
  `remote-agent`), antes do programa. Sem ele o programa compila na mesma, mas sem controle remoto.
- `make deploy` e `kaxf bin install desktop --build --reinstall`: implantam o Bindnet em Docker neste computador e instalam o
  programa no menu do sistema. Gera o `.env.main` se não houver nenhum e nunca
  altera um existente.
- `kaxf bin installer desktop --build`: binários e instaladores assinados em `dist/`, pelo
  KaxaFirme (`kaxf.yml`, `bin.targets.desktop`).

## Controle remoto na bandeja

A aba **Ecrãs** da janela e o submenu **Controle remoto** do ícone usam a mesma API
do painel: ver o ecrã, ligar e desligar o controle, área de transferência, borda,
canais em uso, pedir e encerrar. A validade oferecida no pedido é mais curta que no
painel (1 h, 8 h ou enquanto durar o emparelhamento).

Se o programa fechar (por exemplo numa reinstalação), a janela antiga fecha-se ao fim
de 4 s: o programa novo atende noutra porta.

O menu do ícone só mexe numa linha quando ela muda (`internal/tray/row`) e, no Windows, nada muda enquanto estiver aberto: o que
chegar entretanto aparece ao fechá-lo. Antes, cada volta de 5 s refazia todas as linhas e o menu podia fechar-se sozinho. A
passagem das configurações do ícone para os painéis está por desenhar (proposta primeiro).

A aba **Som** projeta o som deste computador para outras saídas e outros nós (no Windows e no
macOS só para outros nós, numa cópia de tudo o que toca)
([remote-control.md](remote-control.md)).
Em uso, as sessões aparecem no topo dos **Ecrãs** com «Encerrar tudo»; por baixo da grelha, fechado, está o histórico.
Os textos saem de `internal/bindnet/history`, iguais nas três janelas; regras em [remote-control.md](remote-control.md).
