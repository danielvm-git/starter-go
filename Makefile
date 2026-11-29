# Atalhos do dia a dia. Banco padrão: SQLite; os alvos *-mysql usam -tags mysql.
VERSION := $(shell cat VERSION)
LDFLAGS := -s -w -X github.com/danielvm-git/starter-go/internal/version.Version=$(VERSION)
IMAGE   ?= starter-go

.DEFAULT_GOAL := help
.PHONY: help run run-mysql build build-mysql test vet lint preflight tidy docker docker-mysql hooks clean

help: ## Lista os alvos
	@grep -E '^[a-z-]+:.*## ' $(MAKEFILE_LIST) | awk -F':.*## ' '{printf "  %-13s %s\n", $$1, $$2}'

run: ## Roda com SQLite em http://localhost:8080
	go run -ldflags "$(LDFLAGS)" ./cmd/starter

run-mysql: ## Sobe o app e um MySQL 8.4 com docker compose
	docker compose -f docker-compose.mysql.yml up --build

build: ## Compila bin/starter (SQLite)
	CGO_ENABLED=0 go build -trimpath -ldflags "$(LDFLAGS)" -o bin/starter ./cmd/starter

build-mysql: ## Compila bin/starter-mysql (-tags mysql)
	CGO_ENABLED=0 go build -trimpath -tags mysql -ldflags "$(LDFLAGS)" -o bin/starter-mysql ./cmd/starter

test: ## Testes nas duas variantes
	go test ./... -count=1 -timeout 120s
	go test -tags mysql ./... -count=1 -timeout 120s

vet: ## go vet nas duas variantes
	go vet ./...
	go vet -tags mysql ./...

lint: ## golangci-lint nas duas variantes
	golangci-lint run ./...
	golangci-lint run --build-tags mysql ./...

preflight: ## O mesmo que o CI roda (vet, lint, testes e build)
	bash scripts/preflight.sh

tidy: ## Atualiza go.mod e go.sum
	go mod tidy

docker: ## Imagem SQLite, rodando em http://localhost:8080
	docker build --build-arg DB=sqlite -t $(IMAGE):sqlite .
	docker run --rm -p 8080:8080 -v starter-data:/data $(IMAGE):sqlite

docker-mysql: ## Só gera a imagem MySQL (para rodar, use make run-mysql)
	docker build --build-arg DB=mysql -t $(IMAGE):mysql .

hooks: ## Ativa os git hooks do repositório
	git config core.hooksPath .githooks

clean: ## Apaga bin/
	rm -rf bin
