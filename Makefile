.PHONY: ui-install ui-build build-go build test docker-build

ui-install:
	cd ui && bun install

ui-build: ui-install
	cd ui && bun run build

ui-serve:
	cd ui && bun run dev

build-go:
	mkdir -p bin
	go build -o bin/anonymizer ./cmd/anonymizer

go-serve:
	go run ./cmd/anonymizer

# UI build output is consumed by the UI Docker image or adapter-node run, not by Go.
build: ui-build build-go

test:
	go test ./...

docker-build:
	docker build -t ainym:api --target runtime .
	docker build -t ainym:ui --target ui-runtime .
