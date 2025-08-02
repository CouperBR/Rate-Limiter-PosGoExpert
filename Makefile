.PHONY: help build run test docker-up docker-down clean install

# Variáveis
BINARY_NAME=rate-limiter
MAIN_PATH=cmd/server/main.go
TEST_PATH=cmd/test/main.go

help: ## Mostra ajuda
	@echo "Comandos disponíveis:"
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-15s\033[0m %s\n", $$1, $$2}'

install: ## Instala dependências
	go mod tidy
	go mod download

build: ## Compila aplicação
	go build -o $(BINARY_NAME) $(MAIN_PATH)

run: ## Executa aplicação localmente
	go run $(MAIN_PATH)

test: ## Executa testes unitários
	go test -v ./...

test-race: ## Executa testes com detecção de race conditions
	go test -race -v ./...

test-client: ## Executa cliente de teste (servidor deve estar rodando)
	go run $(TEST_PATH)

docker-up: ## Inicia serviços com Docker Compose
	docker-compose up -d

docker-build: ## Constrói imagem Docker
	docker-compose build

docker-logs: ## Mostra logs dos containers
	docker-compose logs -f

docker-down: ## Para todos os serviços
	docker-compose down

docker-clean: ## Remove containers, networks e volumes
	docker-compose down -v --remove-orphans
	docker system prune -f

redis-cli: ## Conecta ao Redis CLI
	docker exec -it rate-limiter-redis redis-cli

health: ## Verifica saúde da aplicação
	@curl -f http://localhost:8080/health || echo "Aplicação não está rodando"

load-test: ## Executa teste de carga simples
	@echo "Testando limite por IP..."
	@for i in $$(seq 1 15); do \
		echo -n "Requisição $$i: "; \
		curl -w "%{http_code}\n" -o /dev/null -s http://localhost:8080/ || echo "Erro"; \
		sleep 0.1; \
	done

load-test-token: ## Executa teste de carga com token
	@echo "Testando limite por token abc123..."
	@for i in $$(seq 1 15); do \
		echo -n "Requisição $$i: "; \
		curl -H "API_KEY: abc123" -w "%{http_code}\n" -o /dev/null -s http://localhost:8080/ || echo "Erro"; \
		sleep 0.1; \
	done

clean: ## Remove binários e arquivos temporários
	rm -f $(BINARY_NAME)
	go clean -cache
	go clean -modcache

fmt: ## Formata código
	go fmt ./...

lint: ## Executa linter
	golangci-lint run

deps: ## Atualiza dependências
	go get -u ./...
	go mod tidy

dev: docker-up ## Ambiente de desenvolvimento (inicia Redis e aplicação)
	@echo "Aguardando Redis iniciar..."
	@sleep 3
	@make run

production: ## Build para produção
	CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -ldflags '-extldflags "-static"' -o $(BINARY_NAME) $(MAIN_PATH)
