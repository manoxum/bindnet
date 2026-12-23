# Nginx de borda do Bindnet: unico servico que publica portas no host
# (80/443). Substitui o antigo nginx-ui (uozi/nginx-ui), que embutia este
# mesmo nginx oficial (Debian) + uma UI propria; a gestao dos sites agora e
# feita pelo painel do Bindnet (https://nginx.local.com) e pelo KaxaFirme.
#
# Debian (nao alpine) de proposito: e a mesma base do nginx-ui, entao o
# nginx.conf ja existente no volume nginx_config (user nginx,
# sites-enabled, streams-enabled) continua valido sem migracao.
# Estagio 1: compila o modulo dinamico headers-more (so ele permite trocar o
# cabecalho "Server"; o nginx oficial so sabe mostrar "nginx" ou "nginx/versao").
# Mesma versao do nginx da imagem base (NGINX_VERSION) e --with-compat, como o
# binario oficial. O codigo do modulo e fixado por commit (v0.42).
FROM nginx:1.27 AS headers-more
ARG HEADERS_MORE_TAG=v0.42
ARG HEADERS_MORE_COMMIT=e30b10e0bb1cfb042d76ba3a865410ff95d65660
RUN apt-get update \
 && apt-get install -y --no-install-recommends build-essential git curl ca-certificates libpcre2-dev zlib1g-dev libssl-dev \
 && rm -rf /var/lib/apt/lists/*
RUN set -eux; cd /tmp; \
    git clone --depth 1 --branch "$HEADERS_MORE_TAG" https://github.com/openresty/headers-more-nginx-module.git; \
    test "$(git -C headers-more-nginx-module rev-parse HEAD)" = "$HEADERS_MORE_COMMIT"; \
    curl -fsSL "https://nginx.org/download/nginx-${NGINX_VERSION}.tar.gz" | tar xz; \
    cd "nginx-${NGINX_VERSION}"; \
    ./configure --with-compat --add-dynamic-module=../headers-more-nginx-module; \
    make modules

FROM nginx:1.27
COPY --from=headers-more /tmp/nginx-*/objs/ngx_http_headers_more_filter_module.so /usr/lib/nginx/modules/

# So vale para volume nginx_config novo: o Docker copia o conteudo de
# /etc/nginx da imagem para um volume vazio na primeira montagem. Num
# volume existente o nginx.conf do nginx-ui e preservado.
COPY nginx.conf /etc/nginx/nginx.conf
COPY 05-bindnet-layout.sh /docker-entrypoint.d/05-bindnet-layout.sh
# Migracao one-shot (servico nginx-migrate, antes do nginx): ver o script.
COPY bindnet-nginx-migrate.sh /usr/local/bin/bindnet-nginx-migrate
RUN chmod 0755 /docker-entrypoint.d/05-bindnet-layout.sh /usr/local/bin/bindnet-nginx-migrate \
 && mkdir -p /etc/nginx/sites-available /etc/nginx/sites-enabled /etc/nginx/streams-available /etc/nginx/streams-enabled /etc/nginx/ssl /etc/nginx/snippets \
 && rm -f /etc/nginx/conf.d/default.conf
