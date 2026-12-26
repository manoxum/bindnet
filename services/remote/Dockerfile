# Compila o agente de controle remoto para os sistemas do programa de computador. O Docker só
# é preciso aqui: a saída são os executáveis, que o programa em Go leva dentro.
# Uma glibc antiga serve para todas as distribuições mais recentes.
FROM rust:1-bookworm AS build
RUN apt-get update \
  && apt-get install -y --no-install-recommends gcc-mingw-w64-x86-64 gcc-aarch64-linux-gnu libc6-dev-arm64-cross \
  && rm -rf /var/lib/apt/lists/* \
  && rustup target add x86_64-unknown-linux-gnu aarch64-unknown-linux-gnu x86_64-pc-windows-gnu
ENV CARGO_TARGET_AARCH64_UNKNOWN_LINUX_GNU_LINKER=aarch64-linux-gnu-gcc
WORKDIR /src
COPY Cargo.toml Cargo.lock ./
COPY src ./src
RUN --mount=type=cache,target=/usr/local/cargo/registry --mount=type=cache,target=/src/target \
  mkdir -p /out/linux /out/windows \
  && for target in x86_64-unknown-linux-gnu aarch64-unknown-linux-gnu x86_64-pc-windows-gnu; do \
    cargo build --release --locked --target "$target" || exit 1; done \
  && cp target/x86_64-unknown-linux-gnu/release/bindnet-remote /out/linux/bindnet-remote-amd64 \
  && cp target/aarch64-unknown-linux-gnu/release/bindnet-remote /out/linux/bindnet-remote-arm64 \
  && cp target/x86_64-pc-windows-gnu/release/bindnet-remote.exe /out/windows/bindnet-remote-amd64.exe

FROM scratch
COPY --from=build /out /
