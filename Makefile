.PHONY: build test clean

build:
	go build -o bin/crplague ./cmd/crplague

test:
	go test ./...

clean:
	rm -rf bin

