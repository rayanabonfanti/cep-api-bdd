.PHONY: all run test bdd smoke-test update-snapshots

all: test bdd ## Roda todos os testes: unitários, BDD e smoke (a API é iniciada e encerrada automaticamente)
	@echo "Iniciando API para smoke tests..."
	@go build -o /tmp/cep-api ./cmd/api && \
	/tmp/cep-api & sleep 2 && \
	go test -v ./cmd/smoke-test/ ; \
	EXIT=$$? ; kill $$(lsof -ti:8080) 2>/dev/null || true ; exit $$EXIT

run: ## Sobe a API localmente na porta 8080
	go run ./cmd/api

test: ## Roda os testes unitários das camadas internas
	go test -v -race ./internal/...

bdd: ## Roda os testes BDD com mock do ViaCEP (não requer app rodando)
	go test -v ./cmd/bdd/

smoke-test: ## Roda smoke tests contra a API real (requer: make run em outro terminal)
	go test -v -count=1 ./cmd/smoke-test/

update-snapshots: ## Regenera os snapshots BDD
	UPDATE_SNAPSHOTS=true go test -v ./cmd/bdd/
