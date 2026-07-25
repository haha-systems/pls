VERSION ?= 0.1.0
LDFLAGS := -X github.com/xiy/pls/internal/cli.Version=$(VERSION)

.PHONY: build install test tidy run

build:
	go build -ldflags "$(LDFLAGS)" -o bin/pls ./cmd/pls

install:
	go install -ldflags "$(LDFLAGS)" ./cmd/pls

test:
	go test ./...

tidy:
	go mod tidy

run: build
	./bin/pls .
