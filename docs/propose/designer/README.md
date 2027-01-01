# Propostas de desenho

Aqui nascem as alterações de desenho, antes de qualquer código. A regra está em
[admin-panel.md](../../SoT/admin-panel.md#alterações-de-desenho): 1 a 3 propostas, e o utilizador escolhe.

Cada pasta chama-se `<data>-<ecrã>`. Abra o `index.html`: traz todas as propostas num só ficheiro, sem servidor nem internet.
Edita-se em `proposta-?.html` e `shared/`, e volta a juntar-se com `python3 docs/propose/designer/join.py <pasta>`.

| Pasta | Ecrã | Propostas | Escolha |
|---|---|---|---|
| [2027-01-01-detalhe-do-no](2027-01-01-detalhe-do-no/index.html) | Página de um nó (`/bindnets/<nó>`) | [A](2027-01-01-detalhe-do-no/proposta-a.html): separadores, um assunto de cada vez · [B](2027-01-01-detalhe-do-no/proposta-b.html): lista simples com painel ao lado · [C](2027-01-01-detalhe-do-no/proposta-c.html): os dois computadores lado a lado · [D](2027-01-01-detalhe-do-no/proposta-d.html): topo da C, separadores da A, painel lateral da B | A, B e C: o utilizador escolheu uma parte de cada; a D junta-as e foi **aprovada** em 2027-01-01 |
| [2027-01-01-utilizadores-remotos](2027-01-01-utilizadores-remotos/index.html) | Utilizadores remotos (página nova) | [A](2027-01-01-utilizadores-remotos/proposta-a.html): lista à esquerda, utilizador à direita · [B](2027-01-01-utilizadores-remotos/proposta-b.html): todos lado a lado num quadro · [C](2027-01-01-utilizadores-remotos/proposta-c.html): primeiro a lista, e ao abrir um utilizador o quadro da B só com ele e o padrão | A e B: o utilizador pediu uma combinação, sem lista fixa ao lado; a C junta-as e foi **aprovada** em 2027-01-01 |

`shared/` serve todas as pastas.

## Utilizadores remotos

Substituem as «Senhas de acesso» ([remote-control.md](../../SoT/remote-control.md)): nenhum, um ou vários por computador, cada um com
PIN (só perto), senha ou os dois, os nós de onde pode entrar e o seu acordo. O computador tem um **acordo padrão**; cada
utilizador segue-o ou tem um **acordo específico**, que guarda só as diferenças: o resto continua a acompanhar o padrão. O acesso de
administrador do Windows só se dá à frente do próprio computador.

## Página de um nó: para onde foi cada coisa

Na D o topo e os separadores ficam sempre à vista. Uma opção só resolve-se na própria linha; poucas abrem por baixo dela; o painel
lateral fica para o que tem muitos dados (emparelhamento e identidade). Resumo: acordos, favoritos e
repor a sessão. Acordo, em duas colunas: «O que eu faço lá» (vê-se e pede-se;
decide o outro) e «O que ele faz aqui» (decide-se aqui). Por baixo, as
autorizações do sistema e o atalho para «Utilizadores remotos», onde passaram a viver o PIN e as senhas. Serviços: os que se usam, os que se
oferecem e `*.local.com`. Ligação: canais, emparelhamento e identidade. O gráfico do
tempo de resposta é a própria linha entre os dois computadores, no topo. Revogar: menu «…».

| Hoje | A | B | C |
|---|---|---|---|
| Canais e o que passa em cada um | Ligação | Canais | «Escolher o que passa por cada canal» |
| Acordos, recebidos e enviados | Resumo, «A decorrer» | Controle e ecrã externo | «Entre os dois» |
| Permissões; PIN e senhas | Permissões | Permissões | «O que ele pode aqui» |
| Repor a sessão | Permissões | Controle e ecrã externo | «Emparelhamento, identidade e recuperação» |
| Serviços, `*.local.com` | Serviços | Serviços | «O que eu uso lá» |
| O que lhe ofereço; Terminal SSH | Serviços | Serviços; Terminal SSH | «O que ele pode aqui» |
| Emparelhamento, identidade, certificado, rotas | Ligação | Emparelhamento e identidade | «Emparelhamento, identidade e recuperação» |
| Revogar | menu «…» | sob os botões | menu «…» |

Novo em todas: favoritos nos serviços, «Administrador do Windows» (UAC) e as autorizações do sistema na mesma lista. A razão de
um canal estar desligado abre-se ao carregar em «Sem ligação agora».
