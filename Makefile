.PHONY: build-server build-client run-server test migrate-up migrate-down

DB_URL=postgres://test:test@localhost:5432/test?sslmode=disable
GO_IMPORTS_BIN=$(shell go env GOPATH)/bin/goimports

# Build server
build-server:
	go build -o bin/server -ldflags "-X main.buildVersion=$(VERSION) -X main.buildDate=$(shell date -u +%Y-%m-%dT%H:%M:%S) -X main.buildCommit=$(shell git rev-parse HEAD)" ./cmd/server

# Build client
build-client:
	go build -o bin/client ./cmd/client

# Build all
build: build-server build-client

# Run server
run-server:
	./bin/server

# Run tests
test:
	go test -v -race -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html


# Run migrations up
migrate-up:
	migrate -path migrations -database "$(DATABASE_DSN)" up

# Run migrations down
migrate-down:
	migrate -path migrations -database "$(DATABASE_DSN)" down

# Clean binaries
clean:
	rm -rf bin/

# Install dependencies
deps:
	go mod download
	go mod tidy
