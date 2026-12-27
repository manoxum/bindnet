# Retomar: latência, segurança e consumo

Ponto de partida para a próxima sessão. Ler primeiro [AGENTS.md](AGENTS.md) e depois este ficheiro; não é
preciso o histórico da conversa. Atualizar as secções «Estado» e «Próximos passos» no fim de cada sessão.

## Objetivo

Acesso entre computadores e telefone por ligação direta (P2P), sem depender do Pangolin, com pastas remotas
nativas, e estas metas em simultâneo. Uma meta só se dá por cumprida **com medição**.

| Meta | Limite |
|---|---|
| Ida e volta do controle por USB (p95) | < 0,5 ms |
| Hotspot (p95) | < 1 ms |
| Rede local e Bluetooth (p95) | < 15 ms |
| Internet direta (p95) | < 25 ms |
| Segurança | máxima em **todos** os canais, sem níveis mais leves |
| Memória de todos os serviços somados | ≤ 50 MB |
| Memória do app no telefone | ≤ 10 MB |
| Processador no pico | < 5 % |

## Regras do utilizador

- **Nunca** desligar nem alterar a Ethernet do computador, a rota por omissão, o DNS ou o NetworkManager.
- **Nunca** mudar animações nem design do app Android: aprovados pelo cliente. Poupar só no que não se vê.
- Commits só na autoria do git configurado, sem coautores nem menção a ferramentas de IA.
- Cada melhoria provada vai logo para o `main`, com push e instalação; o que piora volta atrás.
- Pode mudar-se de linguagem, biblioteca ou imagem se o ganho for medido. Criptografia só de bibliotecas auditadas.
- Trocar o PostgreSQL está autorizado (SQLite aceite se os números o justificarem), com cópia e volta atrás.
- Compilar e testar uma coisa de cada vez e com prioridade baixa: o computador está a ser usado.
- No telefone por adb: medir, ligar e desligar Wi-Fi e USB por momentos, sempre com reposição do estado.

## Estado

### Onde parámos (2026-12-27, 20 h)

- **O código está no `main`, mas a versão junta não foi instalada em nenhum computador.** O que corre no computador
  de desenvolvimento é a versão anterior, só com as melhorias de consumo. Nunca correu com dados reais.
- **Primeiro passo:** instalar nesse computador, antes dos outros: cópia da base (`pg_dump`), depois `migration`,
  `worker`, `backend` e `frontend`, um de cada vez e a vigiar (ver «Como trabalhar»), e por fim o programa. A migração só
  acrescenta tabelas e colunas. Não recriar o hotspot sem pedir.
- **App:** o APK que o painel oferece por QR (`services/bindnet-backend/mobileapp`) pode ser o antigo. Tem de ser feito do
  `main` do android, com a `libbindnet_p2p.so` do `main` do remote (`make phone-direct`, depois `release.sh`), e o
  backend reconstruído. Outra sessão ficou de juntar ecrãs novos do app e «tipo de conteúdo em cada canal»: ver o
  histórico do android e do remote antes de começar.
- Testes desta versão: app 346 passam; agente 213 passam e 1 falha (abaixo); backend, programa e worker passam; o
  painel compila; o programa compila em Linux, Windows e macOS.

### Instalado e no `main`

| Melhoria | Antes | Depois |
|---|---|---|
| Contentores, soma | 343 MB | ~157 MB (antes da última poupança do backend e do DNS) |
| dns-provider | 140 MB | 17 MB |
| backend | 89 MB | 15 a 24 MB |
| worker | 36 MB | 8 MB |
| PostgreSQL | `shared_buffers` de 128 MB | 32 MB, sem JIT |
| Redis | 2 MB | retirado (volume guardado) |
| Processos lançados para ler o estado | ~100/s | ~7/s |
| Nome da internet repetido no DNS | 168 ms | 0,15 ms, com DNS sobre TLS |
| Página inicial do painel, p95 | 5,2 ms | 4,3 ms |
| Pico do processador (uso leve) | 13,7 % | 3,2 % da máquina |

### No `main` para ensaio, por medir em aparelhos

- Serviços, ficheiros e pastas entre computadores por rede local, internet direta e gateway, por esta ordem,
  cifrados de ponta a ponta. O Pangolin deixa de os poder ler.
- Pastas remotas nativas: FUSE no Linux, WinFsp no Windows, NFSv3 no macOS, e a app Ficheiros no Android.
- Emparelhamento confirmado por código nos dois lados; QR de uso único.
- Canais do controle com gestos confirmados e repetidos, 802.11w opcional e VPN só ligada em uso.
- O revisor **não aprovou** nenhuma versão final; nenhum limite de latência está provado.

- Ecrãs do app redesenhados a pedido do utilizador, que aprovou o desenho. **Falta** ver no telefone o envio, Partilhar, Controlar e
  Avisos, e medir com a câmara no ar se a pré-visualização das Placas atrasa ou interrompe o vídeo.
- O APK do painel ainda não os tem: fazer o APK com a `libbindnet_p2p.so` do `main`, pô-lo no backend e recriar só esse serviço.

**Limites conhecidos**

- O app novo não abre serviços pelo gateway: falta o túnel cifrado (`wip/tunel-gateway`). O backend recusa em
  `internal/pairing/access/credential.go`; quando o túnel existir, retirar essa exceção para celulares.
- O teste `a_full_network_keeps_a_short_queue` (agente) falha: 8,8 ms de fila numa rede de 6 Mbit/s, limite 8 ms.
- `TestLooksLocal` (programa) bloqueia cerca de 1 em 16 vezes e deixa uma montagem presa.
- Um ficheiro vazio que já existia não recupera se o programa do dono recomeçar a meio da escrita.
- Não se cortam transferências já a decorrer na rede local quando se retira o acesso; as ligações abertas, sim.
- Android 8 e 9 sem TLS 1.3: a rede local falha.

### Guardado em ramos, fora do `main`

| Ramo | Repositórios | O que é | O que falta |
|---|---|---|---|
| `wip/rede` | remote | saída de um caminho morto em ~1 s, cortes de fluxo no nó mais pesado | `a_dead_way_is_left_in_about_a_second` bloqueia e `a_passing_error_does_not_end_batching` falha; correr com `timeout` |
| `wip/tunel-gateway` | android | túnel cifrado do app pelo gateway (`/sealed`) | `GatewaySealTest`: `internal_error` no TLS interior, causa por apurar |
| `wip/kxf-backup` | raiz, backend, migration | cópias de segurança entregues ao KaxaFirme | nunca compilado; painel por fazer; no KaxaFirme, tudo. Contrato em `docs/reports/kxf-backup.md` do ramo |
| `wip/base-embutida` | raiz, backend | SQLite no lugar do PostgreSQL, desligado por omissão | repetir tempos de escrita com carga baixa, passar os domínios para ficheiro, migrar área a área. Relatório em `docs/reports/2026-12-27-base-embutida.md` do ramo |
| `wip/janela-leve` | desktop | janela Python com menos ~9 MB | confirmar que o desenho e as animações não mudam |

Só neste computador, nos repositórios locais dos submódulos:

| Ramo | Repositórios | O que é | O que falta |
|---|---|---|---|
| `canais2` | remote, android | tipo de conteúdo que passa em cada canal, já sobre o `main` | acabar os testes do agente e compilar o app; depois documentar em `remote-control.md` |
| `cursores-final` e `refs/outra/cursores` | android, desktop, frontend, migration; backend e remote | vários cursores ao mesmo tempo | 15 conflitos no agente e 2 no backend, no caminho dos gestos e da imagem |

Estes ramos partiram de versões anteriores: juntar primeiro o `main` a cada um.

### Medições de latência (antes das correções; nenhuma depois)

| Meio | p50 | p95 | Mínimo |
|---|---|---|---|
| Hotspot com Bluetooth ligado | 1,3 ms | 34 ms | 0,6 ms |
| Hotspot sem Bluetooth | 1,3 ms | 11 a 14 ms | 0,6 ms |
| USB por adb | 1,2 a 3,2 ms | 3,7 a 6,7 ms | 0,55 ms |
| USB como rede (RNDIS) | 1,2 ms | 2,4 a 2,8 ms | 0,22 ms |
| Rede local por cabo | 0,5 a 2 ms | 0,65 ms até ao router | |
| Internet, até fora do país | 47 ms | | |

App Android aberto: 450 MB e 80 a 90 % de um núcleo; em segundo plano: 162 MB (96 MB nativos).

### O que se aprendeu

- **Hotspot:** o Bluetooth partilha o rádio e causa silêncios de ~35 ms. Sem ele restam silêncios de ~8 ms.
  Está em 2,4 GHz, canal 1, sem 802.11n nem WMM; 5 GHz está vedado pela regulação nesta placa (não contornar).
- **USB:** o adb não chega ao limite. O cabo consegue (0,22 ms); o que sobra é agendamento ou agregação no
  telefone. Candidato: acessório USB (AOA), sem rede nem rotas. Ligar a rede USB cria uma segunda rota por
  omissão: o Bindnet tem de o impedir.
- **DNS:** o acesso à internet reescreve as respostas UDP com validade zero; só por TLS se podem guardar.
- **Contentores não partilham ficheiros por omissão.** O worker lia um `runner.pid` que só existe no contentor do
  hotspot, dava-o como parado e o backend religava-o em ciclo. Confirmar sempre volumes e sockets no compose.
- **25 ms pela internet** é impossível com o par fora do país: só a distância custa ~47 ms.

## Próximos passos

1. **Ensaio com vários computadores**, na rede local e por internet, com o guião
   `docs/reports/2026-12-27-p2p-testes.md`. Corrigir primeiro o que falhar aí.
2. **Latência:** medir o p95 por meio com dois aparelhos, em repouso e com carga; terminar `wip/rede`; recriar o
   hotspot com 802.11n, WMM e só WPA2 (desliga quem estiver ligado: pedir antes); protótipo pequeno do AOA.
3. **Segurança:** terminar `wip/tunel-gateway`; nova passagem do revisor sobre tudo o que foi junto.
4. **Consumo:** terminar `wip/base-embutida` (poupa ~35 MB, estimado); três `newt` num só; um processo à parte no
   app para o segundo plano (estimado 20 a 35 MB; 10 MB não parece alcançável).
5. **Cópias pelo KaxaFirme:** terminar `wip/kxf-backup`. Push para o `main` do KaxaFirme e atualização local estão
   autorizados para isto, depois de testado; outra pessoa trabalha lá: juntar antes o que ela enviou.

**Decisões do utilizador por tomar**

- Subir `MIN_COMPATIBLE` (recomendado: obriga a atualizar todos os aparelhos).
- Apagar as chaves privadas antigas dos emparelhamentos ativos (irreversível).
- Recriar o hotspot com 802.11n.
- Licença do Bindnet face ao WinFsp.

## Como trabalhar

- **Outro computador:** `git pull --recurse-submodules`, `git submodule update --init --recursive` e
  `make install` (compila tudo; interrompe a rede por momentos). O app vem do QR do painel.
- **Instalar aqui:** um serviço de cada vez, com a imagem anterior etiquetada. Vigiar pelo menos 45 s: o DNS responde, o
  painel abre, o contentor do hotspot não recomeça e o registo do backend não diz «religado automaticamente».
  Se falhar, voltar à imagem anterior.
- **Antes de instalar:** ver se outra sessão está a instalar, juntar o `main` e conferir que nada se perde.
- **Não compilar em paralelo:** chegou-se a carga 34 e as medições ficaram falseadas.
- **Consumo:** `python3 scripts/resources/check.py` (reprova acima de 50 MB ou 5 %).
- **Latência:** só vale com o computador calmo (carga abaixo de 4). Medir antes e depois.
- **Não publicar** endereços MAC, nomes de redes, IP, senhas nem dados pessoais em código, testes ou documentos.
