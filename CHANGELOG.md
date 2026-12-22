# Changelog

## Unreleased
### Chat be907204-2db6-4101-8d97-a2be46a7bbca (2026-12-22)

- A busca de Bindnets passa a identificar o servidor pelo fingerprint: os vários IPs em que o mesmo servidor responde aparecem num só cartão, com escolha do IP a usar, e o próprio nó deixa de aparecer.
- Servidores já configurados por qualquer um dos seus IPs saem da lista de candidatos e não podem ser adicionados de novo por outro IP; servidores diferentes com o mesmo nome são assinalados.
- Peers diretos com o mesmo fingerprint aparecem como um único servidor na malha; desvincular remove todos os seus endereços.

### Chat a9fe1fbd-6a20-4add-8c70-bbdade6c91aa (2026-12-19)

- Corrigida a disputa do NetworkManager pela interface virtual `ap0` durante a criação do hotspot, preservando a ligação Wi-Fi cliente e reservando a interface do AP antes do arranque.
- Falhas na preparação das interfaces agora impedem o arranque; adicionados testes de regressão e atualizada a documentação operacional.

### Chat 89829d06-01b4-4986-8742-ea07554d1423 (2026-12-09)

_(reserved — no entries yet)_
