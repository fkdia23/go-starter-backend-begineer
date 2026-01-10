.PHONY: run build swagger migrate clean

run:
	go run cmd/api/main.go

build:
	go build -o bin/api cmd/api/main.go

swagger:
	swag init -g cmd/api/main.go -o docs

migrate:
	go run cmd/api/main.go migrate

test:
	go test -v ./...

clean:
	rm -rf bin/ docs/

install:
	go mod download
	go install github.com/swaggo/swag/cmd/swag@latest