# syntax=docker/dockerfile:1

# ---- 构建阶段 ----
FROM --platform=$BUILDPLATFORM golang:1.22-alpine AS builder
ARG TARGETOS
ARG TARGETARCH
WORKDIR /src

# 先复制依赖清单以利用层缓存。
COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=${TARGETOS} GOARCH=${TARGETARCH} go build -o /out/fire-ledger-server ./cmd/server

# ---- 运行阶段 ----
FROM --platform=$BUILDPLATFORM alpine:3.19
RUN apk add --no-cache ca-certificates tzdata
WORKDIR /app
COPY --from=builder /out/fire-ledger-server /app/fire-ledger-server
COPY web /app/web

EXPOSE 8080
ENV ADDR=:8080 \
    DB_PATH=/app/data/fire-ledger.db \
    STATIC_DIR=/app/web

VOLUME ["/app/data"]
ENTRYPOINT ["/app/fire-ledger-server"]
