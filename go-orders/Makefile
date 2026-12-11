.PHONY: run build test cover fmt vet swagger tidy check

run:
	go run ./cmd/api

build:
	go build ./...

test:
	go test ./...

cover:
	go test ./... -coverprofile=coverage.out
	go tool cover -func=coverage.out

fmt:
	gofmt -w .

vet:
	go vet ./...

# Regenerates docs/ (requires: go install github.com/swaggo/swag/cmd/swag@v1.16.4)
swagger:
	swag init -g cmd/api/main.go -o docs

tidy:
	go mod tidy

check: fmt vet test build
