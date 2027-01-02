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
  compilada por `kaxf bin build native-window`).

Sem ela, e no macOS, usa o motor web do sistema: WebView2 (Windows), WKWebView (macOS),
WebKitGTK (Linux, pacote `gir1.2-webkit-6.0`). Se faltar, abre um navegador Chromium em modo
de aplicação e, por fim, o navegador normal. No macOS não há ícone na bandeja: o
programa termina quando a janela fecha. O programa de macOS leva o agente de controle remoto
(macOS 13 ou posterior), ainda não experimentado num Mac real.

## Modos da janela nativa

O programa guarda o modo escolhido (`look` no estado, ação `look` na API local); a janela só o mostra. Em todos, o orbe diz o
estado e pára ou inicia o Bindnet.

| Modo | Onde aparece | O que mostra |
| --- | --- | --- |
| **Rápido** | junto ao relógio, sem moldura, sempre à frente | pedidos, som, enviar, colar lá, não incomodar, ficheiros a chegar e nós |
| **Compacto** | janela pequena, menu em baixo | Nós, Ficheiros, Este computador (Geral, Som, Permissões) |
| **Completo** | janela larga, menu e orbe ao lado | Nós, Ecrãs, Ficheiros, Som, Permissões, Este computador |

- O rápido fecha-se com Escape, ou ao passar para outro programa; um diálogo dele não o fecha. Um envio a meio acaba primeiro.
- No GNOME é a extensão que encosta o rápido ao canto de baixo à direita: no Wayland um programa não escolhe o próprio sítio. Reconhece-o pela
  classe e pelo título da janela («Bindnet (rápido)»). Arrastado, fica onde o puserem até mudar de modo.
- Se a sessão do Linux acabar e o programa continuar (serviços da pessoa sempre ativos), espera pela sessão seguinte e recomeça nela, só com o ícone.
  Antes acaba as transferências a correr (uma parada há um minuto não conta) e espera que o agente antigo termine.
- Se o GNOME parar a partilha, retirar a autorização ou a pergunta for recusada, nada volta sozinho, porque foi escolha de alguém. Em **Ecrãs**,
  **Retomar** (ação `service` `remote-retry`) volta a abrir a partilha, sem mexer nos acordos. Com a autorização retirada, o sistema volta a perguntar.
- Mudar de modo mantém o assunto e o nó abertos. Do rápido, o que precisa de mais espaço abre no último modo grande usado.
- Um nó abre uma página com tudo o que é dele: ações, sessões, permissões, canais, lugar e, num telefone, câmara, micro e avisos.
  O topo mostra-o ao centro, com o anterior e o seguinte aos lados; carregar no do centro abre a lista de todos. Alt+← e Alt+→ fazem o
  mesmo, e fica-se na mesma parte da página (`topics/around/` no Linux, `pages/nodes/NodeWheel.cs` no Windows).
- Carregar num ficheiro, pasta ou pen abre-o; **Abrir pasta** está à vista ao lado. Um executável nunca se abre daqui: mostra-se a pasta.
- «Como quero ver», em **Este computador**, escolhe o modo, o que o ícone abre e o «Não incomodar».

- **Permissões**, no completo: um quadro com o que cada nó pode fazer neste computador; carregar leva à página do nó.

No Windows e no Linux foi vista com dados de ensaio; falta o uso num dia normal. Por fazer: micro deste computador e escolha da
placa de som.

## Hotspot na janela nativa

Com sessão iniciada: estado, ligar e desligar (com confirmação), nome da rede,
«Mostrar senha», mudar nome e senha e os dispositivos ligados. Usa as rotas `/api/hotspot/*` que o painel web já usa
(`internal/hotspot`); a senha só se pede quando a pessoa a quer ver ou mudar. Com o hotspot desligado, guardar não o
liga; por cabo, o nome e a senha mudam-se no router. A janela web local (macOS) não a tem.

### Clientes do hotspot

No modo completo o hotspot tem página própria; no compacto é um separador de «Este computador»; no rápido é uma linha com o
interruptor, que leva aos clientes. Em cima: ligar e desligar, senha, mudar a rede e «Ligar um aparelho» (a rede e o código
QR dela; o aparelho é que entra). Por baixo, os clientes **ligados**, **ausentes** e **bloqueados**. Carregar num abre, no
mesmo sítio, o perfil, cortar ou repor a internet, o endereço, mudar o nome, dar mais 1 hora (perfis de tempo) e bloquear.
Desligar o hotspot, desligar um cliente, cortar a internet e bloquear pedem confirmação.

- Textos, ações e confirmações vêm feitos do programa (`GET /api/hotspot/view`), para as duas janelas dizerem o mesmo.
- Pedidos: `POST /api/hotspot/{disconnect,block,unblock,cut,restore,profile,rename,time}` com `{"mac", "profile"?, "name"?}`,
  sempre por rotas da API do painel. O código de ligação (`GET /api/hotspot/join`) leva a senha e só se pede a pedido.
- «Desligar» tira o aparelho do Wi-Fi **sem o bloquear** ([hotspot-control.md](hotspot-control.md#desligar-um-aparelho-sem-o-bloquear)).
  Por cabo e no Windows sem Docker não é possível, e nunca se troca por um bloqueio.

## Instalar e gerar

- O agente (`services/bindnet-remote`) é compilado em Docker por `kaxf bin build desktop` (ou
  `remote-agent`), antes do programa. Sem ele o programa compila na mesma, mas sem controle remoto.
- `make deploy` e `kaxf bin install desktop --build --reinstall`: implantam o Bindnet em Docker neste computador e instalam o
  programa no menu do sistema. Gera o `.env.main` se não houver nenhum e nunca
  altera um existente.
- `kaxf bin installer desktop --build`: binários e instaladores assinados em `dist/`, pelo
  KaxaFirme (`kaxf.yml`, `bin.targets.desktop`).

## Controle remoto na bandeja

A página **Ecrãs** da janela (dentro de «Nós» no modo compacto) e o submenu **Controle remoto** do ícone usam a mesma API
do painel: ver o ecrã, ligar e desligar o controle, área de transferência, borda,
canais em uso, pedir e encerrar. A validade oferecida no pedido é mais curta que no
painel (1 h, 8 h ou enquanto durar o emparelhamento).

Se o programa fechar (por exemplo numa reinstalação), a janela antiga fecha-se ao fim
de 4 s: o programa novo atende noutra porta.

O menu do ícone só mexe numa linha quando ela muda (`internal/tray/row`) e, no Windows, nada muda enquanto estiver aberto: o que
chegar entretanto aparece ao fechá-lo, e o menu só abre antes ou depois de uma mudança, nunca a meio. Antes, cada volta de 5 s refazia todas as linhas e o menu podia fechar-se sozinho. A
passagem das configurações do ícone para os painéis está por desenhar (proposta primeiro).

A aba **Som** projeta o som deste computador para outras saídas e outros nós (no Windows e no
macOS só para outros nós, numa cópia de tudo o que toca)
([remote-control.md](remote-control.md)).
Em uso, as sessões aparecem no topo dos **Ecrãs** com «Encerrar tudo»; por baixo da grelha, fechado, está o histórico.
Os textos saem de `internal/bindnet/history`, iguais nas três janelas; regras em [remote-control.md](remote-control.md).
