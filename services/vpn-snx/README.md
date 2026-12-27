# vpn-snx

Liga o cliente SNX da Check Point a uma rede interna e mantém a ligação. Desenho e
limites em [docs/SoT/vpn.md](../../docs/SoT/vpn.md).

- `internal/client`: fala com o cliente (palavra-passe, certificado, sessão).
- `internal/link`: configuração, supervisão, rotas e firewall do contentor.
- `internal/api`: API privada (Bearer `VPN_EGRESS_TOKEN`), porta 4576.

`client/snx_install_linux30.sh` é o instalador da Check Point (build 800010003),
software proprietário: confirme a licença antes de publicar a imagem.

```sh
go test -race ./...
docker build -t bn-vpn-snx-test .
```
