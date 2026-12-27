# Pastas entre nós emparelhados

Uma pasta de um computador aparece noutro como se fosse local: abre-se, edita-se e grava-se com qualquer
programa. **O conteúdo fica sempre na origem**; não se copia a pasta antes. A partilha é um acordo à parte
dos serviços, do controle e do ecrã.

## O que existe e o que falta

| | Partilhar uma pasta sua | Ver a pasta de outro nó |
| --- | --- | --- |
| Linux | sim | sim, em `~/Bindnet-pastas/<nó>/<pasta>` |
| Windows, macOS | sim (não experimentado) | não: a janela diz porquê e não oferece «Aceitar» nem «Ligar» |
| Android | não | não: o backend recusa oferecer pastas a um celular |

A **pasta sincronizada** (a mesma pasta nos dois lados, também com um deles desligado) não está feita e não
aparece em lado nenhum. O programa do dono já responde a `tree` e `blocks`, pensados para ela.

## Porquê FUSE

- `fusermount3` já vem nas distribuições com ambiente gráfico: monta sem root e sem instalar nada. A
  biblioteca é a `go-fuse`, dentro do programa de computador.
- **sshfs/SFTP** pede um pacote a mais e uma conta ou chave SSH, que dá muito mais do que uma pasta.
- **WebDAV** não tem escrita parcial nem erros de ficheiro como os locais, e cada sistema guarda a sua cache.
  Fica como hipótese para o Windows, onde não há FUSE sem instalar um controlador.

## Acordo (`services/bindnet-backend/internal/folders`, tabela `mesh_folders`)

1. O dono escolhe a pasta **no computador** (janela do Bindnet), o nó, só ver ou alterar, e até quando.
2. O outro lado aceita. Só então a pasta passa a existir para ele.
3. Qualquer dos dois termina quando quiser; o aviso repete-se até chegar. Quem recebe pode também só
   «Desligar»: a pasta sai do computador e o acordo fica.

O caminho no disco nunca sai do programa do dono (`folders.json`, na configuração dele): nem o backend nem o
outro nó o conhecem. O painel mostra-o porque o programa deste computador lho diz.

## Por onde passa

Programa → backend → canal direto (ou gateway) → backend → programa. Entre os dois programas vai HTTP/2 em
TLS 1.3, com certificado de ocasião e prova mútua com uma chave derivada da do emparelhamento e do id da
partilha. Os backends só levam bytes cifrados.

O programa fica à espera em `GET /api/folders/agent`. Uma ligação nova chega-lhe como bilhete de uma só vez,
válido 10 s, que troca por ela em `GET /api/folders/stream/{ticket}`: primeiro pela ponte local
(`10.91.0.1:8090`), senão pelo painel.

## Regras

- **Rede em baixo**: uma operação espera até 3 s por uma ligação que caiu agora; com o nó desligado falha
  logo («host is down»), para o explorador não prender. Uma gravação espera até 30 s.
- **Gravar sem perder**: cada escrita fica também em disco (`por-enviar`) até o dono confirmar. Se a rede ou o
  programa do dono caírem a meio, continua do que falta. Se não chegar, a gravação dá erro e o ficheiro fica
  em `~/Bindnet-não-enviados`, com aviso na janela.
- **Dois a mudar o mesmo ficheiro**: ficam as duas versões, a segunda com o nome do nó e a hora.
- **Apagar** é a sério, como numa pasta local: não passa pelo lixo do dono.
- **Montar**: só em pasta vazia ou nova; se houver conteúdo usa outro nome («(2)»). Ao sair a pasta é retirada,
  mesmo com ficheiros abertos. Se o programa morrer, um vigia retira-a; no arranque limpam-se as que ficaram.
- **Prioridade**: sem sessão de ecrã nem de controle, usa a rede toda. Com uma, começa em 2 MB/s e desce até
  256 KB/s se o atraso subir mais de 8 ms.

## Segurança

- Só se abre pela raiz (`os.Root`): `..`, ligações simbólicas para fora e trocas a meio não saem da pasta.
- Nunca passam setuid, setgid nem sticky. Só leitura é imposta pelo dono, não por quem recebe.
- **Nunca se partilham**: o disco, a pasta pessoal inteira, as do sistema, as de configuração (tudo o que na
  pasta pessoal começa por ponto), as de chaves e a instalação do Bindnet. Dentro de uma pasta partilhada, os
  pastas `.ssh` e `.gnupg` não aparecem. Um `.env` ou uma chave com outro nome aparecem.
- **Revogar** corta as ligações abertas no momento, a meio de um ficheiro. Prazo, fim do emparelhamento, meio
  ou modo da malha que deixem de valer são conferidos a cada segundo.
- Contam as mesmas regras dos serviços: modo da malha e meios aceites («Por onde»).

## Ensaios

`go test ./internal/folders/...` em `services/bindnet-desktop`: dois nós na mesma máquina, com rede que se
atrasa, cala e corta, e só pastas temporárias.
