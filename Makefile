PREFIX ?= $(HOME)/.local
BINDIR ?= $(PREFIX)/bin
BIN_NAME := cnab-lsp

.PHONY: all build test bench vet install clean check-examples wasm

all: build

build:
	cd server && go build -trimpath -ldflags="-s -w" -o ../bin/$(BIN_NAME) ./cmd/cnab-lsp

vet:
	cd server && go vet ./...

test: vet
	cd server && go test -v -race ./...

bench:
	cd server && go test -bench=. -benchmem -run=^$$ ./internal/lsp/...

install: build
	install -d "$(BINDIR)"
	install -m 0755 bin/$(BIN_NAME) "$(BINDIR)/$(BIN_NAME)"
	@echo "Instalado em $(BINDIR)/$(BIN_NAME)"

check-examples: build
	@for f in examples/*.rem examples/*.ret; do \
		echo "--- $$f ---"; \
		./bin/$(BIN_NAME) summary "$$f" || true; \
	done

wasm:
	cargo build --release --target wasm32-wasip2

clean:
	rm -rf bin target
