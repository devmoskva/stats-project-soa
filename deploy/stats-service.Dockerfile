FROM golang:1.22-alpine AS builder

WORKDIR /src

# Copy EVERYTHING — this is a single Go module that contains both
# services, so `go mod tidy` and `go build` need to see the whole tree
# to compute a correct module graph. (Yes, this defeats per-layer
# caching of dependencies. A multi-service monorepo with shared go.mod
# is the trade-off.)
COPY go.mod      ./
COPY go.sum*     ./
COPY proto       ./proto
COPY api-service ./api-service
COPY stats-service ./stats-service

# Populate go.sum from go.mod if it isn't already complete, then verify.
ENV GOTOOLCHAIN=local
RUN go mod tidy && go mod verify

# Build a static binary for just this service.
ENV CGO_ENABLED=0 GOOS=linux
RUN go build -trimpath -ldflags="-s -w" \
    -o /out/stats-service ./stats-service/cmd

# ---- runtime ----
FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=builder /out/stats-service /usr/local/bin/stats-service
USER nonroot:nonroot
EXPOSE 50051
ENTRYPOINT ["/usr/local/bin/stats-service"]
