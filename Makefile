.PHONY: build build-dev run run-dev dev watch watch-backend watch-frontend watch-worker watch-dns run-infra run-deploy run-service run-local run-all stop stop-infra stop-deploy stop-service stop-local stop-all publish republish dist check help

.DEFAULT_GOAL := up

.PHONY: up

up:
	@docker compose --env-file .env.main up --build -d

.PHONY: install-dev start-dev check-launcher

install-dev:
	@python3 ./scripts/desktop/install.py

start-dev:
	@python3 ./scripts/desktop/launcher.py

check-launcher:
	@python3 -m unittest discover -s scripts/desktop/tests -p '*_test.py'

# O kaxf reaproveita um binario ja feito: os instaladores compilam sempre antes.
.PHONY: install uninstall phone-direct remote-agent native-window desktop-build desktop-installer native-payload native-build native-installer windows-payload windows-installer

DESKTOP_PLATFORMS ?= linux-amd64,linux-arm64,windows-amd64,darwin-amd64,darwin-arm64

# Agente de controle remoto (Rust), que vai dentro do programa de PC.
remote-agent:
	@docker build --output services/bindnet-desktop/internal/remote/bin services/bindnet-remote

# Biblioteca da internet direta (Rust) para o app Android; traz o NDK, de vários GB.
phone-direct:
	@docker build -t bindnet-p2p-android services/bindnet-remote/p2p/android
	@mkdir -p services/bindnet-android/app/src/main/jniLibs
	@docker run --rm --user $$(id -u):$$(id -g) -e CARGO_HOME=/tmp/cargo -e CARGO_TARGET_DIR=/tmp/target \
		-v $(CURDIR)/services/bindnet-remote:/src:ro -v $(CURDIR)/services/bindnet-android/app/src/main/jniLibs:/out \
		bindnet-p2p-android sh p2p/android/build.sh /out

# Janela nativa do Windows (C#/WPF), que vai dentro do programa de PC desse sistema.
native-window:
	@docker build --output services/bindnet-desktop/internal/window/bin services/bindnet-desktop/native-window/windows

install: remote-agent
	@python3 ./scripts/desktop/deploy.py
	@kaxf bin install desktop --build --reinstall

uninstall:
	@kaxf bin uninstall desktop

desktop-build: remote-agent native-window
	@kaxf bin build desktop -p $(DESKTOP_PLATFORMS)

desktop-installer: desktop-build
	@kaxf bin installer desktop -p $(DESKTOP_PLATFORMS)

native-payload:
	@./scripts/native-payload.sh

native-build: remote-agent native-payload
	@kaxf bin build native -p linux-amd64

native-installer: native-build
	@kaxf bin installer native -p linux-amd64

windows-payload:
	@./scripts/windows-payload.sh

windows-installer: windows-payload
	@kaxf bin build native -p windows-amd64
	@kaxf bin installer native -p windows-amd64

build:
	@kaxf promote build

build-dev:
	@kaxf promote build --dev

run-dev: dev

dev:
	@kaxf promote dev

watch:
	@kaxf promote watch

watch-backend:
	@kaxf promote watch backend

watch-frontend:
	@kaxf promote watch frontend

watch-worker:
	@kaxf promote watch worker

watch-dns:
	@kaxf promote watch dns-provider

run:
	@kaxf promote run

run-infra:
	@kaxf promote run infra

run-deploy:
	@kaxf promote run deploy

run-service:
	@kaxf promote run service

run-local:
	@kaxf promote run service

run-all:
	@kaxf promote run *

stop:
	@kaxf promote stop

stop-infra:
	@kaxf promote stop infra

stop-deploy:
	@kaxf promote stop deploy

stop-service:
	@kaxf promote stop service

stop-local:
	@kaxf promote stop service

stop-all:
	@kaxf promote stop *

publish:
	@kaxf promote publish

republish:
	@kaxf promote republish

dist:
	@kaxf promote dist

check:
	@kaxf promote check all

.PHONY: check-structure

check-structure:
	@./scripts/check-structure.sh

help:
	@echo "Available targets:"
	@echo "  up (padrão)     - Compilar e iniciar com docker compose --env-file .env.main up --build -d"
	@echo "  install         - Implantar o Bindnet neste PC (Docker) e instalar o programa no menu"
	@echo "  uninstall       - Retirar o programa do menu (os servicos e os dados ficam)"
	@echo "  remote-agent    - Compilar o agente de controle remoto que vai dentro do programa de PC"
	@echo "  native-window   - Compilar a janela nativa do Windows que vai dentro do programa de PC"
	@echo "  desktop-build | desktop-installer - Programa de PC para Linux, Windows e macOS, em dist/"
	@echo "  native-build | native-installer   - Bindnet completo para Linux sem Docker, em dist/"
	@echo "  install-dev     - Instalar atalho do Bindnet no menu do Linux"
	@echo "  start-dev       - Validar, compilar e abrir admin.bindnet.local.com"
	@echo "  check-launcher  - Validar o launcher sem iniciar serviços reais"
	@echo "  dev             - Start dev stack through bin/promote"
	@echo "  watch           - Watch all configured dev services"
	@echo "  run             - Run main compose aggregator"
	@echo "  run-local       - Run service stack with local ports exposed"
	@echo "  run-infra       - Run infra only"
	@echo "  run-service     - Run Bindnet services"
	@echo "  run-deploy      - Run infra + services"
	@echo "  run-all         - Run all compose groups"
	@echo "  stop-all        - Stop all compose groups"
	@echo "  build           - Build images through bin/promote"
	@echo "  publish         - Publish images through bin/promote"
	@echo "  republish       - Republish images through bin/promote"
	@echo "  dist            - Flatten compose includes to deployment/"
	@echo "  check-structure - Listar ficheiros > 150 linhas e pastas > 10 ficheiros"
	@echo "  check           - Run promote prerequisite checks"
