# Build stage
FROM golang:1.21-alpine AS builder

WORKDIR /app

# Install dependencies for WebP support
RUN apk add --no-cache gcc musl-dev

# Copy go mod files
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Build the application
RUN CGO_ENABLED=1 GOOS=linux go build -a -installsuffix cgo -o webp-converter main.go

# Final stage
FROM alpine:latest

# Install ca-certificates for HTTPS requests
RUN apk --no-cache add ca-certificates

WORKDIR /root/

# Copy the binary from builder stage
COPY --from=builder /app/webp-converter .

# Expose port
EXPOSE 8080

# Set environment variables
ENV PORT=8080
ENV MAX_UPLOAD_SIZE=10

# Run the binary
CMD ["./webp-converter"]