FROM node:22-alpine AS build
WORKDIR /src
COPY package.json ./
RUN npm install
COPY . .
RUN npm run build

FROM nginx:alpine
COPY --from=build /src/dist /usr/share/nginx/html
# Ficheiros criados com umask restritiva (600) chegavam assim à imagem e o
# nginx (utilizador nginx) devolvia 403 ao logótipo, ao manifest e ao sw.js.
RUN chmod -R a+rX /usr/share/nginx/html
COPY nginx.conf.template /etc/nginx/templates/default.conf.template
ENV FRONTEND_PORT=9090
ENV BACKEND_PORT=8090
# Escuta so no gateway da bridge "proxy" (zero exposicao no host).
ENV FRONTEND_LISTEN_ADDR=10.91.0.1
ENV BACKEND_HOST=10.91.0.1
