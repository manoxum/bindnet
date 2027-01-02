# Desbloquear um Windows a partir da projeção (desenho)

Estado (2027-01-02): **o dono escolheu o «Botão com PIN».** E o desenho **B, o orbe é o fecho**. Estão escritas, em
ramos do `bindnet-remote` e **desligadas**, a parte comum (`uac/src/lock`) e a de quem controla no Linux (`linux/ecra-seguro`:
`src/hub/uac/lock` e `src/screen/native/bolt`). A do Windows está em `homex/ecra-seguro`, que junta as duas e já tem por onde o autorizar: **falta o ensaio, e até lá nenhum computador o oferece.** Nada disto foi ensaiado com um Windows verdadeiro. Vem depois do UAC na projeção ([`uac-view.md`](uac-view.md)). Pela borda do ecrã o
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
- **3 tentativas por bloqueio e 6 falhas ao todo**, entre todos. Um desbloqueio, de perto ou de longe, repõe só as 3. As 6 acumulam-se e só
  se repõem com «Voltar a permitir» à frente do computador. Um PIN que abre não conta como falha, mas não apaga as de antes: pode ter sido a cara ou o dedo do dono.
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
| Adivinhar o PIN de longe | 3 por bloqueio e 6 ao todo, e só chaves autorizadas |
| Contar os algarismos pela hora da última tecla | o PIN vai todo num só `SendInput` |
| Escrever o PIN na janela errada | o bloqueio pergunta-se ao Windows (estado da sessão, nunca só por haver `LogonUI.exe`) várias vezes enquanto o ecrã acorda, e logo antes de escrever |
| Alguém sentado no próprio computador | ao primeiro sinal local depois de o PIN chegar, não se escreve, nem se carrega no Enter |

**Riscos que só o dono pode aceitar:** quem controlar o computador autorizado pode abrir este Windows de longe, se souber o PIN; e o Windows fica
desbloqueado à vista de quem estiver ao pé dele. Não se guarda nem se preenche o PIN por ninguém.

## Permissão

Própria e **desligada por omissão**; nem o acesso pela borda (`enable-full`) nem o do UAC na projeção a dão. Escolhe-se na mesma janela de
administrador e com o mesmo código do UAC, mas **nunca vem marcada** ([«Permissão no acordo»](uac-view.md#permissão-no-acordo)). Só na rede local. Acabar o acordo,
«Retirar» ou «Retirar o acesso» tiram-na.

**«Voltar a permitir»** (`bindnet-uac allow-pin`) aparece no acordo ao fim de 6 PIN errados. Pede a autorização de administrador e uma confirmação, esquece os
errados e não autoriza ninguém. O valor `Stopped`, em HKLM, é só para se mostrar; as contas ficam na subchave fechada.

## Por fases

Cada fase acaba com testes e revisão de segurança.

1. Parte pura: domínio, envelope, contadores e limite. **Escrita e revista uma vez;** os pontos da revisão estão fechados, por confirmar.
2. No ajudante, desligado. **Escrita; com um ecrã de bloqueio verdadeiro, ainda não se provou.** Um ajudante à parte (`bindnet-uac unlock`), só com
   a sessão bloqueada e alguém na lista `Unlock` de HKLM, atende em `bindnet-uac-unlock`. Se o relógio do
   Windows estiver por cima, está na secretária comum: primeiro tira-o da frente (Ctrl, Backspace e espaço, um de cada vez, até 3 s; se a janela
   em foco não for a do relógio, só o Ctrl, que num programa aberto por baixo não faz nada), a conferir sempre o bloqueio, que não há um UAC e que ninguém mexe. O PIN só se escreve na secretária segura. Acorda o campo com um Backspace, espera 1,5 s,
   escreve pela fila de cima do teclado e, 0,9 s depois, se ainda estiver bloqueado, carrega uma vez no Enter. Ao fim de 8 s sem abrir, não abriu.
   Se alguém mexeu no computador nos 10 s antes de o PIN chegar, não se tenta.
   O rato que o ajudante da borda moveu não é ninguém: di-lo ao do PIN por uma memória comum só do SYSTEM (`inject/moves.rs`). Um clique ou uma
   tecla pela borda contam. Limite: uma tecla de alguém cá, a menos de 32 ms de um desses movimentos, pode passar despercebida. **Falha conhecida, a fechar antes do `main`:** com o rato remoto sempre a mexer, não se vê quem esteja cá, e não só
   nesses 32 ms. Ao desbloquear, o serviço repõe as do bloqueio.
   Quem controla fala com ele por `UNLOCK_PIN` (83) e `UNLOCK_TOLD` (84). O agente do Windows confere que o outro projeta, pode controlar e está
   na rede local, e entrega por ordem. Resposta vazia é «não aceite». Com o PIN já entregue e o canal fechado não responde: não se sabe.
   **Ensaio de 2027-01-02:** com o relógio por cima não se escreveu nada, e nenhuma tentativa se gastou; foi o que levou a tirá-lo da frente.
   **A medir no ensaio:** que tecla tira o relógio, se o Backspace acorda o campo, se 1,5 s chegam, se o Enter faz falta, e um teclado que não seja o português.
   **Antes de chegar a utilizadores:** não escrever no campo da senha.
   **Limites conhecidos:** se o Windows estiver a pedir a senha em vez do PIN, os algarismos vão para lá e a tentativa gasta-se; e uma cara ou um dedo
   reconhecido nesses 8 s conta como se fosse o PIN a abrir.
3. Permissão, ligação inicial e «Voltar a permitir» no próprio computador. **Escrita**, por ensaiar.
4. Na janela da projeção: o orbe e o PIN. **Escrita no Linux;** no Windows, por fazer. Enquanto se escreve, nenhuma tecla segue para o outro
   computador; o PIN apaga-se ao enviar, ao cancelar e ao fim de um minuto parado.
5. Um só ensaio: desbloquear, errar o PIN, cortar a rede a meio, mexer no próprio computador, UAC por cima.

## Por decidir

- Voltar a bloquear quando a sessão remota cai sem ninguém ter mexido no próprio computador.
- O ecrã de início de sessão, depois de reiniciar: por confirmar com o dono. Este desenho não o cobre.

## Compatibilidade

Será uma capacidade nova no `HELLO`, só usada por quem a anuncia: um nó anterior fica com o aviso. Por isso `MIN_COMPATIBLE` não deverá mudar.
A parte pura não muda nada do que está instalado.
