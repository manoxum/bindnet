# Desbloquear um Windows a partir da projeção (desenho)

Estado (2027-01-02): **o dono escolheu o «Botão com PIN».** Está escrita só a parte comum e pura, num ramo próprio (`bindnet-remote`,
`financas/bloqueio-pin`, `uac/src/lock`): **nada a usa ainda.** Vem depois do UAC na projeção ([`uac-view.md`](uac-view.md)). Pela borda do ecrã o
bloqueio já se controla (`uac-control.md`), e isso não muda.

## O que passa a ser possível

Quem projeta um Windows bloqueado vê um aviso com o botão «Desbloquear», escreve o PIN num campo do **seu** computador e o outro abre.

- **Fora, por escolha:** ver a imagem do ecrã bloqueado e mexer nele com o rato.
- **Fora:** senhas (só PIN de algarismos), um UAC por cima, o celular e quem só vê. Nesses casos fica o aviso de hoje.
- O desenho do botão e do teclado do PIN espera pelas propostas em `docs/propose/designer` e pela escolha do dono.

## Como funciona

1. O Windows bloqueia-se. Ao pedir para desbloquear, o ajudante manda uma **oferta assinada**, com o número da tentativa.
2. Quem controla confere a identidade que fixou ao ligar. Só então cifra o PIN, **numa só mensagem de tamanho fixo**, até ao ajudante: nem o
   agente do Windows nem o de um nó pelo meio o leem, nem ficam a saber quantos algarismos tem.
3. O ajudante confere quem pediu, conta a tentativa, confirma que é mesmo o ecrã de bloqueio, acorda-o e escreve o PIN.
4. Responde só «desbloqueado» ou «não», também cifrado e sempre do mesmo tamanho. Sem resposta em 20 s, diz-se que não se sabe.

## Regras da parte já escrita

- Canal, domínio de assinatura, chaves e marcas próprios: uma autorização de ver um UAC ou de controlar pela borda não serve aqui.
- Chaves novas em cada tentativa. Uma oferta dura **10 s** e serve um só PIN: guardado pelo agente, não desbloqueia mais tarde.
- **3 tentativas por bloqueio**, entre todos. Contam antes de se escrever o PIN. Guarda-as o serviço: relançar o ajudante não dá mais.
- Um pedido mexido, repetido ou de quem não está autorizado não gasta tentativas; ao fim de 16 maus a oferta acaba.
- O PIN vive num só sítio da memória, apaga-se ao largar e não tem forma de ir para um registo.

## Ameaças

| Ameaça | Defesa |
| --- | --- |
| Ler o PIN no agente, ou saber-lhe o tamanho | cifrado até ao ajudante, numa mensagem de tamanho fixo |
| Guardar o PIN e usá-lo depois | oferta de 10 s, de um só uso, com chaves novas |
| Ajudante falso a pedir o PIN | só se cifra para a identidade fixada ao ligar |
| Campo de PIN falso desenhado na projeção | o campo é da janela de quem controla, nunca da imagem; por resolver no desenho do ecrã |
| Adivinhar o PIN de longe | 3 por bloqueio, abaixo do travão do Windows, e só chaves autorizadas |
| Escrever o PIN na janela errada | por fazer no ajudante: conferir o bloqueio antes de cada tecla |
| Alguém sentado no próprio computador | por fazer no ajudante: ao primeiro sinal local, parar |

**Riscos que só o dono pode aceitar:** quem controlar o computador autorizado pode abrir este Windows de longe, se souber o PIN; e o Windows fica
desbloqueado à vista de quem estiver ao pé dele. Não se guarda nem se preenche o PIN por ninguém.

## Permissão

Própria e **desligada por omissão**; nem o acesso pela borda (`enable-full`) nem o do UAC na projeção a dão. Primeiro **só na rede local**. Acabar
o acordo ou «Retirar o acesso» retira-a. Onde e como se liga (decisões 5 e 6 de `uac-view.md`) está **por confirmar com o dono**.

## Por fases

Cada fase acaba com testes e revisão de segurança.

1. Parte pura: domínio, envelope, contadores e limite. **Escrita, por rever.**
2. No ajudante, desligado: conferir o bloqueio, acordar o ecrã, escrever e saber se abriu. A medir: quanto tempo o campo demora a ficar pronto.
3. Permissão e ligação inicial.
4. Na janela da projeção: botão e teclado do PIN, depois de o dono escolher o desenho.
5. Um só ensaio: desbloquear, errar o PIN, cortar a rede a meio, mexer no próprio computador, UAC por cima.

## Por decidir

- Voltar a bloquear quando a sessão remota cai sem ninguém ter mexido no próprio computador.
- O ecrã de início de sessão, depois de reiniciar: por confirmar com o dono. Este desenho não o cobre.

## Compatibilidade

Será uma capacidade nova no `HELLO`, só usada por quem a anuncia: um nó anterior fica com o aviso. Por isso `MIN_COMPATIBLE` não deverá mudar.
A parte pura não muda nada do que está instalado.
