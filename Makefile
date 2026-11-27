.PHONY: dev start build clean

dev:
	air

start: build
	./tmp/main

build:
	go build -o ./tmp/main ./cmd/api/main.go

clean:
	rm -rf ./tmp

migrate-up_force:
	migrate -path ./migrations -database "url_koneksi_database_anda" force 1
