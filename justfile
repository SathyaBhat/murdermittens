set dotenv-load := true

default:
    @just --list

build:
    go build -o murdermittens .

test:
    go test ./...

test-verbose:
    go test -v ./...

run: build
    ./murdermittens

docker-build-push:
    docker build -t murdermittens:latest .
    docker tag murdermittens:latest ghcr.io/sathyabhat/murdermittens:latest
    docker push ghcr.io/sathyabhat/murdermittens:latest
