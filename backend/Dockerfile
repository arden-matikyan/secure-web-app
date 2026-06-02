# --- Build stage ---
FROM golang:1.23-alpine AS builder

# Install dependencies needed for building and testing (SQLite needs gcc)
RUN apk add --no-cache gcc musl-dev

WORKDIR /app

# Copy and download dependencies first (for caching)
COPY ./backend/go.mod ./backend/go.sum ./
RUN go mod download

# Copy the source code
COPY ./backend ./

# Build the binary (no tests here)
RUN go build -o legday main.go

# --- Runtime stage ---
FROM alpine:latest
WORKDIR /app

# Copy compiled binary and frontend assets
COPY --from=builder /app/legday .
COPY ./frontend ./frontend

RUN touch /app/suggestions.log
EXPOSE 8080
CMD ["./legday"]
