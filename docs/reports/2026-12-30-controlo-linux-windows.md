# Controlo Linux → Windows perdido (30/12, 09:20:48–09:21:24) — só leitura

## Conclusão
- O código **não sustenta a hipótese a)** (presença no Windows) para este sintoma.
- Sustenta melhor **b) no sentido largo**: o agente deixou de poder usar o nó (caíram os canais ou o nó saiu/entrou
  pela configuração). Que tenha sido a internet direta não se prova: fechar um canal não deixa registo.
- Caminhos relativos a `services/bindnet-remote/src`.

## Porque não é a)
- `GetLastInputInfo` (`input/windows/mod.rs:36-39`) conta de facto input alheio (AnyDesk incluído); `input/presence.rs`
  só desconta o que o próprio agente injeta. É um risco real, mas deixa outra assinatura:
  Windows `person_here` (`hub/crowd/mod.rs:138`) → `send_home` (`hub/crowd/owner.rs:32`) → `SENT_HOME` → Linux
  (`hub/guest.rs:20`) → `yield_to` (`hub/pilot/mod.rs:107-114`) → `release(None)`.
- Ou seja: larga **sem posição** e **não retira bordas** (nem no Windows, onde só faz `suspend`).

## O que larga na posição de saída e retira as bordas
- `release(Some(from))` sai de `forget` (`hub/pilot/mod.rs:117-122`) ou de `come_home(_, None)`
  (`hub/pilot/mod.rs:71`, `travel.rs:144`; também o atalho de fuga e `abort`, que sozinhos não retiram bordas).
- Canais todos caídos: `closed` (`hub/links.rs:70`) → `drop_out` (`hub/resume.rs:15`) → `lose` (`links.rs:78-84`)
  → `pilot.forget` (larga) → `arrange` → `borders` vazias (`hub/pilot/targets.rs:65`, `mod.rs:76`). Encaixa nos 4 ms.
- Nos dois lados: cada agente perde o mesmo canal e faz o mesmo. `reachable` exige canal de controlo e `accepts`
  (`hub/peer.rs`), e `lose` apaga o `HELLO`; só voltam as bordas com canal novo e `HELLO` novo.
- Os canais fecham **em silêncio**: `link/channel/serve.rs:17` sai do ciclo com erro ou prazo (10 s entre computadores,
  `link/health/rhythm.rs:14`) sem escrever nada; idem escrita, ping e `close()`. «Sem erros» não exclui queda.
- 1,2 s após entrar é curto para o prazo de silêncio: aponta mais para fecho ativo ou erro de leitura/escrita (ou
  reinício do outro agente) do que para silêncio. Se o canal já estava calado antes da entrada, o prazo volta a caber.

## Alternativas com o mesmo efeito, ainda não excluídas
- Configuração: chave diferente (acordo renovado) ou nó ausente → `hub/mod.rs:130-134` faz `lose` e remove o par, sem
  registo. Os dois backends mudam em alturas diferentes, o que explicaria ~35 s sem voltar. Sem prova de que mudou.
- `gate` no `HELLO` (PIN ao retomar) ou `accepts=false`: retiram bordas só **num** lado; não explicam os dois.

## Registos a acrescentar (sem endereços, chaves nem teclas; com hora)
1. `link/channel/serve.rs:14-36`: ao sair, `canal <nó> <meio> fechado: <leitura: erro|prazo | escrita | ping | pedido>,
   calado há X ms, aberto há Y s`. É o que separa b) do resto (pôr o nó/meio no `Link` ou registar em `hub/links.rs`).
2. `hub/links.rs:70,78`: `sem canais com <nó>` e `nó largado: <motivo>`.
3. `hub/mod.rs:130`: `configuração retirou <nó>: ausente | chave mudou` (nunca a chave).
4. `hub/pilot/mod.rs:117,132` e `travel.rs:144`: `rato volta: <motivo>` (forget, inalcançável, atalho, abort, cedido,
   sistema), com a posição ou «sem posição».
5. `hub/pilot/mod.rs:71`: porque é inalcançável (desligado, gate, accepts=false, sem canal de controlo, monitor).
6. `hub/crowd/owner.rs:32` e `hub/guest.rs:20`: `mandado para casa por atividade local, X ms após o nosso gesto` /
   `o nó mandou o ponteiro para casa` (testa a) noutras ocorrências).
7. Nos dois PCs: juntar os `agent.log` da mesma janela e confirmar relógios; procurar `arranque:` (reinício) e
   `internet direta: não abriu`.

## Como reproduzir sem adivinhar
- Com os registos: passar ao Windows repetidamente, uma série com o AnyDesk ativo e outra sem, e outra só na rede local
  (internet direta desligada). A linha 1 diz o motivo na primeira repetição.
