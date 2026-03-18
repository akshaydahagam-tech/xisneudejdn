# ---- Build Stage ----
FROM golang:1.21-alpine AS builder

# Install git for go module downloads
RUN apk add --no-cache git

WORKDIR /app

# Copy module files first to leverage layer caching
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Build a statically linked binary
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build \
    -ldflags="-w -s" \
    -o asset-api .

# ---- Final Stage ----
FROM alpine:3.19

# Add CA certificates for TLS
RUN apk add --no-cache ca-certificates tzdata

WORKDIR /app

# Copy the binary from the build stage
COPY --from=builder /app/asset-api .

# Fabric crypto material is mounted at runtime via Docker volume or env vars
# Expose the REST API port
EXPOSE 8080

# Environment variable defaults (override at runtime)
ENV PORT=8080 \
    MSP_ID=Org1MSP \
    CHANNEL_NAME=mychannel \
    CHAINCODE_NAME=basic \
    PEER_ENDPOINT=host.docker.internal:7051 \
    GATEWAY_PEER=peer0.org1.example.com

ENTRYPOINT ["./asset-api"]
