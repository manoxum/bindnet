# Bindnet sem Docker

Para Linux com systemd e NetworkManager, em `amd64`. O programa `bindnet-native`
(`services/bindnet-desktop/cmd/bindnet-native`) traz todos os serviços dentro e instala-os
como unidades systemd. O Docker só é preciso na máquina que gera o instalador.

## Como funciona

- **Uma só definição**: os serviços são os do `docker-compose`. O gerador
  (`make native-payload`) junta o compose, com as variáveis por resolver, e o
  sistema de ficheiros de cada imagem. A instalação converte-os em
  `bindnet-<serviço>.service`, agrupados em `bindnet.target`. Mudar um serviço no
  compose muda também esta versão; não há segunda lista para manter.
- **Isolamento**: cada serviço corre com `RootDirectory` na sua imagem, as
  capacidades que teria no Docker e, fora do `network_mode: host`, um espaço de
  rede próprio ligado à ponte `br-bindnet` (`10.91.0.1/24`), com os mesmos endereços.
- **Rede**: as portas publicadas são regras de `iptables` nas cadeias
  `BINDNET-NATIVE*`. Da rede local só entram as portas publicadas.
- **Nomes**: `bindnet-names@<serviço>` responde em `127.0.0.11`, como o DNS do
  Docker, e passa o resto ao DNS do Bindnet.
- **Ordem**: `bindnet-ready@<serviço>` repete a verificação de saúde do compose e
  é por ela que os dependentes esperam.
- **Worker**: com `BINDNET_RUNTIME=native` usa `systemctl` e `nsenter` em vez do
  Docker (`internal/compose/native.go`). As ações continuam fixas: não há
  execução arbitrária pela API.
- **Túneis Pangolin**: uma unidade `bindnet-newt@<nome>` por site.

## Ficheiros

| Caminho | Conteúdo |
| --- | --- |
| `/etc/bindnet/bindnet.env` | configuração e senhas, geradas na instalação (só root) |
| `/var/lib/bindnet/volumes/` | dados: PostgreSQL, nginx, certificados, ficheiros. **Nunca apagar** |
| `/var/lib/bindnet/rootfs/` | os serviços; substituídos em cada atualização |
| `/usr/local/lib/bindnet/` | o programa, também em `/usr/local/bin/bindnet-native` |

## Usar

`bindnet-native` sem argumentos instala, se for preciso, e abre o painel. Com
`sudo`: `install`, `uninstall`, `start`, `stop`, `restart`, `status`, `apply`
(depois de editar `bindnet.env`) e `credentials`. Os registos estão em
`journalctl -u 'bindnet-*'`.

- Atualizar mantém os dados e as senhas. Só se apagam os serviços antigos depois
  de todos terem parado, para o PostgreSQL fechar sem recuperação.
- `uninstall` guarda os dados; `uninstall --purge` apaga-os. Retirar o atalho
  pelo KaxaFirme **não** retira os serviços: correr antes `bindnet-native uninstall`.

## Limites

- Não coexiste com o Bindnet em Docker no mesmo computador (mesmas portas e
  endereços); a instalação recusa-se. Também não traz os dados do Docker: usar a
  cópia de segurança do painel.
- As aplicações integradas da rede `wnet` são contentores e não aparecem aqui.
- Um serviço novo no compose que use uma opção que `internal/native` não conhece
  tem de ser tratado lá.
