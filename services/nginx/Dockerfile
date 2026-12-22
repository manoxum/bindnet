# Nginx de borda do Bindnet: unico servico que publica portas no host
# (80/443). Substitui o antigo nginx-ui (uozi/nginx-ui), que embutia este
# mesmo nginx oficial (Debian) + uma UI propria; a gestao dos sites agora e
# feita pelo painel do Bindnet (https://nginx.local.com) e pelo KaxaFirme.
#
# Debian (nao alpine) de proposito: e a mesma base do nginx-ui, entao o
# nginx.conf ja existente no volume nginx_config (user nginx,
# sites-enabled, streams-enabled) continua valido sem migracao.
FROM nginx:1.27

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
