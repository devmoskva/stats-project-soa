FROM golang:1.22-alpine AS builder

WORKDIR /src

# Copy everything — single-module monorepo; see stats-service.Dockerfile.
COPY go.mod      ./
COPY go.sum*     ./
COPY proto       ./proto
COPY api-service ./api-service
COPY stats-service ./stats-service

ENV GOTOOLCHAIN=local
RUN go mod tidy && go mod verify

ENV CGO_ENABLED=0 GOOS=linux
RUN go build -trimpath -ldflags="-s -w" \
    -o /out/api-service ./api-service/cmd

# ---- runtime ----
FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=builder /out/api-service /usr/local/bin/api-service
USER nonroot:nonroot
EXPOSE 8080
ENTRYPOINT ["/usr/local/bin/api-service"]
