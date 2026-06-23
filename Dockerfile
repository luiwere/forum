# Builder stage
FROM golang:1.23-alpine AS builder

RUN apk add --no-cache gcc musl-dev build-base sqlite-dev git

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

ENV CGO_ENABLED=1 GOOS=linux
RUN go build -ldflags "-s -w" -o /app/main .

# Runtime stage
FROM alpine:3.18

RUN apk add --no-cache sqlite-libs tzdata ca-certificates

WORKDIR /app

COPY --from=builder /app/main ./
COPY --from=builder /app/templates ./templates
COPY --from=builder /app/static ./static
COPY --from=builder /app/database ./database
COPY entrypoint.sh ./
RUN chmod +x entrypoint.sh

RUN addgroup -S appgroup && adduser -S appuser -G appgroup \
    && chown -R appuser:appgroup /app

USER appuser

EXPOSE 8080
ENTRYPOINT ["./entrypoint.sh"]