BINARY := bin/pcopy
GO ?= go

.PHONY: build test check clean

build:
	$(GO) build -trimpath -ldflags="-s -w" -o $(BINARY) ./cmd/pcopy

test:
	$(GO) test ./...

check:
	$(GO) fmt ./...
	$(GO) vet ./...
	$(GO) test -race ./...

clean:
	$(GO) clean
	rm -f $(BINARY)
