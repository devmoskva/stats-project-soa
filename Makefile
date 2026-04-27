.PHONY: proto build test test-cover lint tidy up up-detached down logs seed clean

# ===============================================================
# All Go commands run inside a throwaway golang:1.22 container so
# you don't need Go installed on the host. The project directory
# is mounted read/write; the module cache is persisted in a named
# volume so repeat runs are fast.
# ===============================================================

GO_IMAGE     := golang:1.22
PROTO_IMAGE  := namely/protoc-all:1.51_2
MOD_VOLUME   := stats-project-gomodcache
BUILD_VOLUME := stats-project-gobuildcache

# Base `docker run` for Go: mount source at /src, persist caches.
GO_RUN = docker run --rm \
	-v $(CURDIR):/src \
	-v $(MOD_VOLUME):/go/pkg/mod \
	-v $(BUILD_VOLUME):/root/.cache/go-build \
	-w /src \
	$(GO_IMAGE)

# ---- Proto generation ----
# Uses a prebuilt image that bundles protoc + protoc-gen-go + protoc-gen-go-grpc
# so you don't need them on the host either.
proto:
	docker run --rm -v $(CURDIR):/src -w /src $(PROTO_IMAGE) \
		protoc --go_out=. --go_opt=paths=source_relative \
		       --go-grpc_out=. --go-grpc_opt=paths=source_relative \
		       proto/stats.proto

# ---- Go (inside container) ----
tidy:
	$(GO_RUN) go mod tidy

build:
	$(GO_RUN) go build ./...

test:
	$(GO_RUN) go test -race -count=1 ./...

test-cover:
	$(GO_RUN) go test -race -count=1 -cover ./...

lint:
	$(GO_RUN) go vet ./...

# ---- Docker Compose ----
up:
	docker compose up --build

up-detached:
	docker compose up --build -d

down:
	docker compose down -v

logs:
	docker compose logs -f stats-service api-service

# ---- Manual testing ----
seed:
	./scripts/seed.sh

# ---- Housekeeping ----
clean:
	docker compose down -v || true
	docker volume rm $(MOD_VOLUME) $(BUILD_VOLUME) 2>/dev/null || true
