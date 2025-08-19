FROM golang:1.24.4 AS builder

WORKDIR /app

# Copy go.mod and go.sum first
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .
COPY  .env .

# Build statically linked binary for Linux
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o myapp .

# Step 2: Run in a minimal image
FROM alpine:latest

WORKDIR /root/
COPY --from=builder /app/myapp .
COPY --from=builder /app/.env .
# Ensure it has execution permission
RUN chmod +x myapp

EXPOSE 8080
CMD ["./myapp"]
