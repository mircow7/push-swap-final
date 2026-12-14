.PHONY: all build test e2e clean

all: build

build:
	go build -o push-swap ./cmd/push-swap
	go build -o checker ./cmd/checker

test:
	go test ./...

e2e: build
	./scripts/e2e.sh

clean:
	rm -f push-swap checker
