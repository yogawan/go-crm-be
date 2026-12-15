# ---- Build stage ----
FROM golang:1.27 AS builder

# go.mod memakai go 1.27.5, pastikan toolchain boleh di-download bila image lebih lama
ENV GOTOOLCHAIN=auto
ENV CGO_ENABLED=0

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN go build -trimpath -ldflags="-s -w" -o /out/server ./cmd/server

# ---- Runtime stage ----
FROM alpine:3.22

# ca-certificates wajib untuk TLS ke Neon / Postgres
RUN apk add --no-cache ca-certificates tzdata \
    && adduser -D -u 10001 app

WORKDIR /app
COPY --from=builder /out/server /app/server

USER app
EXPOSE 8080
ENTRYPOINT ["/app/server"]
