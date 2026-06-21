FROM golang:1.22-alpine AS builder

# Install GCC and Musl-dev necessary for sql 
RUN apk add --no-cache gcc musl-dev

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

# Copy the rest of your application code source files
COPY . .

# Compile binary with CGO enabled for SQLite
RUN CGO_ENABLED=1 GOOS=linux go build -o main .

#use minimla image
FROM alpine:latest  

WORKDIR /app

# Copy the compiled application from the builder step
COPY --from=builder /app/main .

# Copy your frontend static assets and HTML templates folders
COPY --from=builder /app/templates ./templates
COPY --from=builder /app/static ./static

# Expose your server port (matching http.ListenAndServe(":8080"))
EXPOSE 8080

# Launch your forum server application
CMD ["./main"]
