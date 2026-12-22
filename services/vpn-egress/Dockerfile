# syntax=docker/dockerfile:1
FROM golang:1.26.2-bookworm AS build
WORKDIR /app
COPY . .
RUN --mount=type=cache,target=/root/.cache/go-build CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/vpn-egress ./cmd/vpn-egress

FROM debian:bookworm-slim AS runtime
RUN apt-get update && apt-get install -y --no-install-recommends ca-certificates openvpn nftables iproute2 \
    && rm -rf /var/lib/apt/lists/*
RUN mkdir -p /data /run/vpn && chmod 700 /data /run/vpn
COPY --from=build /out/vpn-egress /usr/local/bin/vpn-egress
ENTRYPOINT ["/usr/local/bin/vpn-egress"]
