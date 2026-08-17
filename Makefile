.PHONY: dev tidy clean check build

dev:
	go run ./cmd/server

tidy:
	go mod tidy

clean:
	rm -rf bin

check:
	go vet ./...
	gofmt -w .

build: bin/server bin/migrate

bin/server:
	go build -o bin/server ./cmd/server

bin/migrate:
	go build -o bin/migrate ./cmd/migrate
