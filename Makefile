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

.PHONY: deploy

# Implanta o Bindnet em Docker neste computador. Binários e instaladores: kaxf bin (kaxf.yml).
deploy:
	@python3 ./scripts/desktop/deploy.py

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
	@echo "  deploy          - Implantar o Bindnet neste PC (Docker)"
	@echo "  (binários)      - kaxf bin build|installer|install desktop|native; ver README.md"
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
