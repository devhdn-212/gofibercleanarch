# Build Stage
FROM golang:1.23-alpine AS builder

WORKDIR /app

# Install build dependencies if needed (e.g. gcc for CGO)
RUN apk add --no-cache git

COPY go.mod go.sum ./
RUN go mod download

COPY . .

# Build the application
RUN CGO_ENABLED=0 GOOS=linux go build -o app cmd/main.go

# Final Stage
FROM alpine:latest

WORKDIR /root/

# Install ca-certificates for HTTPS
RUN apk --no-cache add ca-certificates

# Copy binary from builder
COPY --from=builder /app/app .

# Copy necessary data files/folders
# Note: In production, you might want to mount these as volumes
COPY items.csv .
# Create uploads directory if it doesn't exist
RUN mkdir -p uploads
# Copy existing uploads if any (optional, usually this is a volume)
# COPY uploads ./uploads 
# We rely on volume mapping for uploads to persist

EXPOSE 3000

CMD ["./app"]
