# Stage 1: Builder
FROM golang:1.24-alpine AS builder

WORKDIR /app

# Install build dependencies if needed (e.g., build-base for CGO)
# SQLite requires CGO, so we need gcc/musl-dev
RUN apk add --no-cache gcc musl-dev

COPY go.mod go.sum ./
RUN go mod download

COPY . .

# Build Server
RUN go build -o server ./cmd/server/main.go

# Build Task MCP
RUN go build -o task-mcp ./cmd/task-mcp/main.go

# Stage 2: Runner
FROM alpine:latest

WORKDIR /app

# Install Runtime Dependencies
# - libstdc++ for general compat
# - nodejs & npm for Filesystem MCP (via npx)
RUN apk add --no-cache libstdc++ nodejs npm

# Copy Binaries from Builder
COPY --from=builder /app/server .
COPY --from=builder /app/task-mcp .

# Copy Static Assets
COPY web/ web/

# Expose Port
EXPOSE 8080

# Environment variables should be passed at runtime using -e
# ENV GEMINI_API_KEY=""

# Database file volume (optional, usually bind mounted)
VOLUME /app/data

# Run Server
CMD ["./server"]
