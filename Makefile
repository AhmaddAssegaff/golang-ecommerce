.PHONY: dev start build clean

dev:
	air

start: build
	./tmp/main

build:
	go build -o ./tmp/main ./cmd/api/main.go

clean:
	rm -rf ./tmp
