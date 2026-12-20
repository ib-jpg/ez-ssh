VERSION ?= $(shell git describe --tags --abbrev=0 2>/dev/null | sed 's/^v//' || echo 1.0.1)
BINARY  ?= ez-ssh
LDFLAGS  = -s -w -buildid= -X main.version=$(VERSION)

.PHONY: build build-tiny test install clean

## build: Lean static binary (stripped symbols, no debug info, no build ID)
build:
	CGO_ENABLED=0 go build -trimpath -ldflags="$(LDFLAGS)" -o $(BINARY) ./cmd/ez-ssh
	@ls -lh $(BINARY)

## build-tiny: Maximum compression (disables inlining + UPX LZMA if installed)
build-tiny:
	CGO_ENABLED=0 go build -trimpath -gcflags="all=-l" -ldflags="$(LDFLAGS)" -o $(BINARY) ./cmd/ez-ssh
	@echo "Before UPX: $$(du -h $(BINARY) | awk '{print $$1}')"
	@if command -v upx >/dev/null 2>&1; then \
		upx --best --lzma $(BINARY); \
		echo "After UPX:  $$(du -h $(BINARY) | awk '{print $$1}')"; \
	else \
		echo "Tip: install 'upx' to shrink the binary another ~65-70% (e.g. sudo pacman -S upx)"; \
	fi

## test: Run full unit test suite
test:
	go test ./...

## install: Build and install lean binary to ~/.local/bin
install:
	VERSION=$(VERSION) bash scripts/install.sh

## clean: Remove build artifacts
clean:
	rm -f $(BINARY)
	rm -rf dist
