# Ver e responder a um UAC dentro da projeção (desenho)

Estado (2027-01-01): **decidido pelo dono, por fases; as fases 1 (chaves e cifra) e 2 (captar, comparar e carregar, no ajudante) estão em `bindnet-uac`, desligadas: ainda não há maneira de as ligar, nem quem mostre a imagem.** O ensaio da fase 0 correu no Finanças (ver «Por fases»). Parte de `uac-control.md`, que continua a valer.

## O que passa a ser possível

Quem projeta um Windows, ou o tem em «Ver ecrã», vê o pedido de administrador na própria janela, com o nome do programa e do editor, e responde
«Sim» ou «Não» ali. Hoje só vê um aviso e responde no próprio computador.

- **Desligado por omissão.** Liga-se em cada Windows, à frente dele e com UAC, só para os computadores escolhidos,
  e o acordo diz por onde (ver «Permissão no acordo»).
- **Fora:** ecrã bloqueado, PIN e senhas, início de sessão, janelas de administrador dentro da projeção, celular e nós
  que só veem. Num UAC que peça senha não se escrevem letras; se ela já tiver sido escrita no próprio computador, um
  Enter daqui confirma-a.
- Sem esta autorização tudo fica como está: o aviso sobre a imagem.

Depois de aprovado, o programa pode abrir uma janela de administrador. Essa continua a só se controlar pela borda.

## Permissão no acordo

O dono escolheu o **desenho B, «Escolher na janela do Windows»** (2027-01-02). O mesmo código de 8 algarismos serve para duas coisas, cada uma com a
sua escolha, e **dá-se só na janela de administrador**:

| Escolha na janela | Como vem | O que o outro nó pode |
| --- | --- | --- |
| **Responder a pedidos de administrador (UAC)** | marcada | ver e responder; **só na rede local** ou **também pela internet** |
| **Desbloquear o ecrã com o PIN** ([`lock-view.md`](lock-view.md)) | desmarcada | escrever o PIN em quem projeta; sempre só na rede local |

- No acordo, em «O que ele faz aqui», vê-se o que está dado e **retira-se cada uma**. Não há lá como dar: quem chegasse ao painel ligava-o sem ninguém à frente.
- **O que vale é o que a janela gravou em HKLM:** as listas `View`, `Far` (também pela internet) e `Unlock`. Autorizar outra vez substitui as três para
  esse computador, e tira antes de dar. O agente lê-as duas vezes por segundo.
- **«Retirar» vale logo**, antes de o serviço o tirar de HKLM. Com o serviço parado o agente insiste de 3 em 3 segundos e diz que falta a confirmação; a
  recusa fica guardada, também depois de reiniciar.
- Vale em «Projetar» e em «Ver ecrã», mas só para quem também **pode controlar** aquele Windows. Quem só vê fica com o aviso.
- O caminho confere-se no agente do Windows, antes de cada sessão e várias vezes por segundo. Se a ligação passar da rede local para
  a internet a meio, com «Só na rede local», a sessão acaba e volta o aviso.
  «Rede local» é cabo, USB, Bluetooth ou um endereço da casa, na ligação que leva o controle. **Uma VPN não conta**, mesmo com endereços de casa:
  vê-se por que placa se sai, e no Windows uma placa sem aparelho por trás conta como VPN (menos o hotspot e o comutador do Hyper-V); na dúvida, não é
  perto. Uma VPN feita no router não se distingue da rede da casa.
- Uma chave de um acordo que já acabou não vale no seguinte, mesmo que ainda não tenha saído de HKLM. Mudar os termos cria outro acordo.
- O ajudante não sabe por onde vem a ligação: o limite à rede local protege de descuidos e de quem está longe, não de um
  programa que já tome conta do agente do Windows.
- Responder **pela borda** continua como está.

## Porque não basta mandar a imagem

O agente corre na conta da pessoa e é ele que o adversário pode controlar. Se a imagem passasse por ele em claro, podia
mostrar um pedido inofensivo enquanto o verdadeiro era outro, e quem está longe carregava em «Sim» às cegas. Pela borda
isto não acontece, porque a pessoa olha para o ecrã verdadeiro.

Por isso a regra é uma só: **um clique só vale para a imagem que quem carregou viu, e essa imagem vem do ajudante.**

## Como funciona

```
ajudante (SYSTEM, «Winlogon»)  ── cifrado ──>  agente do Windows  ──>  agente de quem controla  ──>  janela da projeção
        confere e injeta       <── cifrado ──     só transporta    <──   assina e cifra          <──  cliques
```

1. **Aparece o UAC.** O serviço lança o ajudante, como hoje. O desafio atual **não muda** (os controladores de hoje exigem
   o tamanho exato). À parte, o ajudante oferece a visão: uma mensagem assinada com a identidade dele e com uma chave
   X25519 só desta sessão.
2. **Quem controla confere** a assinatura com a identidade que fixou ao ligar. Não bate: não mostra nada, fica o aviso e
   diz que a identidade mudou, **sem botão para aceitar a nova**. Bate: responde com a sua chave X25519, assinada.
3. **O ajudante confere** se essa chave está autorizada a ver. Só então capta e envia a primeira imagem.
4. **Imagem e gestos** seguem cifrados entre os dois. O agente do Windows não os lê nem os troca.
5. **Acaba** quando o UAC sai, ao fim de 2 minutos, quando a janela fecha ou ao fim de 3 s sem sinal autenticado, **em
   qualquer dos sentidos**. As chaves apagam-se, a janela larga a imagem e pede uma imagem inteira da projeção normal.

Enquanto alguém responde pela projeção, o ajudante recusa gestos pela borda: esses não dizem que imagem foi vista.

### Chaves

| Chave | Onde | Para quê |
| --- | --- | --- |
| Identidade do ajudante (ed25519, nova) | subchave de HKLM legível só por SYSTEM e administradores | assinar o desafio |
| Identidade de quem controla (ed25519, já existe) | `uac/<nó>.key` | assinar a resposta e os gestos |
| Identidade do ajudante, fixada | `uac/<nó>.pin`, em quem controla | saber que a imagem é mesmo dele |
| Chaves da sessão (X25519, HKDF-SHA256, ChaCha20-Poly1305) | só em memória | cifrar; uma por sentido, com contador |

- A chave da sessão depende de tudo o que os dois disseram (versão, modo, sessão, as duas identidades, as duas chaves).
  O domínio de assinatura é novo, `view`: nada do que se assina aqui serve nos outros modos, nem o contrário.
- Contadores estritos **nos dois sentidos**. Um buraco fecha a sessão; a seguinte tem chaves novas dos dois lados, limpa a
  janela e começa por uma imagem inteira. Sem isto, o agente podia retirar pedaços e deixar o nome de um pedido por cima
  de outro.
- **Autêntico não quer dizer recente.** O agente podia guardar as mensagens e soltar uma de vez em quando. Por isso cada uma
  diz qual foi a última recebida, e só conta como sinal de vida a hora a que essa foi enviada daqui. Cada lado manda um
  sinal, mesmo vazio, pelo menos quatro vezes por segundo. O ajudante recusa um clique que possa ter mais de 1,5 s, ou cuja idade não se saiba. Um
  pedaço só se cifra quando vai sair, para não envelhecer na fila.
- Para o ajudante vai sempre o mesmo tamanho: o agente não distingue um clique de um sinal. No outro sentido há quatro tamanhos (1, 4, 16
  e 32 KB), com o comprimento verdadeiro cifrado.
- O fim normal diz-se numa mensagem cifrada. Acabando sem ela, quem vê lê «não se sabe o resultado».
- Uma conversa nova para o mesmo `consent.exe` mantém o prazo de 2 minutos e as mensagens erradas já contadas.
- Uma imagem só se mostra completa.
- Só `ring`, que já lá está. Nenhuma dependência nova no ajudante.
- A subchave **não** pode herdar as permissões de `SOFTWARE\Bindnet\Uac`, que o agente lê.

### Ligar

Em quem controla carrega-se em «Pedir»; no Windows, em «Autorizar…», que abre `bindnet-uac enable-view`. É **à parte** do acesso pela borda: não dá nem
retira janelas de administrador ou o ecrã bloqueado de `enable-full`, e estes não mexem nela.

1. A pessoa começa nos dois computadores. Quem controla só fixa uma identidade num pedido que ele próprio começou.
2. As duas chaves trocam-se **com compromisso prévio**: quem controla compromete-se com a sua chave e um número ao acaso
   antes de ver os do Windows, e só depois os revela. O processo elevado do Windows trata da parte dele; o agente só
   transporta.
3. Das duas chaves e dos dois números sai um **código de 8 algarismos**. Quem controla mostra-o; a pessoa **escreve-o na
   janela elevada** do Windows. Só se bater certo é que se grava. Depois confirma no lado de quem controla, que fixa a
   identidade.

Escrever o código obriga a comparar tudo. Uma impressão única das duas chaves não servia: quem estivesse no meio podia
preparar com antecedência um par de chaves que coincidisse na parte para onde a pessoa olha. Com o compromisso só tem uma
tentativa, e acerta uma vez em cem milhões. Cada código errado recomeça tudo; ao fim de 3, espera-se um minuto.
**Começar e não acabar também conta**: quem está no meio sabe o código antes de o revelar, e podia recomeçar às escondidas
até calhar o que queria. Pela mesma razão nenhum dos lados recomeça sozinho: é preciso outro gesto da pessoa.
A conta fica guardada na subchave da identidade, antes de sair a resposta, e só um processo de cada vez a usa: fechar e abrir
outra janela elevada não devolve tentativas. Guardada mas estragada, conta como esgotada. Quem a usar tem de a gravar também
quando recusa, e distinguir «não existe» de «não se conseguiu ler»: só o primeiro começa do zero.

A chave fixada nunca se troca sozinha. Reinstalar o Windows ou retirar o acesso cria outra e obriga a repetir isto.
«Retirar o acesso» apaga também estas autorizações e a identidade. **Encerrar o acordo retira a desse computador** (decisão do dono,
2027-01-02), e mudar os termos ou acabar o prazo também, porque isso acaba um acordo: para voltar a ver é preciso outro código.

- O agente guarda em que acordo se deu cada chave (`uac/<nó>.viewer`), antes de a pessoa escrever o código; sem o conseguir guardar, não começa.
  A mesma linha guarda o que se retirou: vale para todas as chaves desse nó, também desligado, e continua depois de o Bindnet reiniciar com o
  serviço parado. Só a janela elevada o devolve. Uma linha que não se percebe conta como tudo retirado.
  Ao arrancar e a cada lista nova, pede ao serviço que retire as de acordos que já não existem, e insiste até ver que saíram de HKLM.
- Só com a lista verdadeira do servidor (`listed`): sem sessão no Bindnet, com o servidor fora ou depois de «Parar tudo» não se retira nada. Acabado o último acordo, o
  programa mantém o agente aberto, com a lista vazia, até isto ficar feito.
- O serviço atende em `bindnet-uac-retire` só três pedidos, retirar a esta chave tudo, o UAC ou o PIN, de quem está na sessão da consola. Não é assinada: um programa da
  pessoa pode retirar, o que só obriga a repetir o código, mas nunca dar. Com o serviço parado a chave fica até ele voltar, e sem ele não serve.
  Dar, retirar uma e retirar tudo passam pelo mesmo trinco (`Global\BindnetUacView`, só de SYSTEM e administradores), com a leitura lá dentro.
- Uma chave dada antes de isto existir não tem acordo guardado e não sai sozinha: só com «Retirar o acesso».
- **Um agente já tomado quando o acordo acaba pode não o pedir.** Nesse caso vale «Retirar o acesso». O que se deu pela borda não muda com isto.

**Quem já tem `enable-windows` ou `enable-full` consegue fazer esta autorização toda à distância:** responde ao UAC pela borda e escreve o código na
janela elevada. Não ganha com isso mais do que já tinha, mas «à frente do computador» só é verdade para quem não tem esses níveis.

**Como está feito** (desligado, à espera do ensaio):

- `uac/src/windows/setup/{talk,view,window}.rs`: a conversa, o registo e a janela. O canal `bindnet-uac-enrol` cria-se uma só vez e em nome dos
  administradores; o agente não fala com outro, e ela larga quem entrar de outra sessão do Windows. O serviço cria-se antes de gravar a chave: se não
  se criar, nada fica autorizado (também nos outros `enable`). A subchave `View` é criada fechada a SYSTEM e administradores.
- `src/hub/uac/enrol/`: moldura `UAC_ENROL` (82), com o passo no primeiro byte (0 saiu, 1 promessa, 2 resposta, 3 revelação, 4 resultado, 5 o que está autorizado). Tanto faz
  qual dos dois computadores começa. Cada espera dura 5 minutos, e uma queda da ligação obriga a recomeçar nos dois.
- O Bindnet só abre o pedido de administrador depois de o agente aceitar (`uacAdmits.accepted` sobe), e a um nó trancado não se oferece nada.
- O resultado (4) e o que está autorizado (5) levam um byte: 1 UAC, 2 PIN, 4 UAC também pela internet, 8 parado por PIN errados; 0 é código errado, ou nada
  autorizado. O 5 vai a cada ligação e a cada mudança. Quem controla mostra-o, e guarda-o só até fechar o programa.
- A janela não diz o nome do outro computador: quem a abre só lhe passa palavras fixas, e um nome podia enganar. Com um código errado ela acaba, e recomeça-se nos
  dois; o desenho mostrava logo outro código.
- O resultado que chega a quem vai ver **não prova nada**, porque passa pelo agente do Windows. Quem confirma é a pessoa, depois de ler «Ligado» na
  janela elevada; escolhe então a palavra, e só aí se fixa a identidade.
- Na doca, «Permitir daqui» e «Autorizar outra vez» começam o pedido deste lado. O resto faz-se no Bindnet, porque no Windows é preciso responder
  primeiro ao pedido que está à frente.

### O clique vale para o que se viu

- Cada imagem tem um número. Um clique é **uma só mensagem** (premir e largar, sem arrasto), com a posição, a sessão e o
  número da última imagem **mostrada**. Posições fora do pedido não valem.
- O ajudante compara o **pedido inteiro** com essa imagem, e não só a zona do botão: «Sim» é igual em todos os pedidos, o
  que muda é o nome. Diferente: recusa e manda uma imagem nova. O que se mexe sozinho (o botão realçado) tem de se
  medir na fase 0, para não recusar tudo.
- **Uma sessão por `consent.exe`**: pedido novo, sessão nova. É esta a defesa principal contra a troca.
- **A imagem nasce desarmada.** Arma-se com um botão fora dela, «Responder aqui», com tudo largado, e só 800 ms depois de
  quem vê confirmar que mostrou a primeira imagem. Assim, quem estava a clicar ou a escrever quando o pedido apareceu não
  o aprova sem querer. A janela não rouba o foco nem sobe sozinha.
- Aceitam-se o rato, Enter, Escape e Tab, todos com esta regra.
- **A imagem que muda debaixo do dedo:** se a janela do pedido mudar de tamanho, os 800 ms recomeçam. Se mudar o quadrado do clique ou um
  vizinho, o clique só conta 300 ms depois de mostrado. Enter e Tab esperam 300 ms por qualquer mudança; Escape não.
- **Todas as esperas contam-se até quando a resposta foi escrita**, e não até chegar: o agente podia reter um clique cedo demais até ele servir.
- Capta-se um retângulo do ecrã: o centro e os cantos têm de pertencer à janela do pedido, antes e depois. Retirar quem vê fecha a conversa aberta.
- **Só há imagem nos pedidos de «Sim» ou «Não».** Num que peça senha, o ritmo das imagens dizia ao agente quantas teclas se escreviam. Sabe-se
  pelo que o Windows tem definido (`Asking`: administrador com o acesso reduzido, `ConsentPromptBehaviorAdmin` 2, 4 ou 5, e sem a proteção de
  administrador; lido em cada pedido, duas vezes por segundo enquanto se vê e antes de cada clique; **um valor em falta é dúvida**); na dúvida conta como pedindo senha e fica o aviso, com «Abortar pedido».
- **Com alguém no próprio computador, responde-se lá.** Havendo entrada que não foi o ajudante a injetar desde que começou a ver este pedido
  (`GetLastInputInfo`, `inject/local.rs`), da projeção só passa a Esc, até o pedido fechar, e quem vê fica a saber porquê. O Windows não diz de quem
  foi a entrada: a de outro programa de acesso remoto conta como local. **Medido no Homex
  (2027-01-02):** Ctrl e Alt contam. O rato que um programa da pessoa injeta, como o agente, é recusado com o pedido à frente (erro 5) e **não conta**:
  o travão não impede a resposta. Com a secretária da pessoa à frente, conta; por isso só se começa a ver já com o pedido na secretária segura.

### A janela (Windows)

`screen/win/show/notes/ask/`, na doca. A imagem vem em tamanho natural, ou mais pequena se não couber em metade do monitor.
- «Vi» só se diz depois de a doca a pintar inteira. «Responder» larga primeiro o que estiver premido na projeção.
- As esperas têm folga sobre as do ajudante: 1300 ms depois de «Responder», 700 ms depois de mudar o que está à volta do clique ou por
  cima dele (o nome e o editor) e entre cliques. Cada resposta que lá não conta junta 400 ms à espera da imagem, até 1200; um pedido que acabe com a resposta
  aceite tira 400. Uma tecla espera pela imagem toda, menos a Esc. O que não conta por a imagem mudar diz porquê.
- **Conta o momento de carregar:** cedo demais não responde, mesmo que se largue tarde. Com Ctrl, Shift, Alt ou Windows também não.
- **As teclas** só são do pedido com ele à vista e a resposta ativa. A que já vinha premida é do outro computador até se largar; a que foi premida
  no pedido nunca segue para lá, mesmo que ele acabe ou que se largue com o Alt em baixo.
- Tapado pela contagem, volta a pedir «Responder». A menos de 80 % do tamanho pode não se ler: diz «O pedido não cabe aqui» e só se responde lá.
- Falta enviar a escala do outro computador: um a 200 % não cabe num monitor de 1920 × 1080, embora ainda se lesse.
- Os botões não mudam de lugar ao ativar a resposta.
- Só a janela que o agente abriu recebe pedidos: leva uma chave no ambiente do processo, que o navegador não tem.
- Com «Responder» carregado, Enter, Esc e Tab são do pedido; mantida 3 s, a Esc continua a ser a saída da projeção.
- «Respondo lá»: o mesmo pedido não volta a aparecer aqui, nem fica em «Não se sabe o resultado», mesmo que já se tivesse carregado nele.
- Cada pedido tem os seus 2 minutos no anel, também depois de outro ter corrido mal. Se a ligação cair e voltar com o mesmo, não recomeçam.
- **Não confirmado:** diz que a identidade mudou, e sai com «Respondo lá», quando o ecrã seguro acaba ou ao fim de 2 minutos.
- **Sem resposta:** só quando a pessoa respondeu e o sinal parou, também se cair a ligação toda. Fica até «Percebi» ou até vir outro pedido.
- **Sem permissão:** é o aviso de sempre, com «Abortar pedido» se este computador estiver autorizado lá.
- No Linux (`bindnet-remote`, ramo `linux/ecra-seguro`) a janela nativa já os mostra, com as mesmas esperas e os mesmos casos de teste da do
  Windows. Ensaiada só com pedidos inventados, e desligada.

### Como se sabe que é verdadeiro

A janela mostra, **fora da imagem**, uma barra: «Pedido de administrador em <nó> · confirmado», com uma palavra escolhida
neste computador e **nunca enviada**.

- Só aparece depois de decifrada a primeira imagem, e sai após 3 s sem sinal autenticado do ajudante.
- Em ecrã inteiro («Projetar neste monitor») reserva-se espaço para ela. Sem isso, a projeção normal podia desenhar uma
  barra e um UAC falsos.
- Um falso não aprova nada, porque os cliques nele não são assinados, mas podia levar a escrever lá uma senha. A palavra é
  o que o distingue, **se a pessoa reparar nela**.
- Em nenhum sistema a imagem ou os cliques passam pela página web local, nem no Linux quando a janela nativa falha. Sem
  janela nativa visível, não se responde ao ajudante e fica o aviso.

### Captar e enviar

- Capta o ajudante, em «Winlogon», com GDI. A alternativa, DXGI Desktop Duplication, carrega o controlador da placa num
  processo SYSTEM: só se o GDI não servir.
- **Só se capta a janela do pedido**: a que está em primeiro plano e pertence ao `consent.exe` desta sessão, conferida
  antes e depois. Não se sabendo qual é, **não vai imagem nenhuma**. Nunca vai o ecrã inteiro: é a mesma secretária do
  ecrã bloqueado e do Ctrl+Alt+Del, conferir antes e depois não é instantâneo, e pode haver um pedido à espera por trás.
- Nada de H.264 no ajudante. Quadrados de 64 píxeis, só os que mudaram, com uma compressão simples e sem perdas em Rust
  seguro, com tamanhos e ritmo limitados.
- Depois da primeira, olha-se de meio em meio segundo, sempre ao mesmo ritmo e mesmo depois de um clique: uma imagem que saísse logo que algo
  muda dizia ao agente quando se carrega numa tecla. Não vai nenhuma se nada mudar. Procurar o `consent.exe` custa cerca de 7 ms por conferência:
  guarda-se o identificador dele e espera-se pelo seu fim, em vez de percorrer os processos a cada imagem.
- O canal de hoje é síncrono, e uma leitura à espera impede de escrever: a visão tem o seu, `bindnet-uac-view`, com E/S sobreposta. Entre dois
  pedaços o ajudante ouve sempre; senão, os dois lados ficavam à espera um do outro. Cada mensagem do ajudante traz à frente o seu comprimento.
- A primeira mensagem desse canal é o desafio dele, e a segunda a oferta. O desafio é próprio: o dos gestos da borda muda quando se perde um.
- Nos agentes, a imagem segue em pedaços, fora do ciclo do `hub`, e nunca passa à frente dos gestos, do som e da projeção.

## Ameaças

O adversário é o mesmo: um programa na conta da pessoa, incluindo código dentro do agente do Windows.

| Ameaça | Defesa |
| --- | --- |
| Mostrar um pedido falso e levar a aprovar o verdadeiro | só é «confirmado» o que o ajudante cifrou; uma sessão por pedido; o pedido inteiro comparado com a imagem vista |
| Compor uma imagem com pedaços de dois pedidos | contadores estritos nos dois sentidos; sessão nova limpa a janela |
| Fazer aparecer o pedido quando se está a clicar ou a escrever | imagem desarmada, botão à parte e 800 ms |
| Imitar a barra na projeção normal | espaço reservado e palavra que nunca sai deste computador |
| Ler o que o pedido mostra | cifrado do ajudante até quem controla |
| Trocar chaves ao ligar | compromisso prévio e código escrito na janela elevada |
| Ler a chave privada do ajudante | só SYSTEM e administradores; quem já é administrador não precisa dela |
| Repetir uma oferta ou uma sessão antiga | chaves novas dos dois lados; sem imagem decifrada não há barra |
| Cortar a ligação ou esconder a função | fica o aviso; não se aprova nada |
| Captar o ecrã bloqueado ou o Ctrl+Alt+Del | só a janela do pedido, ou nada: nem com um `LogonUI.exe` a correr na sessão (ou na dúvida), nem com a janela tão larga ou alta como o ecrã |
| Responder de longe quando a pessoa está a mexer no próprio computador | qualquer entrada que não seja do ajudante deixa só a Esc |
| Atacar o ajudante com mensagens | tamanhos fixos na entrada, assinatura antes de tudo, 16 erradas fecham |
| Dois computadores ao mesmo tempo | vê e mexe o primeiro autorizado; os outros ficam com o aviso |

**Limite conhecido: quem fez o pedido.** O Windows não tem maneira documentada de o dizer. Um programa de outra pessoa na mesma sessão
(«Executar como») faz o pedido levar senha, mesmo com a pessoa da sessão administradora. Por isso não há imagem se a sessão tiver algum programa
que não seja dela ou do Windows, ou de dono desconhecido. Escapam dois casos: o programa pediu e saiu antes de se olhar, e um programa da própria
pessoa aberto com direitos ainda mais reduzidos. Neles podia sair a imagem de um pedido com senha. O agente
só via se algo mudou em cada meio segundo; mas **quem vê, que está autorizado, via quantas letras há e, com o botão que mostra a senha, as próprias letras**. Os dois
casos provam-se no ensaio final, e o dono decide com isso à frente antes de se ligar para uso real.

**Riscos que se aceitam ao ligar:**

- **Quem controlar o computador autorizado torna-se administrador deste Windows, de longe.** Pela borda exigia ter o ecrã
  à vista; aqui não. É o maior risco, e a pergunta ao ligar tem de o dizer.
- Um programa pode pedir o seu próprio UAC à espera de um «Sim» distraído. O nome e o editor são verdadeiros mas **não
  bastam**: um `cmd` ou PowerShell pedido por ele aparece como Microsoft verificado, e o comando só se vê em «Mostrar mais
  detalhes».
- Quem está à frente do Windows vê o pedido ser respondido sem lhe tocar. Fica no registo quem foi (impressão) e quando,
  sem imagens nem posições.
- O ajudante passa a guardar uma chave privada e a tratar imagens, e hoje não faz nem uma coisa nem outra.

## O que isto revoga em `uac-control.md`

Quando houver código, e só para quem tiver esta autorização: «não há imagem remota do UAC»; «Ver ecrã» fora de alcance;
assinar «nunca o que vem de um visor»; o ajudante sem chave privada e só com mensagens de tamanho fixo (passa a ser só na
entrada). Para o ecrã bloqueado e as janelas de administrador tudo isso continua.

## Compatibilidade

Campos opcionais na apresentação (`shows_uac` em quem vê, a identidade do ajudante no Windows) e mensagens novas, só para
quem os diz. Nós antigos ficam com o aviso. `MIN_COMPATIBLE` não precisa de subir. Agente e ajudante seguem no mesmo
instalador.

## Limites a cumprir

| O quê | Limite |
| --- | --- |
| Do ajudante pronto à primeira imagem mostrada | 500 ms na rede local |
| Do clique ao pedido fechado, visto | 200 ms na rede local (outra mudança espera pelo ritmo, até 500 ms) |
| Projeção normal, sem UAC | nenhuma mudança medida de latência ou fluidez |
| Ajudante durante um UAC | 5 % do processador e 50 MB |

## Por fases

Cada fase acaba com os testes, a revisão de segurança e um ensaio. Falhando uma, para-se.

0. **Provar que se consegue**, antes de escrever o resto: um programa de ensaio, no Windows e com a pessoa presente, que
   responde a isto: o GDI capta o pedido e lê-se? Quanto demora? Sabe-se qual é a janela dele? O que muda nela sozinho?
   O que acontece com vários `consent.exe`, com Ctrl+Alt+Del durante um pedido e ao bloquear com um pendente? Quanto se
   atrasa o estado de bloqueio? Se falhar a captura ou a janela, acaba aqui.
   **Resultado (2027-01-01, Finanças):** o GDI capta o pedido (40 imagens, nenhuma de uma só cor). A primeira chega 267 ms
   depois de ver o `consent.exe`; cada captura leva 25 ms em média e 41,6 ms no máximo. A janela reconhece-se
   («Credential Dialog Xaml Host», do próprio `consent.exe`), mas nasce do tamanho do ecrã e só 74 ms depois passa a
   456×376: **espera-se pelo tamanho final antes de enviar**. Gasto: 7,9 % de um núcleo e 31,8 MB. Num segundo ensaio,
   em 15 s só mudaram seis quadrados em baixo à esquerda, quatro vezes: é provável que seja o botão realçado, não confirmado.
   **Vários pedidos (terceiro ensaio, só estados):** um segundo `consent.exe` nasceu com o primeiro aberto e ficou à espera, sem mudar a
   janela em foco; fechado o primeiro, a secretária deixou de ser a segura durante 2,1 s, e só então apareceu a janela do segundo.
   Conta por isso o dono da janela em foco, e não o primeiro da lista.
   **Obrigatório antes de a resposta ir para o `main` ou para um instalador:** Ctrl+Alt+Del durante um pedido, e bloquear com um pendente. Medido
   abaixo, aceite com limites na revisão. A regra continua: na dúvida, não há imagem nem resposta.
   **Medido no Homex (2027-01-02, Windows 11 Pro 26H2, compilação 26300.10253, ensaio `2d4bea7`, teclado do próprio computador):**
   - *Bloquear com um pedido aberto:* **passou**, numa tentativa. A secretária deixou de ser a segura 23 ms depois de o bloqueio ser aceite, e com a
     sessão bloqueada o ajudante nunca captaria. O pedido fechou-se e não voltou ao desbloquear. Outra tentativa não contou (fechou-se antes).
   - *Ctrl+Alt+Del durante um pedido* (aceite com limites: duas tentativas, um só computador): o pedido fecha-se e só depois aparece o menu. A
     regra de captura passou a «não» cerca de 1,1 s antes de o menu aparecer e assim ficou. O menu por cima de um pedido vivo não se produziu,
     logo não foi medido; o ajudante recusa-o enquanto houver `LogonUI.exe` na sessão.
   - *Gestos de um programa da pessoa com o pedido à frente:* nenhum aceite enquanto a secretária foi a segura. A última entrada mudou a par de
     teclas carregadas no próprio computador, salvo no instante em que o pedido se fechava, sem tecla registada (o programa não vê o Delete).
   - *Por medir:* pedido com senha, vários ecrãs e o travão com o agente a injetar a partir da projeção.
   - *Ressalvas:* duas tentativas, um só computador. Corria um vigia nosso que abria programas de consola a cada segundo, sem janelas.
   - **Para o Finanças** (26300.10251) só vale quando tiver a mesma revisão do Windows, com as mesmas definições.
   - A janela do pedido nasce com 1920×1032 e só depois passa a 456×376: no primeiro tamanho não se capta (`covers`).
1. Chaves, desafio e cifra, na parte pura de `bindnet-uac`, com testes no Linux e no Windows.
2. Captura, comparação e envio no ajudante. **A parte pura está feita** (`uac/src/view/picture`, `uac/src/view/answer`): quadrados sem perdas,
   uma imagem de cada vez, e um clique só vale para o pedido (processo, hora a que nasceu e janela) e para a imagem que se viram.
   **O ajudante também** (`uac/src/windows/helper/view`, `observe/request`): capta a janela, confere tudo depois da captura e outra vez
   antes de carregar. Testado com o canal verdadeiro e um ecrã a fingir; **com um UAC verdadeiro, ainda não**.
   **O transporte também** (`src/hub/uac/view`, `src/input/windows/uac/view.rs`): `UAC_VIEW` (80) do Windows para quem vê, `UAC_ANSWER` (81) ao contrário.
   Oferece-se a um de cada vez; quem não responde em 1,2 s ou recusa dá a vez ao seguinte. Nenhum computador diz ainda `shows_uac`, por não haver janela.
   Tem fila própria em cada canal: por ordem, sem saltar nada, atrás dos gestos e do som, e em pedaços entre os quais eles passam.
   Simulado, com 512 KB: o clique dado logo a seguir esperava 2 s no Bluetooth e 213 ms numa rede de 2 MB/s; agora 17 ms e 2 ms. Por UDP falta medir.
3. Janela da projeção no Linux: barra, imagem, cliques com número.
4. Ligar e retirar o acesso, nos dois lados.
5. Ensaio real: aprovar, recusar, dois pedidos seguidos, bloquear a meio, cortar a rede a meio, agente alterado a tentar
   trocar a imagem.

## Ctrl+Alt+Del à distância

Não passa pela projeção, e no Finanças também não passou pelo AnyDesk. O Windows só deixa um serviço simulá-lo (`SendSAS`) com a política
`SoftwareSASGeneration`, que ali não está definida. Mudá-la abre essa porta a **todos** os serviços do computador: o Bindnet não a muda sozinho, e
fazê-lo é uma decisão do dono. Responder a um UAC não precisa dela.

## Decisões do dono (2027-01-01)

1. **Sim, em «Projetar» e em «Ver ecrã»**, se o acordo do outro nó o permitir.
2. **Rede local ou também internet** é uma escolha de cada acordo, e não uma regra fixa.
3. **Também as janelas de administrador dentro da projeção** (dito no Finanças), «de acordo com as permissões». É uma
   permissão própria de cada acordo, desligada, que só se confirma à frente do Windows; a que já vale pela borda não passa
   sozinha a valer aqui. Vem **depois** do UAC, com desenho e revisão próprios. Ecrã bloqueado, PIN e senhas ficam de fora.
4. **A partir de um Windows:** só na janela nativa que o Homex está a fazer. Até lá, de Windows para Windows, fica o aviso.
5. **Também o ecrã bloqueado dentro da projeção** (2027-01-02, no Finanças): revoga o «ficam de fora» do ponto 3 para o bloqueio e o PIN. Vem depois
   do UAC, com permissão e revisão próprias: [`lock-view.md`](lock-view.md). Senhas num UAC continuam de fora.
   **Escolheu o «Botão com PIN»** (2027-01-02, no Linux): escreve-se o PIN em quem controla, sem ver a imagem do ecrã bloqueado.
6. **Tudo se configura no acordo** (2027-01-02, no Finanças): o que o acordo permitir, o rato faz. UAC, ecrã bloqueado e janelas de administrador são
   itens do mesmo acordo, e não há outro sítio onde os ligar. Ao permitir, o Windows pede **uma só confirmação** à frente dele, com o código, para
   todos os itens escolhidos de uma vez; depois disso não se volta a pedir nada, até o acordo acabar ou se escolher mais um item.
   Essa confirmação mantém-se: sem ela, um programa qualquer na conta da pessoa mudava o acordo e passava a administrador.
   Por escrever: hoje a confirmação liga só o UAC, e o acesso pela borda ainda se liga em «Nós».
7. **Nada disto se configura na bandeja** (2027-01-02, no Finanças): permitido no acordo, aquele utilizador remoto usa o rato nesse ecrã, sem mais
   passos do lado dele. Disse «tela de login»: o ecrã bloqueado está em `lock-view.md`.
   - **Depois de reiniciar, até alguém entrar, não há acesso.** Não há sessão nem agente, e era preciso um serviço SYSTEM a falar com a rede antes de
     alguém entrar. Hoje ele não toca na rede, e isso é uma defesa.
   - **Ao Windows prova-se o computador, e não a pessoa.** O ajudante só confere a chave do nó. O utilizador remoto só estreita, no agente, e isso não
     trava um agente tomado. Por isso a janela elevada diz «quem usar o computador X pode», e quem entra de vários precisa de uma confirmação em cada.
     Uma permissão por pessoa a sério pede uma chave dela conferida pelo ajudante: outro desenho.
   - O painel web pode escolher ou estreitar, e nunca conceder. Retirar o acesso sem servidor mantém-se na janela do programa e na linha de comandos.
   - A confirmação única mostra cada item, o que permite, o alcance e a impressão, com os pesados por marcar; em HKLM grava-se só o que ela mostrou.
     Tirar um item é imediato e sai de HKLM; alargar o alcance pede nova confirmação; um acordo novo volta a «Não». O alcance passa para HKLM.
