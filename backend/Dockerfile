
# Build stage
FROM golang:1.27-alpine AS builder

WORKDIR /app

# Copy dependency files
COPY go.mod go.sum ./

# Download dependencies
RUN go mod download

# Copy backend source code
COPY . .

# Build executable
RUN CGO_ENABLED=0 GOOS=linux go build -o server .

# Production stage
FROM alpine:3.22

WORKDIR /app

# Install CA certificates
RUN apk --no-cache add ca-certificates

# Copy executable and migrations
COPY --from=builder /app/server .
COPY --from=builder /app/migrations ./migrations

EXPOSE 8080

CMD ["./server"]
