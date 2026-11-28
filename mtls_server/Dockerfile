# Step 1: Build binary using official Go image
FROM golang:1.26-alpine AS builder

WORKDIR /app

# Copy source directory
COPY mtls_server/ ./mtls_server/

WORKDIR /app/mtls_server
# Build static binary into a distinct filename (/app/grpc-server)
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-w -s" -o /app/mtls_server/binary .

# Step 2: Create minimal final image
FROM alpine:3.19

WORKDIR /app

# Copy the compiled executable file specifically
COPY --from=builder /app/mtls_server/binary /app/binary

# Expose gRPC port
EXPOSE 50051

# Run the binary file
ENTRYPOINT ["/app/binary"]