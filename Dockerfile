# Builder stage: compile the Go binary with CGO enabled for SQLite
FROM golang:1.25-alpine AS builder

# Install build dependencies (gcc, musl-dev, sqlite dev headers)
RUN apk add --no-cache gcc musl-dev build-base sqlite-dev git

WORKDIR /app

# Download dependencies first for better caching
COPY go.mod go.sum ./
RUN go mod download

# Copy application sources
COPY . .

# Build the binary with CGO enabled so sqlite driver can link to libsqlite3
ENV CGO_ENABLED=1 GOOS=linux GOARCH=amd64
RUN go build -ldflags "-s -w" -o /app/main .

# Runtime stage: minimal image with sqlite runtime libs
FROM alpine:3.18

# Install runtime dependencies (sqlite library and ca-certificates for HTTPS if needed)
RUN apk add --no-cache libgcc sqlite-libs tzdata ca-certificates

WORKDIR /app

# Copy the compiled binary and static assets/templates from builder
COPY --from=builder /app/main ./
COPY --from=builder /app/templates ./templates
COPY --from=builder /app/static ./static

# Include the database directory (schema.sql, etc.) and the SQLite DB packaged in the image
COPY --from=builder /app/database ./database
COPY --from=builder /app/forum.db ./forum.db

EXPOSE 8080

# Use a non-root user for better security (optional)
RUN addgroup -S appgroup && adduser -S appuser -G appgroup \
    && chown -R appuser:appgroup /app/forum.db /app/database
USER appuser

CMD ["./main"]
