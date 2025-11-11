.PHONY: run tidy build


run:
go run ./cmd/server


tidy:
go mod tidy


build:
GOOS=linux GOARCH=amd64 go build -o bin/go-service ./cmd/server