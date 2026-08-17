.PHONY: help build run test test-race vet fmt tidy frontend-install frontend-test frontend-build docker-build clean

help:
	@echo "Pattern Asset Traceability & Color Scheme Platform — make targets"
	@echo "  build            — go build ./..."
	@echo "  run              — start backend (in-memory adapter)"
	@echo "  test             — go test ./..."
	@echo "  test-race        — go test -race ./..."
	@echo "  vet              — go vet ./..."
	@echo "  fmt              — gofmt -l -w ."
	@echo "  tidy             — go mod tidy"
	@echo "  frontend-install — npm ci (in web/)"
	@echo "  frontend-test    — vitest run"
	@echo "  frontend-build   — vue-tsc --noEmit && vite build"
	@echo "  docker-build     — build the runtime Docker image"
	@echo "  clean            — remove build artifacts"

build:
	go build ./...

run:
	go run ./cmd/server

test:
	go test ./...

test-race:
	go test -race ./...

vet:
	go vet ./...

fmt:
	gofmt -l -w .

tidy:
	go mod tidy

frontend-install:
	cd web && npm install

frontend-test:
	cd web && npx vitest run

frontend-build:
	cd web && npx vue-tsc --noEmit && npx vite build

docker-build:
	docker build -t pattern-platform:latest .

clean:
	rm -rf web/dist bin var
