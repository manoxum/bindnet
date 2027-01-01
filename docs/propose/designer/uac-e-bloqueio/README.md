# Pedido UAC e ecrã bloqueado na projeção

As propostas abrem-se em [index.html](index.html). O propósito, a base e a decisão de cada uma estão na ficha da pasta dela.
As regras de segurança são as de [uac-view.md](../../../SoT/uac-view.md): o desenho mostra-as, não as muda.

| | A | B | C |
|---|---|---|---|
| Onde se fala com a pessoa | faixa por cima da imagem | cartão à direita | a janela toda |
| A projeção | escurece por trás | encolhe, fica à vista | sai da frente |
| Serve melhor para | estranhar menos: é como no Windows | não perder de vista o trabalho | decidir sem distrações |

Em baixo troca-se o ecrã e o estado:

- **Pedido UAC:** chegou um pedido, pede senha, sem resposta, identidade mudou, sem autorização.
- **Ecrã bloqueado:** só se avisa e se leva a pessoa ao outro computador pela borda. Nunca se pede aqui o PIN nem a senha.
- **Autorizar:** não, só na rede local ou também pela internet; depois, o código de 8 algarismos escrito à frente do Windows.

Igual nas três:

- só contam os cliques depois de «Responder aqui», e passados 0,8 s;
- «Sim» e «Não» carregam-se na própria imagem do Windows; o botão nosso só recusa;
- a marca «Confirmado» e a palavra da pessoa ficam sempre fora da imagem;
- o tempo que resta, até 2 minutos, está à vista.

**Existe hoje** só o aviso e «Recusar». O resto espera pela decisão.
