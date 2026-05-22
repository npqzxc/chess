# Build stage
FROM golang:1.24-alpine AS builder

WORKDIR /app

# Install build dependencies for CGO (required by sqlite)
RUN apk add --no-cache gcc musl-dev

# Copy dependency management files
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Build the application with CGO enabled (for sqlite)
RUN CGO_ENABLED=1 GOOS=linux go build -o main .

# Final stage
FROM alpine:latest

# Install sqlite runtime dependencies
RUN apk add --no-cache sqlite-libs

WORKDIR /app
RUN mkdir -p data
COPY --from=builder /app/main .

EXPOSE 8000

CMD ["./main"]
