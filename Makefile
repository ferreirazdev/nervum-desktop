.PHONY: run dev build test generate clean

GOBIN := $(shell go env GOPATH)/bin
WAILS := $(GOBIN)/wails

.DEFAULT_GOAL := run

run: dev

# Hot-reload do frontend + backend Go, abre a janela do app automaticamente.
dev:
	$(WAILS) dev

# Gera o binário/.app distribuível em build/bin.
build:
	$(WAILS) build

test:
	go test ./...

# Regenera os bindings TS (frontend/wailsjs) após alterar métodos exportados
# de um service Go vinculado em main.go.
generate:
	$(WAILS) generate module

clean:
	rm -rf build/bin frontend/dist
