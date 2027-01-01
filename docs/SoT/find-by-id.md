# Encontrar pelo ID fora da rede local (DHT pública)

Dois Bindnets sem gateway, em redes diferentes, encontram-se escrevendo só o ID de 12 algarismos. Não há servidor
nosso: usa-se a DHT mainline do BitTorrent (BEP 5) como quadro de avisos, e o furo de NAT do «Endereço P2P»
([pairing.md](pairing.md)). Código: `pairing/dht`, `pairing/meet/byid`.

## Interruptor

- **Desligado por omissão.** Configurações → Internet direta → «Encontrar pelo ID pela internet», com a frase:
  «Quem souber o ID deste Bindnet passa a poder descobrir o seu IP público.» Também no diálogo «Pedir emparelhamento»
  e no programa de computador (Linux e Windows: Definições, junto do ID).
- **Pelo telefone** (ecrã do computador, «<Computador>: encontrar pelo ID»): só com a permissão própria desse celular,
  desligada por omissão, dada no painel web na página do nó (`GET`/`PUT /api/mesh/pairings/{id}/find-by-id`,
  tabela `mesh_mobile_find_by_id`). Rota assinada `/api/mesh/pairing/{id}/find-by-id`, **só pela ligação direta**;
  cada permissão e cada mudança ficam na auditoria. Muda o interruptor do computador: o telefone não passa a ser
  encontrado.
- Tem de estar ligado **nos dois**: quem procura também publica o seu IP. Exige «Internet direta» (STUN) ligada.
- Guardado em `panel_config.pairing_find_by_id`. Rotas (sessão): `GET /api/mesh/id` (`discoverable`) e
  `PUT /api/mesh/id`. Desligar fecha o socket da DHT; o que já foi publicado expira sozinho (até cerca de 30 min).

## Como funciona

Duas chaves por ID: **presença** `SHA1("bindnet-dht-v1:"+ID)` e **batidas** `SHA1("bindnet-dht-v1:knock:"+ID)`
(ID sem espaços).

1. Quem tem a opção ligada anuncia-se na própria chave de presença (de 10 em 10 min) e lê a chave de batidas
   (de 10 em 10 s).
2. Quem procura (o ID não apareceu na rede local) anuncia-se nas batidas do ID alvo e lê a presença.
3. Cada lado bate (`punch.Seek`) aos candidatos que leu; passando as batidas nos dois sentidos, abre-se o QUIC.
4. Apresentação em passos, abaixo. Depois segue o emparelhamento normal: pedido, **aceitação do outro lado** e
   código de 6 dígitos. A procura dura 5 minutos, como a do «Endereço P2P».

**Quem bate e quando.** Quem procura volta logo aos endereços que expiraram, primeiro os tentados há mais tempo;
quem é procurado volta a eles 20 s depois. Assim as duas janelas de furo sobrepõem-se mesmo com anúncios antigos na
chave (com 2 min de pausa nos dois lados podiam nunca coincidir).

## O que a DHT real faz (medido em 2026-12-31)

- **Nós que inventam.** Há nós que devolvem um IP novo ao acaso a cada pergunta, mesmo em chaves que ninguém usou (7 de
  16 numa medição, 10 de 14 noutra). Batia-se a esses endereços (46 em 7 minutos, todos com a mesma porta), os 8 lugares
  enchiam-se e o painel dizia «há endereços anunciados» sem o outro se ter anunciado. Agora só conta um endereço dito
  por dois computadores da DHT ou lido duas vezes (`dht.Sightings`).
- **Nós que aceitam e não guardam.** Dos 8 mais próximos que aceitavam um anúncio, muitas vezes nenhum o guardava: 3 de
  16 anúncios nunca se liam, e são precisos dois (presença e batidas). Agora anuncia-se aos 24 mais próximos e lê-se até
  aos 16 (`spread`, `closest`): 0 de 14 perdidos, 26 de 27 leituras certas, sempre em dois nós ou mais.

Ambos os lados têm de ter esta versão: um anúncio feito por uma antiga continua a poder perder-se.

## Onde parou (diário e painel)

O painel mostra o passo mais avançado: a publicar; o outro ainda não se anunciou; a tentar ligar; ninguém respondeu;
o outro sai pelo mesmo IP público (usar o IP local);
responde por outra porta (NAT simétrico); as mensagens só passam num sentido; apresentação recusada. No diário do
backend, as linhas «pelo ID:» dizem cada passo dos dois lados (porta vista pelo STUN, nós que aceitaram o anúncio,
candidatos, furo, apresentação), sem ID nem nomes e com o IP cortado a dois octetos. Para um encontro que não se dá,
leem-se os dois diários.

Este diário é o pormenor de uma procura; o resumo que os dois lados veem está em
[pairing.md](pairing.md#por-que-caminho-se-encontraram-pairingpath).

## NAT simétrico: a varredura de portas (2027-01-01)

**O que impedia o encontro.** Num NAT simétrico (CGNAT de operadora) a porta anunciada é a que o STUN viu, e as batidas
saem por outra. O NAT do outro lado, que filtra por porta, deita-as fora, e as dele vão para a porta errada: ninguém
recebe nada e cada furo expira. Visto no diário em 2027-01-01: 80 furos expirados para duas portas do mesmo bloco de 512,
com este lado a enviar pela porta certa. Até aqui os ensaios davam este caso como «não liga».

**Saber quem é estável.** Compara-se a porta de fora vista por dois destinos: `stun.cloudflare.com` e
`turn.cloudflare.com` (outro IP do mesmo fornecedor), com a porta 53 como recurso. Até 2027-01-01 o segundo destino era só
a porta 53, que há redes a deitar fora: o lado ficava «não sabido» e nunca varria. Enquanto não se vir estável, volta-se a
perguntar de 5 em 5 minutos.

**O que se faz** (`punch/sweep.go`). Ao fim de 4 s sem resposta, o lado de NAT **estável** (mesma porta em dois
servidores STUN) bate também às portas em redor da anunciada: as 64 seguintes, o resto do bloco de 512 e o bloco
seguinte. Cada batida abre o NAT deste lado para essa porta, e a do outro entra por uma delas. Quem responde de outra
porta passa a ser seguido nessa (`seeks`). Basta o lado estável ter esta versão.

- 16 batidas de 41 octetos por 250 ms (cerca de 3 KB/s), uma varredura de cada vez; três voltas e depois uma a cada 2 min.
- Limites por hora e por IP (`punch/laps`): 20 voltas se alguém está à espera, 12 (uma a cada 5 min) para um par que se
  perdeu de vista, 6 para quem **procura este nó** (uma por tentativa, 12 ao todo; quem a malha
  apresentou tem outras 12, que os endereços falsos da DHT não gastam). Quem está à espera passa à frente. Um
  endereço falso na DHT não serve para varrer terceiros sem fim, e um par desligado não tira a vez aos outros.
- Com o NAT do Linux e portas ao acaso num bloco de 512 (`punch/nat/run.sh`): ligou em 7,7 s.
- **Não resolve:** portas ao acaso em todas as 64 mil, nem dois NAT simétricos um contra o outro. Nesses só a malha,
  abaixo, ou um gateway.

## Pela malha: através de nós conhecidos (`meet/via`, `meet/byid/across.go`)

A procura D; B conhece C e C conhece D. Ao mesmo tempo que procura na DHT, A pergunta aos seus pares, e estes aos deles.
Quem tem o ID responde com o endereço por onde a internet o vê. O QUIC entre A e D segue logo **pelo
mesmo caminho da pergunta**, sem DHT nem UDP, enquanto os dois batem um ao outro para a direta.

- **Não se espera pela direta** (2027-01-01). Antes davam-se-lhe 20 s primeiro, e somados aos 6 s de confirmação do ID cada
  pedido levava 26 s. Medido em ensaio com os tempos verdadeiros, três vezes: 26,0 s antes, 6,0 s depois.
- Se a direta se fizer dentro desses 6 s, é ela a usada. Depois disso, os furos seguem até 1 minuto (`byid/linger.go`) e a
  direta entra como outra ligação: o pedido e o código não mudam de caminho, e só depois de ativo e provado ela substitui a
  da malha. A seguir ao emparelhamento continua a tentar-se como para qualquer par (`meet/again`).
- Quem só quer uma direta (`FindDirect`) usa a malha para trocar endereços e nunca para levar a ligação.
- Um alvo de versão anterior já esperava pela malha desde o início, por isso também é rápido; só deixa de bater mais cedo.
  Se for antigo quem procura, mantém-se a espera de 20 s.

- Rota assinada `GET /api/mesh/pairing/{id}/via` (`Upgrade: bindnet-via`), só por dentro do TLS dos dois nós. Um nó
  antigo não a conhece e recusa-a: procura-se pelos outros.
- **Só ajuda quem tem «Encontrar pelo ID» ligado**, tanto para responder como para levar.
- Até 3 ligações de distância (A–B–C–D); cada pergunta leva um número que impede voltas; 12 perguntas por minuto e por
  par, 4 ligações de outros ao mesmo tempo (2 por par).
- Se a resposta vier do próprio alvo, por um caminho que já se tem (gateway ou rede local), só se trocam os endereços:
  levar a ligação por aí só a tornava mais lenta.
- Quem está pelo meio só copia octetos cifrados: não fica com o emparelhamento nem com acesso a nada. Revogado um dos
  emparelhamentos do caminho, ou desligada a opção, a ligação acaba em até 5 s.
- O emparelhamento é o de sempre: aceitação do outro lado e código de 6 dígitos.
- Conta como **gateway** nas regras de meios (há alguém pelo meio), nunca como internet direta. Fica atrás de
  todos os caminhos próprios, gateway incluído, e continua-se a tentar a direta, que a substitui.

## Voltar a encontrar um par (`meet/again`)

Caída a ligação, bate-se 30 s ao último endereço; depois procura-se pelo ID (DHT e malha) durante 2 min, sem deixar de
bater devagar no endereço, até 10 min, e recomeça-se. Não precisa de ninguém, e não acaba enquanto o emparelhamento valer.

## NAT em cadeia

Dois NAT seguidos (um computador atrás do hotspot de outro, este atrás do router) resultam se **ambos** mantiverem a
mesma porta de fora para todos os destinos; o de fora decide o que o STUN vê. O que impede o furo:

- um NAT que dê outra porta a cada destino (simétrico, CGNAT móvel) contra um NAT que filtre por porta (ver a varredura, acima);
- o NAT do Linux quando a porta já está tomada ou quando as batidas do outro chegam **antes** de este lado mandar e
  são aceites pelo router (`INPUT` aberto na interface de fora): fica uma ligação no conntrack e a porta de saída
  muda. Com `INPUT` a descartar, não acontece;
- saídas por mais de um IP público (várias WAN, pool do CGNAT), que o diário denuncia como «a DHT vê outro IP»;
- uma rede que bloqueie UDP.

## Socket e porta anunciada

A DHT usa um **socket UDP próprio**, e anuncia com `implied_port=0` e a porta que o STUN mostra para o socket do
punch: os nós da DHT guardam o nosso IP com a porta já furada. Partilhar o socket seria pior: o quic-go lê como
QUIC qualquer pacote com o bit `0x40` no primeiro octeto, e o bencode começa por `d` (0x64); separá-los obrigava a
embrulhar o socket e a perder o envio em lote e o ECN do QUIC, que levam ecrã e som. Limite: num CGNAT que dê IPs
públicos diferentes a cada socket, a procura falha.

## Cliente próprio, sem dependência

`anacrolix/dht` (MPL 2.0) traz um nó completo e dezenas de módulos (torrent, btree, missinggo, log…). Aqui bastam
`find_node`, `get_peers` e `announce_peer` como **cliente só de leitura** (BEP 43, `ro=1`): não responde a
consultas, não guarda nada de outros, não entra em tabelas de ninguém. São poucas centenas de linhas e não há
superfície para reflexão ou armazenamento de terceiros. Arranque: `router.bittorrent.com:6881`,
`dht.transmissionbt.com:6881`, `router.utorrent.com:6881`.

## Apresentação

Quem procura abre o primeiro fio, seja qual for o lado que ligou:

| Passo | Envia | Conteúdo |
| --- | --- | --- |
| 1 | quem procura | só o ID pedido (nem nome nem fingerprint) |
| 2 | o alvo | fingerprint e versões, **sem nome**; só se o ID pedido for o seu |
| 3 | quem procura | confere `bindnetid.Of(fingerprint) == ID`; só então envia a sua identidade |
| 4 | o alvo | a sua identidade, com o nome |

Antes do passo 3 passar, quem procura não mostra nem envia nada. Depois do pedido, o fingerprint da resposta tem de
dar o mesmo ID, senão o pedido cancela-se. Se, nos 6 s a seguir à primeira resposta válida, outra trouxer um
**fingerprint diferente** com o mesmo ID, não se escolhe nenhum.

## Limites (qualquer um escreve na DHT)

- Candidato: IPv4 público, porta a partir de 1024, nunca o próprio endereço. Privados, loopback e multicast caem.
- No máximo 8 candidatos em furo ao mesmo tempo, 2 por IP, 20 novos por minuto; 8 ligações por emparelhar; o mesmo endereço não se repete em
  2 minutos. Escolhem-se por ordem ao acaso, para o enchimento da chave não tapar sempre os mesmos.
- Furo: uma batida de 41 octetos por segundo, 60 s de cada vez (repetido enquanto a procura durar). Um endereço falso publicado faz-nos enviar isso a
  terceiros: não há amplificação, e os tetos acima limitam o volume.
- Consultas: até 96 por procura na DHT (cerca de 60 na prática), 8 de cada vez; respostas até 4 KB, 16 nós e 50 valores; só conta a resposta
  com o número da transação e vinda do nó perguntado.

## O que isto **não** protege

- **O ID é público para quem o souber, e o IP também.** A chave é o hash de 40 bits: quem observa a DHT descobre o
  ID por força bruta em segundos, e com ele o IP de quem se anuncia ou procura. A opção ligada é uma publicação.
- **40 bits não identificam ninguém.** O fingerprint é um número ao acaso, sem chave privada que o prove: quem o
  já viu (rede local, antigo par, ou perguntando o ID) pode repeti-lo, e calcular outro que dê o mesmo ID custa
  cerca de 10¹² hashes, ao alcance de uma placa gráfica. O passo 3 só afasta enganos e curiosos preguiçosos.
- **Quem prova é o código de 6 dígitos**, comparado por duas pessoas. Um impostor mostra um pedido que o outro
  lado, verdadeiro, não tem: sem comparar o código, não há proteção.
- Quem souber o ID consegue o fingerprint e o nome deste Bindnet, e pode enviar pedidos de emparelhamento (que
  ficam por aceitar).
- Quem inunde as chaves pode impedir o encontro. Fica o gateway, o endereço P2P colado à mão ou a rede local.
- **A pergunta pela malha mostra a outros** o ID procurado e o IP público de quem procura: a todos os nós com a opção
  ligada até 3 ligações de distância.
- Antes de emparelhar, quem leva a ligação pode pôr-se no meio dela. Como na DHT, a defesa é comparar o código; depois,
  o TLS dos dois nós prova quem está do outro lado.
- Quem sai pelo mesmo IP público do procurado (CGNAT) pode responder às batidas em vez dele e receber o nome e o
  fingerprint deste nó; não consegue passar por um par.
- Dois NAT simétricos, ou uma rede sem UDP, sem nenhum nó em comum na malha: não liga. Precisa de um gateway.

## Por fazer

O telefone não usa isto. Confirmar a varredura entre duas redes reais.

## Ensaios

`pairing/dht` (vários nós falsos em memória) e `pairing/meet/byid/trials` (os mesmos, com o punch sobre a internet falsa
de `punch/punchtest`). Sem rede real. `behind/nat/mesh_db_test.go` faz quatro nós inteiros A–B–C–D, com A e D atrás de
NAT simétrico e sem DHT: emparelham-se pela malha em cerca de 8 s (precisa de `BINDNET_TEST_DATABASE_URL_A` a `_D`).
