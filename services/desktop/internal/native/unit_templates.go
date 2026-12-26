//go:build linux

package native

const networkUnit = `[Unit]
Description=Bindnet: rede interna
PartOf=bindnet.target
After=network-pre.target

[Service]
Type=oneshot
RemainAfterExit=yes
ExecStart=` + Program + ` network-up
ExecStop=` + Program + ` network-down
`

const namesUnit = `[Unit]
Description=Bindnet: nomes internos para %i
PartOf=bindnet.target
Requires=bindnet-network.service
After=bindnet-network.service

[Service]
ExecStart=` + Program + ` names
NetworkNamespacePath=/run/netns/bindnet-%i
Restart=always
RestartSec=2
ProtectSystem=strict
ProtectHome=yes
PrivateTmp=yes
NoNewPrivileges=yes
CapabilityBoundingSet=CAP_NET_BIND_SERVICE
`

// A verificação de saúde do compose: quem depende de um serviço «healthy» espera por esta unidade.
const readyUnit = `[Unit]
Description=Bindnet: %i pronto
PartOf=bindnet.target
After=bindnet-%i.service

[Service]
Type=oneshot
ExecStart=` + Program + ` ready %i
TimeoutStartSec=3min
`

// O conector dos túneis Pangolin, um por site; o worker cria o ficheiro de ambiente e liga a unidade.
const newtUnit = `[Unit]
Description=Bindnet: túnel Pangolin %i
After=network-online.target
Wants=network-online.target

[Service]
ExecStart=/usr/local/bin/newt
RootDirectory=` + StateDir + `/rootfs/newt
MountAPIVFS=yes
BindReadOnlyPaths=/etc/resolv.conf /etc/hosts
EnvironmentFile=` + ConfigDir + `/tunnels/%i.env
RuntimeDirectory=bindnet-newt-%i
Restart=always
RestartSec=5
PrivateTmp=yes
PrivateDevices=yes
NoNewPrivileges=yes
CapabilityBoundingSet=

[Install]
WantedBy=bindnet.target
`
