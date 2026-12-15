# =============================================================================
# Stage 1: Compilación del binario estático en Go
# =============================================================================
FROM golang:1.24-alpine AS builder

WORKDIR /src

RUN apk add --no-cache ca-certificates tzdata

# Aprovechar caché de capas descargando dependencias primero
COPY go.mod go.sum ./
RUN go mod download

# Copiar código fuente y compilar binario estático optimizado
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/gymmy-api .

# =============================================================================
# Stage 2: Imagen mínima de ejecución (Alpine + TLS + usuario sin privilegios)
# =============================================================================
FROM alpine:3.21

# ca-certificates es indispensable para TLS hacia MongoDB Atlas y Upstash Redis
RUN apk --no-cache add ca-certificates tzdata \
    && addgroup -S gymmy \
    && adduser -S gymmy -G gymmy

WORKDIR /app
COPY --from=builder /out/gymmy-api /app/gymmy-api

ENV GIN_MODE=release
ENV PORT=8080

USER gymmy
EXPOSE 8080

ENTRYPOINT ["/app/gymmy-api"]
