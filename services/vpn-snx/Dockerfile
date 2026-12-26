# syntax=docker/dockerfile:1
FROM golang:1.26.2-bookworm AS build
WORKDIR /app
COPY . .
RUN --mount=type=cache,target=/root/.cache/go-build CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o /out/vpn-snx ./cmd/vpn-snx
# O instalador e um script com um tar.bz2 a partir da linha 80; so interessa o binario.
RUN apt-get update && apt-get install -y --no-install-recommends bzip2 && mkdir /out/snx && tail -n +80 client/snx_install_linux30.sh | bunzip2 -c | tar xf - -C /out/snx snx

# O cliente da Check Point e um binario x86 de 32 bits: nao ha versao para ARM.
FROM --platform=linux/amd64 debian:bookworm-slim AS runtime
# net-tools: o SNX configura a interface com /sbin/ifconfig.
RUN dpkg --add-architecture i386 && apt-get update \
    && apt-get install -y --no-install-recommends ca-certificates iproute2 net-tools nftables libpam0g:i386 libstdc++5:i386 libx11-6:i386 \
    && rm -rf /var/lib/apt/lists/* \
    # O SNX insiste em "modprobe tun"; o dispositivo ja vem do host.
    && ln -s /bin/true /sbin/modprobe && mkdir -p /etc/snx/tmp /data && chmod 700 /etc/snx /data
COPY --from=build --chown=root:root --chmod=0755 /out/snx/snx /usr/bin/snx
COPY --from=build /out/vpn-snx /usr/local/bin/vpn-snx
ENTRYPOINT ["/usr/local/bin/vpn-snx"]
