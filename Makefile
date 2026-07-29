.PHONY: dev

dev:
	go run ./cmd/server

bin/server:
	go build -o bin/server ./cmd/server
