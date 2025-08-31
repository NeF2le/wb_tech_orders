# syntax=docker/dockerfile:1.4
FROM golang:1.25-alpine AS builder
LABEL authors="nef1le"

WORKDIR /build

COPY orders_consumer/go.* ./orders_consumer/
COPY common/go.* ./common/

RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    go work init ./common ./orders_consumer && go mod download

COPY orders_consumer/ ./orders_consumer/
COPY common/ ./common/
COPY .env ./.env

RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    go build -o orders-consumer orders_consumer/cmd/main.go

FROM gcr.io/distroless/base-debian12 AS runner

WORKDIR /app

COPY --from=builder /build/.env ../.env
COPY --from=builder /build/orders-consumer .

CMD ["./orders-consumer"]