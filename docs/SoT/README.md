# Fonte de verdade — Bindnet

Esta pasta reúne a documentação canónica do Bindnet. Ela descreve o que o
produto faz, os seus limites operacionais e os contratos que não podem ser
alterados acidentalmente. A implementação deve concordar com estes documentos;
quando o comportamento muda intencionalmente, atualize o documento temático
correspondente na mesma alteração.

| Documento | Fonte de verdade para |
| --- | --- |
| [overview.md](overview.md) | propósito e capacidades do produto |
| [hotspot-radio.md](hotspot-radio.md) | criação do AP, rádio, bandas e seleção de canais |
| [hotspot-uplink.md](hotspot-uplink.md) | fonte de internet e modo AP |
| [hotspot-concurrency.md](hotspot-concurrency.md) | coexistência de AP e estação Wi-Fi |
| [hotspot-recovery.md](hotspot-recovery.md) | encerramento, watchdog e auto-recuperação |
| [router.md](router.md) | clientes de um router validados pelo Bindnet, por fases |
| [hotspot-control.md](hotspot-control.md) | comandos do painel para iniciar, parar e recuperar rede |
| [hotspot-clients.md](hotspot-clients.md) | dispositivos, vouchers, portal cativo e avisos |
| [lan-tools.md](lan-tools.md) | estatísticas de consumo e partilha de ficheiros |
| [vpn.md](vpn.md) | VPN do hotspot: `vpn-egress`, túneis OpenVPN, perfis, política por dispositivo, kill switch e DNS |
| [content-and-isolation.md](content-and-isolation.md) | isolamento de clientes e políticas de conteúdo |
| [dns.md](dns.md) | DNS split-horizon, TLDs locais e descoberta |
| [pairing.md](pairing.md) | emparelhamento mútuo entre Bindnets, termos e revogação |
| [find-by-id.md](find-by-id.md) | encontrar um Bindnet pelo ID fora da rede local (DHT pública, desligada por omissão) |
| [folders.md](folders.md) | pastas de outro nó que aparecem como locais: acordo, montagem, transporte e limites |
| [mobile.md](mobile.md) | celular Android emparelhado: serviços, certificado e VPN do servidor |
| [compatibility.md](compatibility.md) | compatibilidade entre versões de Bindnets: `MIN_COMPATIBLE`, regra da busca e histórico de quebras |
| [pangolin.md](pangolin.md) | túneis Pangolin Cloud, API e conectores locais |
| [certificates.md](certificates.md) | CA local e gestão de certificados |
| [edge-and-ca-page.md](edge-and-ca-page.md) | nginx de borda, gateway e página pública da CA |
| [edge-nginx-and-apps.md](edge-nginx-and-apps.md) | zero exposição de portas, gestão do nginx, aplicações integradas e setup inicial |
| [data.md](data.md) | PostgreSQL, CloverDB, ficheiros em disco e migrations |
| [admin-panel.md](admin-panel.md) | responsabilidades do painel, backend e worker; regra das alterações de desenho (propostas primeiro) |
| [cross-cutting.md](cross-cutting.md) | regras que atravessam todo o stack |
| [architecture.md](architecture.md) | composição do sistema, responsabilidades e fronteiras entre serviços |
| [narto.md](narto.md) | site HTTPS Narto Studio, DNS e certificado local |
| [projects.md](projects.md) | publicar projetos em desenvolvimento: deteção, encaminhador, HTTPS, QR e acesso |
| [desktop.md](desktop.md) | programa de computador: bandeja, pedidos, ficheiros e controlo do serviço |
| [remote-control.md](remote-control.md) | controle remoto entre nós: acordo, protocolo, canais, ecrã e som |
| [edge-crossing.md](edge-crossing.md) | travessias pela borda: matriz do que está suportado, por sistema, rato e carga |
| [uac-control.md](uac-control.md) | ecrãs de UAC pelo controle remoto (desligado por omissão): ameaças, fluxo e limites |
| [uac-view.md](uac-view.md) | ver e responder a um UAC dentro da projeção: só desenho, sem código |
| [lock-view.md](lock-view.md) | desbloquear um Windows a partir da projeção, com um botão e o PIN: desenho; a parte pura está num ramo, sem uso |
| [windows-virtual-monitor.md](windows-virtual-monitor.md) | monitor extra num Windows: desenho e decisões, por implementar |
| [native.md](native.md) | Bindnet sem Docker: serviços no systemd, instalação e limites |
| [operations.md](operations.md) | operação segura, ambientes e comandos de manutenção |
| [security.md](security.md) | segredos, privilégios, volumes e dados persistentes |
| [bin/](../../bin/SoT/README.md) | contrato operacional reutilizável do submódulo `bin` |

`docs/RULE.md` é somente um ponteiro de compatibilidade; não adicione regras
novas nele. Escolha o documento temático acima ao alterar comportamento.
