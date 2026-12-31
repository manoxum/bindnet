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

## NAT em cadeia

Dois NAT seguidos (um computador atrás do hotspot de outro, este atrás do router) resultam se **ambos** mantiverem a
mesma porta de fora para todos os destinos; o de fora decide o que o STUN vê. O que impede o furo:

- um NAT que dê outra porta a cada destino (simétrico, CGNAT móvel) contra um NAT que filtre por porta;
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
- NAT simétrico (dados móveis) contra NAT restrito, ou rede sem UDP: não liga, como no «Endereço P2P».

## Por fazer

Reencontrar pela DHT um par já emparelhado cujo endereço mudou. O telefone não usa isto.

## Ensaios

`pairing/dht` (vários nós falsos em memória) e `pairing/meet/byid` (os mesmos, com o punch sobre a internet falsa
de `punch/punchtest`). Sem rede real.
