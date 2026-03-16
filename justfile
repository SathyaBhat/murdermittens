set dotenv-load := true

default:
    @just --list

build:
    go build -o kittybutt .

run: build
    ./kittybutt

docker-build-push:
    docker build -t kittybutt:latest .
    docker tag kittybutt:latest ghcr.io/sathyabhat/kittybutt:latest
    docker push ghcr.io/sathyabhat/kittybutt:latest
