.PHONY: run build tidy

run:
	go run ./cmd/device

build:
	go build -o bin/device ./cmd/device

tidy:
	go mod tidy
