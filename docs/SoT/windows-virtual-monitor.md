# Monitor extra num Windows (desenho, por implementar)

Objetivo: um Windows poder ser o computador principal de um monitor extra, como o
Linux (ver `remote-control.md`, «Monitor extra»). Hoje recusa
(`services/bindnet-remote/src/input/single.rs`).

## O que o Windows exige

O Windows só cria um monitor virtual através de um controlador **IddCx** (ecrã
indireto, UMDF). Instalá-lo pede administrador uma vez e uma assinatura aceite
pelo sistema. O agente corre sem administrador.

## Caminhos

| Caminho | A favor | Contra |
| --- | --- | --- |
| **Virtual Display Driver** (VirtualDrivers, MIT, pacote só do controlador ≈189 KB, assinatura SignPath segundo o projeto) | pronto; cria monitores sem administrador | o canal de comando é aberto a todos (ver abaixo) |
| Controlador nosso, a partir do exemplo da Microsoft | canal restrito e criar/retirar a sério | trabalho em C++ e assinatura em nosso nome (certificado e conta Microsoft, ou SignPath se aceitar) |

Visto na fonte do Virtual Display Driver (ramo principal, 2026-12-28):

- o canal `\\.\pipe\MTTVirtualDisplayPipe` tem a permissão `D:(A;;GA;;;WD)`:
  qualquer utilizador ou programa pode reconfigurar e reiniciar o controlador.
  Se é alcançável pela rede não foi verificado;
- a contagem 0 é lida como 1: por esse canal não se retira o último monitor;
- mudar a contagem reinicia o controlador (os monitores virtuais piscam);
- há relatos públicos de falhas com a versão 26.12.3. Por confirmar.

## Desenho no Bindnet (igual nos dois caminhos)

1. **Instalador** (já elevado): instala o controlador e cria o dispositivo; a
   desinstalação retira-o. Só com escolha explícita da pessoa.
2. **Agente**, `input/windows/extension.rs` no lugar de `single.rs`:
   - `open`: pede um monitor ao controlador e identifica o ecrã novo;
   - `source`: põe a resolução pedida e capta-o com `d3d11screencapturesrc`
     apontado a esse monitor;
   - `place`: coloca-o do lado da célula da grelha;
   - ao acabar a sessão: retira-o do ambiente de trabalho.
3. **Painel**: enquanto não houver controlador, o Windows diz que falta, em vez
   de mostrar a sessão como «pronto a projetar».

Sem protocolo novo entre nós: o outro lado continua a receber a mesma imagem.
`MIN_COMPATIBLE` não muda.

## Requisitos e provas antes de dar por feito

- GStreamer MSVC 64 bits no Windows (a captura usa-o, como já hoje).
- Medir o atraso por canal, mediana e p95, contra os limites do projeto.
- Memória e processador do controlador e do agente dentro dos limites.
- Encerrar a sessão não deixa monitor nem janelas perdidas.

## Decisão pendente

1. Protótipo com o Virtual Display Driver para provar a cadeia toda.
2. Depois decidir se o produto o leva ou se se escreve um controlador nosso. Pelo
   critério de segurança do projeto, não o distribuir com o canal aberto.
