# 合约生成：contract.yaml / codes.yaml 是事实源，生成物不得手改。
APPKIT_VERSION := $(shell GOWORK=off go list -mod=readonly -m -f '{{.Version}}' github.com/forgeplex/appkit)
APPKIT := GOWORK=off go run github.com/forgeplex/appkit/cmd/appkit@$(APPKIT_VERSION)

.PHONY: generate generate-check build
generate:
	$(APPKIT) gen contract -in catalogv1/contract.yaml -dir catalogv1
	$(APPKIT) gen contract -in directoryv2/contract.yaml -dir directoryv2
	$(APPKIT) gen contract -in sourcesv2/contract.yaml -dir sourcesv2
	$(APPKIT) gen contract -in groupsv2/contract.yaml -dir groupsv2
	$(APPKIT) gen errors -in catalogv1/codes.yaml -out catalogv1/codes.gen.go

generate-check:
	$(APPKIT) gen contract -check -in catalogv1/contract.yaml -dir catalogv1
	$(APPKIT) gen contract -check -in directoryv2/contract.yaml -dir directoryv2
	$(APPKIT) gen contract -check -in sourcesv2/contract.yaml -dir sourcesv2
	$(APPKIT) gen contract -check -in groupsv2/contract.yaml -dir groupsv2
	@set -eu; tmp=$$(mktemp -d); trap 'rm -rf "$$tmp"' EXIT; \
	 mkdir "$$tmp/catalogv1"; \
	 $(APPKIT) gen errors -in catalogv1/codes.yaml -out "$$tmp/catalogv1/codes.gen.go"; \
	 cmp "$$tmp/catalogv1/codes.gen.go" catalogv1/codes.gen.go

build:
	GOWORK=off go build ./... && GOWORK=off go vet ./...
