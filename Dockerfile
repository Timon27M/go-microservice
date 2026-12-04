# ---- Stage 1: сборка ----
FROM golang:1.27.4-alpine AS builder

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /out/app .

# ---- Stage 2: рантайм ----
# Минимальный образ — только бинарник + ca-certificates (для HTTPS к S3, если понадобится).
FROM alpine:3.20

RUN apk add --no-cache ca-certificates wget

WORKDIR /app
COPY --from=builder /out/app /app/app

EXPOSE 8080

# Healthcheck — пригодится в compose (depends_on: condition: service_healthy).
HEALTHCHECK --interval=5s --timeout=3s --start-period=5s --retries=10 \
  CMD wget -qO- http://localhost:8080/health || exit 1

ENTRYPOINT ["/app/app"]