.PHONY: test race fuzz lint fmt check build

test:
	go test ./...

race:
	go test -race ./...

fuzz:
	go test -run xxx -fuzz FuzzTransliterate -fuzztime 30s

fmt:
	gofmt -s -w .

lint:
	golangci-lint run

build:
	go build -o bin/romanize ./cmd/romanize

check: fmt
	go vet ./...
	$(MAKE) lint
	$(MAKE) race
