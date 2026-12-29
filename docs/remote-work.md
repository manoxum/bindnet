# Trabalhar noutro computador: dois Claude e o AnyDesk

Estratégia acordada com o utilizador em 2026-12-29. Vale para qualquer sessão que precise de fazer algo noutro
computador dele (por exemplo o Windows onde se ensaia o Bindnet). Não é preciso voltar a pedir que a explique.

## Os três papéis

| Quem | O que faz |
|---|---|
| **Coordenador** (a sessão neste Linux) | Planeia, envia os pedidos, analisa as respostas, escreve o código aqui |
| **Claude remoto** (a sessão no outro computador; Haiku, esforço médio) | Executa tudo lá: comandos, instalações, registos, medições, ensaios |
| **Utilizador** | Aprova os pedidos de permissão, escreve senhas e faz os gestos físicos |

O coordenador **não corre comandos no outro computador**, nem com um terminal aberto pelo AnyDesk. Manda o remoto
fazer.

## Canais

1. **Remote Control** (o canal de trabalho): ligado nas duas sessões, as ordens e as respostas vão diretamente entre
   os dois Claude.
2. **AnyDesk** (só exceção): para o primeiro contacto, para o que o remoto não conseguir iniciar e para cliques de
   confirmação, como o pedido de administrador do Windows (UAC) de uma instalação que o utilizador pediu.

## Ligar (uma vez por sessão de trabalho)

1. `ListAgents`: se a sessão remota já aparece como «Remote Control» e ligada, saltar para o passo 6.
2. Se o Remote Control estiver desligado neste computador, pedir ao utilizador que o ligue (interruptor «Remote
   Control», na coluna à direita da conversa). A aplicação não o deixa ligar sem o utilizador à frente.
3. Se não houver sessão remota: `GDK_BACKEND=x11 nohup anydesk >/dev/null 2>&1 &`. O ID está em
   `scripts/anydesk/remotos.local` (linhas `nome=ID`, ignorado pelo git: nunca o copiar para o repositório). Se o
   ficheiro não existir, pedir o ID ao utilizador e criá-lo.
4. Abrir lá o Claude, na pasta do projeto, com Haiku e esforço médio, e enviar a primeira mensagem.
5. Ligar o Remote Control dessa sessão (ou pedir ao utilizador que o ligue).
6. `SendMessage` ao nome que o `ListAgents` mostra.

## Como falar com o remoto

- Apresentar-se sempre como o Claude coordenador, **nunca como o utilizador**.
- Cada pedido diz o objetivo, o que pode e não pode alterar, o que reportar (comando, resultado, linhas do registo)
  e que avise quando ficar à espera de alguma coisa.
- A primeira linha da mensagem diz do que trata.
- O envio não confirma a leitura. Sem resposta, pedir ao utilizador que veja se a sessão de lá está à espera de
  aceitar a mensagem. Não ficar a perguntar em ciclo.
- Ficheiros trocam-se pela pasta partilhada do Bindnet entre os dois computadores.

## Permissões

- O coordenador **nunca** aprova pedidos de permissão do Claude, nem pelo AnyDesk, e nunca escreve senhas.
- Quando o remoto ficar parado num pedido, o coordenador mostra aqui ao utilizador o que pede e porquê. O
  utilizador aprova abrindo a sessão remota na barra lateral desta aplicação, em claude.ai/code ou no telemóvel.
- Um «sim» escrito ao coordenador e reencaminhado não conta como permissão para o remoto.

## AnyDesk: o que se aprendeu

Guião: `python3 scripts/anydesk/control.py shot /caminho/ecra.png` e `click`, `dclick`, `key`, `text`.

- A licença gratuita fecha a ligação ao fim de poucos minutos. Para religar: `anydesk <ID>`, que abre uma janela
  nova; indicar essa janela ao guião com `RD_WIN=0x…`.
- O guião assume a janela maximizada. Se os cliques não entrarem, maximizá-la; nalguns casos só entram na janela
  filha (a do vídeo).
- As capturas podem falhar e deixar o ficheiro antigo: apagar antes e confirmar que é novo.
- No Windows em português: `Ctrl+A` no Bloco de Notas abre um ficheiro (selecionar tudo é `Ctrl+T`), e as chavetas
  chegam trocadas.
- A área de transferência não passou do Windows para aqui: não contar com ela.
- Antes de escrever, olhar para o ecrã: o utilizador pode estar a usar o computador.
- No fim, fechar só a janela do AnyDesk que se abriu (nunca o serviço nem o ícone da bandeja).
