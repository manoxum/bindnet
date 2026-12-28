# Bindnet sem Docker

Há uma versão para Linux e outra para [Windows](#windows).

## Linux

Para Linux com systemd e NetworkManager, em `amd64`. O programa `bindnet-native`
(`services/bindnet-desktop/cmd/bindnet-native`) traz todos os serviços dentro e instala-os
como unidades systemd. O Docker só é preciso na máquina que gera o instalador.

## Como funciona

- **Uma só definição**: os serviços são os do `docker-compose`. O gerador
  (`kaxf bin build native-payload`) junta o compose, com as variáveis por resolver, e o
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
| `/etc/bindnet/bindnet.env` | configuração e senhas dos serviços, geradas na instalação (só root) |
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
  pelo KaxaFirme também retira os serviços (os dados ficam).

## Limites

- Não coexiste com o Bindnet em Docker no mesmo computador (mesmas portas e
  endereços); a instalação recusa-se. Também não traz os dados do Docker: usar a
  cópia de segurança do painel.
- As aplicações integradas da rede `wnet` são contentores e não aparecem aqui.
- Um serviço novo no compose que use uma opção que `internal/native` não conhece
  tem de ser tratado lá.

## Windows

Para Windows 10/11 ou Server, `amd64`. **Ainda não foi experimentado num Windows verdadeiro.**

```sh
kaxf bin installer native --build -p windows-amd64   # pacote, programa e instalador, a partir de Linux
```

O instalador é `dist/<versão>/bindnet-native-<versão>-windows-amd64-installer.exe`. Depois de
o programa copiado, o assistente KaxaFirme pede logo a autorização de
administrador e instala o serviço. Não há senha gerada: abre-se o
[assistente](admin-panel.md#primeiro-arranque-assistente) em `http://localhost`. Depois dele, o ícone na bandeja
pede autorização para juntar o domínio escolhido ao ficheiro `hosts`. Uma janela mostra os passos da instalação (registo em
`%TEMP%\bindnet-instalacao-*.log`) e fica um ícone na bandeja para abrir o painel, ver o estado. O atalho chama-se «Bindnet», como o do programa de computador: no mesmo PC, um
substitui o outro no menu Iniciar.

### Como funciona

- **Um serviço**, `Bindnet`, na conta virtual `NT SERVICE\Bindnet`, sem privilégios.
  Vigia o PostgreSQL, o `dns-provider`, o `backend` e o nginx e volta a arrancá-los.
- **Migrações**: aplicadas pelo próprio serviço (sem Node), registadas em `_bindnet_migrations`.
- **Painel**: o nginx de borda serve-o com os modelos dos contentores `frontend` e `gateway`,
  a escutar só em `127.0.0.1`.
- **No lugar do `worker`**: uma API mínima num socket Unix (endereços do computador, validar e
  recarregar o nginx). O resto responde «não disponível no Windows».
- **Rede**: firewall só para a sub-rede local, em redes privadas ou de domínio (TCP 80, 443, 53,
  8531 e UDP 53). PostgreSQL (5433) e backend (8090) só em `127.0.0.1`. Os três nomes do painel
  ficam no ficheiro `hosts` e a CA local nas raízes de confiança do computador.
- **Origem dos binários**: PostgreSQL (pacote zonky, Maven Central), nginx (nginx.org) e Visual
  C++ Runtime (Microsoft), com SHA-256 fixado em `scripts/windows-payload.sh`.

### Ficheiros

| Caminho | Conteúdo |
| --- | --- |
| `C:\Program Files\Bindnet` | programa e serviços; substituídos em cada atualização |
| `C:\ProgramData\Bindnet` | senhas (`settings.env`), base de dados, certificados, ficheiros e registos (`logs`) |

`bindnet-native.exe uninstall` (como administrador) retira o serviço e mantém os dados;
`uninstall --purge` apaga-os. Desinstalar pelo KaxaFirme também retira o serviço (os dados ficam).

A instalação e a remoção pelo KaxaFirme não têm configuração no `kaxf.yml`: o programa traz a marca
`kxf-self-service/v1` (`cmd/bindnet-native/kxf.go`) e responde a `kxf-setup` e `kxf-remove`. Exige um `kaxf`
que a reconheça; um mais antigo instala só o programa e o serviço é instalado ao abrir «Bindnet».

### Não há no Windows

Hotspot, VPN (`vpn-egress`, `vpn-snx`), túneis Pangolin, `docker-host-config`, instalação da CA
pelo painel, procura de Bindnets na rede e aplicações integradas. O programa de computador
(bandeja, controlo remoto) instala-se à parte: `kaxf bin installer desktop --build`.
