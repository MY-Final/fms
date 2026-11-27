.PHONY: run build test integration-test migrate vet tidy

run:
	go run ./cmd/api

build:
	go build -trimpath -ldflags="-s -w" -o bin/fms ./cmd/api

test:
	go test ./...

integration-test:
	go test -tags=integration ./test/integration/...

migrate:
	go run ./cmd/api migrate

vet:
	go vet ./...

tidy:
	go mod tidy
