# Publicar projetos em desenvolvimento

Um projeto a correr neste computador (Vite, Next.js, Django, um contentor…) ganha com um clique
um endereço HTTPS (`https://<nome>.<TLD local>`) e um código QR para o abrir no telefone. Usa o
nginx de borda ([edge-nginx-and-apps.md](edge-nginx-and-apps.md)), a CA local
([certificates.md](certificates.md)) e o DNS ([dns.md](dns.md)): não há um segundo sistema de sites.

## Quem faz o quê

- **Programa de computador** (`services/bindnet-desktop/internal/projects`): vê as portas em
  escuta (`/proc/net/tcp` no Linux, `GetExtendedTcpTable` no Windows), o processo e a pasta,
  confirma que respondem em HTTP e sugere um nome. De 5 em 5 segundos conta-o ao Bindnet.
- **Backend** (`services/bindnet-backend/internal/projects`): valida, guarda em `dev_projects`,
  emite o certificado e gera o site `bindnet-project-<nome>` (`nginx -t` antes de cada reload).
- **Janelas** (separador «Projetos» no Linux, no Windows e na web) e **painel**
  (Desenvolvimento → Projetos): publicar, código QR, copiar, abrir, fixar e parar.

API, toda com sessão do painel: `GET /api/projects`, `PUT /api/projects/computer` (só o programa),
`POST /api/projects` (`key`, `port`, `name`, `pinned`), `PATCH` e `DELETE /api/projects/{id}`.

## Como o nginx alcança 127.0.0.1

O nginx está num contentor e não alcança o que só atende em `127.0.0.1`. Pôr o projeto em
`0.0.0.0` resolvia, mas mostrava-o a toda a rede sem HTTPS nem regras. Em vez disso o programa
abre um **encaminhador** só no endereço da ponte do Bindnet (`10.91.0.1`), numa porta ao acaso:

- só aceita ligações vindas da rede dessa ponte, e corta as que estão abertas ao parar;
- só encaminha para portas que o próprio programa detetou como projeto; o Bindnet não escolhe o
  destino e por isso não consegue abrir, por exemplo, uma base de dados;
- passa bytes sem os ler: WebSocket e recarregamento automático (HMR) funcionam;
- segue a pasta do projeto e não só a porta. Outro projeto na mesma porta não herda o endereço,
  e o mesmo projeto noutra porta conserva-o.

Para provar que corre na mesma máquina, o programa escreve na ponte um segredo que o backend lê e
compara. O programa de outro computador recebe 409 e mostra «O Bindnet corre noutro computador».

## Cabeçalhos

O projeto recebe `Host: localhost:<porta>`: o Vite, o Next.js e o Django recusam nomes que não
conhecem, e assim não é preciso configurar nada. O nome verdadeiro vai em `X-Forwarded-Host` e
`X-Forwarded-Proto`. A `Origin` só é trocada quando é a do próprio endereço; a de outro site passa
intacta, para o projeto a recusar. O site responde 421 a qualquer nome que não seja o seu, porque
o nginx não tem `default_server` e o primeiro site apanharia os nomes desconhecidos.

## Quem pode abrir

- Só endereços privados (`allow` das redes locais, `deny all`); os outros recebem 403 com uma
  explicação. Nunca vai para a internet nem para os serviços expostos automaticamente na malha.
- Celulares emparelhados com serviços em «Tudo» veem-no na lista de serviços do app. Com uma lista
  escolhida, só se o nome for acrescentado.
- No telefone é preciso o Wi-Fi do Bindnet (ou o app ligado), para o nome resolver, e o
  certificado da CA instalado. Noutra rede local, sem o DNS do Bindnet, o nome não resolve.
- Quem o abre vê também o código-fonte que um servidor de desenvolvimento mostra. Isto inclui os
  convidados do hotspot que conheçam o nome.
- Limite: um cliente IPv6 chega ao nginx pelo `docker-proxy` com o endereço da ponte, e a regra
  não o distingue. É assim em todos os sites deste nginx; não encaminhe a 443 em IPv6 no router.

Não se mostram nem se publicam bases de dados, SSH, ecrã remoto, administração, depuração de
navegadores, portas abaixo de 1024 nem as do Bindnet. A lista está no programa
(`detect/sensitive.go`) e no backend (`rules/rules.go`), que a aplica mesmo a um pedido direto.

## Duração

- **Temporário por omissão**: 20 s sem o projeto passa a «parado» e a página diz isso (503, volta a
  tentar de 5 em 5 s). Ao fim de 3 min saem o site, o registo DNS e o certificado.
- **Fixado**: o endereço fica, com a página de parado, até alguém o parar.
- Parar, terminar a sessão ou fechar o programa fecha logo o encaminhador.
- O DNS pode ainda responder com o endereço deste computador, porque os nomes do TLD local
  resolvem todos para cá: não há site para o nome.

`dev_projects` não entra nas cópias de segurança: descreve o que corre nesta máquina agora.

## Limites

- No Windows a deteção foi só compilada. Publicar exige que a ponte `10.91.0.1` exista no próprio
  sistema; com o Docker Desktop não existe e a janela mostra que o Bindnet está noutro computador.
- No macOS não há deteção.
- Processos de outra pessoa ou de root não mostram a pasta, por isso não se sugerem; os
  contentores reconhecem-se pelo `docker ps`, se a pessoa o puder usar.
- Projetos que constroem endereços absolutos com `localhost` (em vez de usar `X-Forwarded-Host`)
  mostram ligações que não abrem no telefone. Os redirecionamentos são corrigidos.
