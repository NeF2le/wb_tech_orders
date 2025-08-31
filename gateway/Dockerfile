# syntax=docker/dockerfile:1.4
FROM golang:1.25-alpine AS builder
LABEL authors="nef1le"

WORKDIR /build

COPY gateway/go.* ./gateway/
COPY common/go.* ./common/

RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    go work init ./common ./gateway && go mod download

COPY gateway/ ./gateway/
COPY common/ ./common/
COPY .env ./.env

RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    go build -o gateway-service gateway/cmd/main.go

FROM gcr.io/distroless/base-debian12 AS runner

WORKDIR /app

COPY --from=builder /build/.env ../.env
COPY --from=builder /build/gateway-service .
COPY --from=builder /build/gateway/web ./web

CMD ["./gateway-service"]