# 合约生成：contract.yaml / codes.yaml 是事实源，生成物不得手改。
APPKIT ?= GOWORK=off go run github.com/forgeplex/appkit/cmd/appkit@v0.23.0

.PHONY: generate generate-check build
generate:
	$(APPKIT) gen contract -in catalogv1/contract.yaml -dir catalogv1
	$(APPKIT) gen errors -in catalogv1/codes.yaml -out catalogv1/codes.gen.go

generate-check:
	$(APPKIT) gen contract -check -in catalogv1/contract.yaml -dir catalogv1
	@set -eu; tmp=$$(mktemp -d); trap 'rm -rf "$$tmp"' EXIT; \
	 mkdir "$$tmp/catalogv1"; \
	 $(APPKIT) gen errors -in catalogv1/codes.yaml -out "$$tmp/catalogv1/codes.gen.go"; \
	 cmp "$$tmp/catalogv1/codes.gen.go" catalogv1/codes.gen.go

build:
	GOWORK=off go build ./... && GOWORK=off go vet ./...
