# Ver e desbloquear um Windows dentro da projeção (desenho)

Estado (2027-01-02): **pedido pelo dono; desenho por rever, nada escrito.** Vem depois do UAC na projeção ([`uac-view.md`](uac-view.md)), de
que reutiliza a ligação inicial, a cifra e a conversa. Pela borda do ecrã o bloqueio já se controla (`uac-control.md`), e isso não muda.

## O que passa a ser possível

Quem projeta um Windows bloqueado vê o ecrã de bloqueio na própria janela, mexe nele com o rato e escreve o PIN ou a senha.

- **Fora:** o ecrã de entrada sem sessão iniciada (depois de reiniciar ou terminar sessão), o menu do Ctrl+Alt+Del, um UAC por cima, o celular e
  quem só vê. Nesses casos fica o aviso de hoje.

## Permissão

- **Própria, desligada por omissão**, separada da do UAC: «Ver e desbloquear este computador». Nem o acesso pela borda (`enable-full`) nem o do UAC
  na projeção a dão. Liga-se à frente desse Windows, com UAC e com o código escrito na janela elevada.
- **Liga-se no acordo**, com os outros itens e numa só confirmação no Windows (decisão 6 de `uac-view.md`). As mesmas três escolhas: «Não», «Só na rede local», «Também pela internet».
- Acabar o acordo ou «Retirar o acesso» retira-a.

## Como funciona

1. O serviço lança o ajudante `lock` como hoje. Havendo chaves autorizadas a ver o bloqueio, ele oferece também uma conversa cifrada.
2. O ajudante capta o monitor onde está o bloqueio e envia-o **cifrado até quem controla**: nem o agente do Windows nem o de um nó pelo meio o leem.
3. **O rato e as teclas vão dentro da mesma conversa cifrada.** Pela borda os gestos são assinados, mas não cifrados, e o agente pode lê-los. Aqui
   escreve-se um PIN de longe, talvez pela internet: o agente não o pode ver.
4. Antes e depois de captar, e antes de cada gesto: secretária segura, sessão bloqueada com certeza, `LogonUI.exe` verdadeiro em foco e nenhum
   pedido de UAC. Na dúvida não há imagem nem gesto.
5. Ao desbloquear, a conversa acaba, larga-se o que estiver premido e volta a projeção normal.

Diferenças para o UAC: a imagem é do ecrã inteiro e mexe-se (relógio, fundo), por isso um clique **não** se compara com a imagem vista. O que se
confere é o ecrã ser mesmo o do bloqueio. Não há «Responder» a armar, mas nos primeiros 200 ms nada se carrega.

## Ameaças

| Ameaça | Defesa |
| --- | --- |
| Ler o PIN no agente | teclas cifradas até ao ajudante; nunca se registam |
| Adivinhar o PIN pelo tamanho ou pela hora das mensagens | mensagens de tamanho fixo, a ritmo fixo nos dois sentidos enquanto a conversa dura |
| Mostrar um bloqueio falso para apanhar o PIN | só é «confirmado» o que o ajudante cifrou, com a palavra combinada; sem isso as teclas não saem de quem controla |
| Adivinhar o PIN à força, de longe | o travão do próprio Windows; e o ajudante só serve chaves autorizadas |
| Escrever o PIN na janela errada quando o Windows desbloqueia | as teclas só contam no bloqueio; o resto deita-se fora |
| Alguém sentado no próprio computador | vê o que se passa; mexendo lá, as teclas de longe param até quem controla voltar a clicar na imagem |

**Riscos que só o dono pode aceitar:** quem controlar o computador autorizado pode abrir este Windows de longe, se souber o PIN; e o Windows fica
desbloqueado à vista de quem estiver ao pé dele. Não se guarda nem se preenche o PIN por ninguém.

## Por fases

Cada fase acaba com testes e revisão de segurança.

0. Saber se o GDI capta o ecrã de bloqueio, quanto demora e quanto gasta. Exige a pessoa presente: junta-se ao ensaio do UAC, sem sessão à parte.
1. Na parte pura de `bindnet-uac`: mensagens do bloqueio (domínio próprio), ritmo fixo e testes.
2. No ajudante: captar, conferir e injetar, desligado.
3. Permissão, ligação inicial e escolha no acordo.
4. Na janela da projeção: imagem, rato e teclado.
5. Um só ensaio: desbloquear, errar o PIN, bloquear outra vez, cortar a rede a meio, UAC por cima.

## Por decidir na revisão

- Se a mesma conversa do UAC serve com outro domínio, ou se é preciso um canal próprio.
- Se o ecrã inteiro a ritmo fixo cabe numa ligação lenta. Alternativa: captar só a zona do PIN, e o resto parado.
- Se «Também pela internet» deve existir já na primeira versão.

## Compatibilidade

Será uma capacidade nova no `HELLO`, só usada por quem a anuncia: um nó anterior fica com o aviso. Por isso `MIN_COMPATIBLE` não deverá mudar.
