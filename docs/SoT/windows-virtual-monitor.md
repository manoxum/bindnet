# Monitor extra num Windows (desenho e esqueleto; ainda não compilado)

Objetivo: um Windows poder ser o computador principal de um monitor extra, como o
Linux (ver `remote-control.md`, «Monitor extra»). Hoje recusa
(`services/bindnet-remote/src/input/single.rs`).

## Decisão (2026-12-28)

**Controlador de ecrã próprio** (IddCx, UMDF), com a menor latência possível e todo
entregue dentro do instalador do Bindnet: no Windows não se instala nada à parte.
Substitui a hipótese de levar o Virtual Display Driver (VirtualDrivers), que deixava o
canal `\\.\pipe\MTTVirtualDisplayPipe` aberto a qualquer utilizador, não retirava o
último monitor e reiniciava o controlador a cada mudança (visto na fonte em 2026-12-28).

## O que a Microsoft documenta (consultado em 2026-12-28)

### Controlador

- IddCx é um controlador UMDF, em sessão 0, sem componente de núcleo; processa as
  imagens com DirectX e não deve usar GDI, janelas, OpenGL nem Vulkan
  ([modelo](https://learn.microsoft.com/en-us/windows-hardware/drivers/display/indirect-display-driver-model-overview)).
- Versões por Windows: IddCx 1.4 no Windows 10 1903, 1.5 no 2004 a 22H2, 1.8 a 1.10 no
  Windows 11; `IddCxSetRealtimeGPUPriority` só a partir da 1.9
  ([versões](https://learn.microsoft.com/en-us/windows-hardware/drivers/display/iddcx-versions)).
- Exemplo [IndirectDisplay](https://github.com/microsoft/Windows-driver-samples/tree/main/video/IndirectDisplay)
  (IddSampleDriver), licença
  [MS-PL](https://github.com/microsoft/Windows-driver-samples/blob/main/LICENSE): pode
  modificar-se e distribuir-se, mantendo os avisos; o código fonte derivado continua
  MS-PL; não dá direito a marcas.

### Para compilar

Fonte: [download do WDK](https://learn.microsoft.com/en-us/windows-hardware/drivers/download-the-wdk).

- Atual: **Visual Studio 2026** (Community serve; os termos de licença dela para uso
  comercial não foram revistos), carga «Desktop development with C++» e o componente
  «Windows Driver Kit»; **SDK** e **WDK 28000.3231**. A carga de C++ não instala o SDK
  28000: instala-se à parte.
- Com **Visual Studio 2022**: usar o WDK 26100.6584.
- O número de compilação do SDK e do WDK tem de ser igual.
- Há um problema conhecido com o MSVC 14.52 (VS 18.11.4 LTSC).
- Alternativa: **EWDK**, um ISO autónomo com Build Tools 18.8.3, SDK e WDK.
- O esqueleto ativa a mitigação Spectre, como o exemplo: falta juntar o componente das
  bibliotecas Spectre.
- Espaço: a Microsoft indica 20 a 50 GB livres numa instalação típica do Visual Studio,
  e 2,3 a 60 GB para as Build Tools
  ([requisitos](https://learn.microsoft.com/en-us/visualstudio/releases/2026/vs-system-requirements)).
- **Não confirmado:** o tamanho das descargas do Visual Studio, do SDK, do WDK e do
  EWDK (as páginas não o dizem). Um guia de terceiros, de 2023, fala em cerca de 15 GB
  para um EWDK antigo. Contar com **30 GB livres** é uma margem nossa, não um número
  oficial.

### Assinatura para ensaio

- A instalação PnP exige o catálogo do pacote assinado, no mínimo por um certificado de
  ensaio
  ([requisitos PnP](https://learn.microsoft.com/en-us/windows-hardware/drivers/install/pnp-device-installation-signing-requirements--windows-vista-and-later-)).
- O modo de ensaio (`bcdedit -set TESTSIGNING ON`) é pedido para código de **núcleo**;
  exige desligar o arranque seguro e mostra a marca «Test Mode»
  ([documentação](https://learn.microsoft.com/en-us/windows-hardware/drivers/install/the-testsigning-boot-configuration-option)).
- **Não confirmado:** que um UMDF como o nosso carrega com certificado próprio de
  confiança na máquina **sem** modo de ensaio. É o esperado e é o primeiro ensaio.
  Importar um certificado de confiança muda a segurança do Windows: pede autorização.

### Assinatura para distribuir

- O catálogo tem de vir assinado pela Microsoft (WHQL) ou por um certificado comercial
  de publicação (mesma página de requisitos PnP). Algumas edições (modo S, arquiteturas
  que não x86/x64) só aceitam WHQL.
- **Attestation** pela Partner Center: a Microsoft descreve-a como **só para ensaio**;
  não vai para o Windows Update de consumo, não certifica, serve Windows 10 ou superior
  e não serve Windows Server
  ([opções de assinatura](https://learn.microsoft.com/en-us/windows-hardware/drivers/dashboard/driver-signing-offerings)).
  Distribuição plena: programa de compatibilidade (HLK).
- Ambas pedem certificado **EV** e registo no Hardware Developer Program, que exige uma
  organização (conta Microsoft Entra, contacto legal)
  ([registo](https://learn.microsoft.com/en-us/windows-hardware/drivers/dashboard/hardware-program-register),
  [certificados](https://learn.microsoft.com/en-us/windows-hardware/drivers/dashboard/code-signing-reqs)).
- **Não confirmado:** preços; se uma pessoa em nome individual consegue o EV; se o
  SignPath (para projetos abertos) assina um controlador nosso de forma que o Windows o
  instale sem perguntar; se o HLK tem uma categoria que sirva um ecrã indireto.

**Por decidir pelo dono:** com que identidade se assina antes de o distribuir.

## Onde fica o código

| O quê | Onde |
| --- | --- |
| Controlador (C++) | `services/bindnet-remote/display/` (novo), ao lado do agente: o contrato muda nos dois ao mesmo tempo |
| Contrato | `display/include/protocol.h`; o agente repete os valores em Rust |
| Agente | `src/input/windows/extension.rs` (a escrever), no lugar do `single.rs` só no Windows |
| Instalação | `services/bindnet-desktop/internal/winserver/setup` (já corre elevado; a escrever) |

## Interface entre o agente e o controlador

O agente abre a interface do dispositivo (`GUID_DEVINTERFACE_BINDNET_DISPLAY`) e usa
IOCTL; sem canal com nome e sem rede.

| Pedido | Entrada | Resposta |
| --- | --- | --- |
| `IOCTL_BN_GET_INFO` | | versão do contrato, máximo de monitores (4) |
| `IOCTL_BN_ADD_MONITOR` | largura, altura, frequência, chave do nó | número, `LUID` do adaptador, alvo |
| `IOCTL_BN_REMOVE_MONITOR` | número | |

- O monitor vive enquanto o pedido estiver aberto: se o agente fechar ou morrer, o
  controlador retira-o. Cada um só retira os seus.
- Acesso: sistema, administradores e sessão interativa (`Security` no INF). Limite
  assumido: qualquer programa da pessoa pode pedir um monitor.
- Mudar o tamanho é retirar e voltar a pôr (sem reiniciar o controlador).
- Do lado do agente: `open` cria e identifica o ecrã por `QueryDisplayConfig` (`LUID` e
  alvo); `place` usa `SetDisplayConfig`, sem administrador; `source` capta-o; largar a
  `Extension` fecha o pedido. `Host::extension`, `move_extension` e `keep_monitors`
  passam a guardar um monitor por nó, como no Linux.
- O painel, sem controlador, diz que falta, em vez de «pronto a projetar».

Entre Bindnets nada muda: o outro lado recebe a mesma imagem. `MIN_COMPATIBLE` mantém-se.

## Latência: duas fases

1. **Controlador só cria o monitor; o agente capta-o** com `d3d11screencapturesrc`
   apontado a esse ecrã. Manter a imagem na placa até ao codificador (tirar o
   `d3d11download` que hoje a passa para a memória). Medir.
2. **Entrega direta da swapchain**, o objetivo. O ponto de entrada é o ciclo em
   `display/src/swapchain.cpp`, que hoje larga a imagem. Duas vias, **nenhuma confirmada**:
   - partilhar texturas D3D11 (handle NT com *keyed mutex*, nome aleatório, permissões
     restritas) entre a sessão 0 e o agente
     ([CreateSharedHandle](https://learn.microsoft.com/en-us/windows/win32/api/dxgi1_2/nf-dxgi1_2-idxgiresource1-createsharedhandle));
   - codificar dentro do controlador com o codificador da placa (Media Foundation), se
     funcionar em sessão 0, e passar ao agente só o H.264.

   Só entra se a medição mostrar ganho sobre a fase 1.

## Instalador

Leva o pacote assinado (`.inf`, `.cat`, `.dll`), instala-o e cria o dispositivo
`Root\BindnetDisplay`; a desinstalação retira ambos. Só com escolha explícita da pessoa.
Nada de ferramentas à parte no computador dela.

## Estado do esqueleto

Escrito em 2026-12-28 em `services/bindnet-remote/display/`, **nunca compilado nem
instalado**. Por verificar na primeira compilação e no primeiro ensaio: a assinatura da
chamada de IOCTL do IddCx, os retornos de ficheiro (`EvtFileCleanup`) com IddCx,
monitores sem EDID com qualquer resolução, a memória do Windows sobre o sítio do
monitor, e o `Security` do INF. Falta: `IddCxSetRealtimeGPUPriority` (Windows 11),
registos de diagnóstico, ARM64, o agente e o instalador.

## Requisitos e provas antes de dar por feito

- GStreamer MSVC 64 bits no Windows (a captura usa-o, como já hoje).
- Medir o atraso por canal, mediana e p95, contra os limites do projeto.
- Memória e processador do controlador e do agente dentro dos limites.
- Encerrar a sessão não deixa monitor nem janelas perdidas.
