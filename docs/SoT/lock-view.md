# Desbloquear um Windows a partir da projeção (desenho)

Estado (2027-01-02): **o dono escolheu o «Botão com PIN».** E o desenho **B, o orbe é o fecho**. Estão escritas, em
ramos do `bindnet-remote` e **desligadas**, a parte comum (`uac/src/lock`) e a de quem controla no Linux (`linux/ecra-seguro`:
`src/hub/uac/lock` e `src/screen/native/bolt`). A do Windows está a ser escrita em `homex/ecra-seguro`. Nada disto foi ensaiado com um Windows verdadeiro. Vem depois do UAC na projeção ([`uac-view.md`](uac-view.md)). Pela borda do ecrã o
bloqueio já se controla (`uac-control.md`), e isso não muda.

## O que passa a ser possível

Quem projeta um Windows bloqueado vê um aviso com o botão «Desbloquear», escreve o PIN num campo do **seu** computador e o outro abre.

- **Fora, por escolha:** ver a imagem do ecrã bloqueado e mexer nele com o rato.
- **Fora:** senhas (só PIN de algarismos), um UAC por cima, o celular e quem só vê. Nesses casos fica o aviso de hoje.

## Como funciona

1. Ao carregar em «Desbloquear», quem controla pede uma **oferta assinada**, feita na hora, com as tentativas que restam. Confere a identidade
   que fixou ao ligar e só então mostra «confirmado», com a palavra combinada, e deixa escrever. Sem tentativas, é a oferta que o diz.
2. Ao enviar, pede outra oferta, confere-a e cifra o PIN, **numa só mensagem de tamanho fixo**, até ao ajudante: nem o
   agente do Windows nem o de um nó pelo meio o leem, nem ficam a saber quantos algarismos tem.
3. O ajudante confere quem pediu, conta a tentativa, confirma que é mesmo o ecrã de bloqueio, acorda-o e escreve o PIN.
4. Responde, cifrado e sempre do mesmo tamanho: **abriu**, **tentei e não abriu** ou **não tentei**. Sem resposta em 20 s, diz-se que não se sabe.

## Regras da parte já escrita

- Canal, domínio de assinatura, chaves e marcas próprios: uma autorização de ver um UAC ou de controlar pela borda não serve aqui.
- Chaves novas em cada tentativa. Uma oferta dura **10 s** e serve um só PIN: guardado pelo agente, não desbloqueia mais tarde.
- Cada oferta responde a um número ao acaso de quem a pediu, que vale 10 s e uma só vez: o agente não pode mostrar uma antiga como se fosse de agora.
- **3 tentativas por bloqueio e 6 falhas seguidas**, entre todos. Um desbloqueio normal repõe só as 3. As seguidas só
  se repõem quando um PIN de longe abre, ou com «Voltar a permitir» à frente do computador.
- **«Não tentei» devolve a tentativa**, só se o PIN nunca começou a ser escrito. A meio, na dúvida, ou se a devolução não se gravar, fica gasta.
  Quem controla pede outra oferta para mostrar quantas restam.
- O serviço guarda-as em HKLM **antes** de se escrever o PIN. Ilegíveis valem por esgotadas; sem as conseguir gravar, não se escreve (fase 2).
- Um pedido mexido, repetido ou de quem não está autorizado não gasta tentativas; ao fim de 16 maus a oferta acaba.
- O PIN vive num só sítio da memória, apaga-se ao largar e não tem forma de ir para um registo.

## Ameaças

| Ameaça | Defesa |
| --- | --- |
| Ler o PIN no agente, ou saber-lhe o tamanho | cifrado até ao ajudante, numa mensagem de tamanho fixo |
| Guardar o PIN e usá-lo depois | oferta de 10 s, de um só uso, com chaves novas |
| Ajudante falso a pedir o PIN | só se cifra para a identidade fixada ao ligar |
| Campo de PIN falso desenhado na projeção | o orbe e os pontos ficam na doca, que a imagem nunca ocupa, com a palavra combinada |
| Adivinhar o PIN de longe | 3 por bloqueio e 6 seguidas, e só chaves autorizadas |
| Contar os algarismos pela hora da última tecla | por fazer no ajudante: o PIN todo num só `SendInput` |
| Escrever o PIN na janela errada | por fazer no ajudante: conferir o bloqueio antes de cada tecla |
| Alguém sentado no próprio computador | por fazer no ajudante: ao primeiro sinal local, parar |

**Riscos que só o dono pode aceitar:** quem controlar o computador autorizado pode abrir este Windows de longe, se souber o PIN; e o Windows fica
desbloqueado à vista de quem estiver ao pé dele. Não se guarda nem se preenche o PIN por ninguém.

## Permissão

Própria e **desligada por omissão**; nem o acesso pela borda (`enable-full`) nem o do UAC na projeção a dão. Primeiro **só na rede local**. Acabar
o acordo ou «Retirar o acesso» retira-a. Onde e como se liga (decisões 5 e 6 de `uac-view.md`) está **por confirmar com o dono**.

## Por fases

Cada fase acaba com testes e revisão de segurança.

1. Parte pura: domínio, envelope, contadores e limite. **Escrita e revista uma vez;** os pontos da revisão estão fechados, por confirmar.
2. No ajudante, desligado: conferir o bloqueio, acordar o ecrã, escrever e saber se abriu. Escreve-se pela fila de
   cima do teclado, fora do caminho dos gestos, e apaga-se o vetor. Repor as tentativas só com a sessão desbloqueada com certeza.
   Guardar uma só oferta aberta, ou poucas, ganhando a mais recente; e não a deixar atrás do vídeo na fila. A medir: quanto
   tempo o campo demora a ficar pronto.
3. Permissão, ligação inicial e «Voltar a permitir» no próprio computador.
4. Na janela da projeção: o orbe e o PIN. **Escrita no Linux;** no Windows, por fazer. Enquanto se escreve, nenhuma tecla segue para o outro
   computador; o PIN apaga-se ao enviar, ao cancelar e ao fim de um minuto parado.
5. Um só ensaio: desbloquear, errar o PIN, cortar a rede a meio, mexer no próprio computador, UAC por cima.

## Por decidir

- Voltar a bloquear quando a sessão remota cai sem ninguém ter mexido no próprio computador.
- O ecrã de início de sessão, depois de reiniciar: por confirmar com o dono. Este desenho não o cobre.

## Compatibilidade

Será uma capacidade nova no `HELLO`, só usada por quem a anuncia: um nó anterior fica com o aviso. Por isso `MIN_COMPATIBLE` não deverá mudar.
A parte pura não muda nada do que está instalado.
