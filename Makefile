SHELL := /usr/bin/env bash
.SHELLFLAGS := -euo pipefail -c
.DEFAULT_GOAL := help

GO          ?= go
GOFLAGS     ?= -trimpath
LDFLAGS     ?= -s -w -X main.version=$(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
PKG_LIST    := ./apps/api/... ./services/billing/... ./services/compliance/... ./services/k8s-broker/... ./services/baremetal/... ./services/contracts/...

ENV         ?= dev
REGISTRY    ?= registry.vn-hn-1.scvn.local
TAG         ?= $(shell git rev-parse --short HEAD 2>/dev/null || echo dev)

SERVICES    := api billing compliance k8s-broker baremetal contracts

.PHONY: help
help: ## Show this help
	@awk 'BEGIN{FS=":.*##"; printf "Usage: make \033[36m<target>\033[0m\n\nTargets:\n"} \
	/^[a-zA-Z_./-]+:.*?##/ {printf "  \033[36m%-22s\033[0m %s\n", $$1, $$2}' $(MAKEFILE_LIST)

.PHONY: bootstrap
bootstrap: ## Install local dev toolchain
	@./scripts/bootstrap.sh

.PHONY: proto
proto: ## Regenerate protobuf / gRPC stubs
	cd packages/proto && buf generate

.PHONY: fmt
fmt: ## Format Go + frontend
	$(GO) fmt ./...
	cd apps/portal && pnpm format

.PHONY: lint
lint: ## Run linters
	golangci-lint run --timeout=5m $(PKG_LIST)
	cd apps/portal && pnpm lint

.PHONY: test
test: ## Run unit tests
	$(GO) test -race -count=1 -coverprofile=coverage.out $(PKG_LIST)
	cd apps/portal && pnpm test

.PHONY: integration
integration: ## Run integration tests against ephemeral docker stack
	$(GO) test -race -tags=integration -count=1 ./test/integration/...

.PHONY: migrate
migrate: ## Apply DB migrations (local)
	@./scripts/migrate.sh up

.PHONY: migrate-down
migrate-down: ## Roll back the latest migration
	@./scripts/migrate.sh down

.PHONY: build
build: $(addprefix build-,$(SERVICES)) ## Build all binaries

build-%: ## Build a single binary, e.g. make build-api
	@svc=$* ; \
	case $$svc in \
	  api) path=apps/api ;; \
	  *)   path=services/$$svc ;; \
	esac ; \
	echo "→ building $$svc from $$path" ; \
	$(GO) build $(GOFLAGS) -ldflags "$(LDFLAGS)" -o bin/$$svc $$path/cmd

.PHONY: docker
docker: $(addprefix docker-,$(SERVICES)) ## Build all container images

docker-%: ## Build container image for one service
	@svc=$* ; \
	case $$svc in \
	  api) path=apps/api ;; \
	  *)   path=services/$$svc ;; \
	esac ; \
	docker build -f $$path/Dockerfile -t $(REGISTRY)/$$svc:$(TAG) .

.PHONY: dev
dev: ## Start full local stack
	docker compose -f deploy/compose/docker-compose.yml --profile dev up --build

.PHONY: dev-down
dev-down: ## Tear down the local stack
	docker compose -f deploy/compose/docker-compose.yml down -v

.PHONY: deploy
deploy: ## Deploy via Helm to selected ENV (dc-hn / dc-hcm)
	helm upgrade --install sovereign-cloud infrastructure/helm/sovereign-cloud \
	  -f infrastructure/helm/sovereign-cloud/values-$(ENV).yaml \
	  --namespace sovereign-cloud --create-namespace

.PHONY: tf-plan tf-apply
tf-plan: ## terraform plan for ENV (dc-hn / dc-hcm)
	cd infrastructure/terraform/envs/$(ENV) && terraform init -upgrade && terraform plan

tf-apply: ## terraform apply for ENV (dc-hn / dc-hcm)
	cd infrastructure/terraform/envs/$(ENV) && terraform apply

.PHONY: security-scan
security-scan: ## Run trivy + gosec + grype against the workspace
	@./scripts/security-scan.sh

.PHONY: sbom
sbom: ## Generate SBOM artifacts
	@./scripts/sbom.sh

.PHONY: clean
clean: ## Remove build artifacts
	rm -rf bin/ dist/ coverage.out
	find . -type d -name '.next' -prune -exec rm -rf {} +
