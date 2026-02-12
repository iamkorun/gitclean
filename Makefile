BINARY_NAME=gitclean
VERSION=$(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
COMMIT=$(shell git rev-parse --short HEAD 2>/dev/null || echo "none")
LDFLAGS=-s -w -X main.version=$(VERSION) -X main.commit=$(COMMIT)

.PHONY: build run clean test lint install

build:
	go build -ldflags "$(LDFLAGS)" -o $(BINARY_NAME) .

run: build
	./$(BINARY_NAME)

clean:
	rm -f $(BINARY_NAME)
	go clean

test:
	go test -race ./...

lint:
	go vet ./...
	golangci-lint run

install:
	go install -ldflags "$(LDFLAGS)" .

release:
	goreleaser release --clean
