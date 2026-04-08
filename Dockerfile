# Stage 1: Build Go binary
FROM golang:1.25.0-bookworm AS go-builder
WORKDIR /build
COPY go.mod go.sum ./
RUN go mod download && go mod verify
COPY main.go ./
COPY internal/ ./internal/
RUN CGO_ENABLED=0 go build -o /run-app .

# Stage 2: Build Next.js frontend
FROM node:22-bookworm-slim AS frontend-builder
WORKDIR /build
COPY frontend/package.json frontend/package-lock.json ./
RUN npm ci
COPY frontend/ ./
RUN npm run build

# Stage 3: Get Litestream binary
FROM debian:bookworm-slim AS litestream
RUN apt-get update && apt-get install -y wget && \
    wget -q https://github.com/benbjohnson/litestream/releases/download/v0.3.13/litestream-v0.3.13-linux-amd64.deb && \
    dpkg -x litestream-v0.3.13-linux-amd64.deb /tmp/ls

# Stage 4: Final image
FROM node:22-bookworm-slim
RUN apt-get update && apt-get install -y ca-certificates && rm -rf /var/lib/apt/lists/*

WORKDIR /app

# Go binary
COPY --from=go-builder /run-app /usr/local/bin/run-app

# Litestream
COPY --from=litestream /tmp/ls/usr/bin/litestream /usr/local/bin/litestream

# Next.js standalone output
COPY --from=frontend-builder /build/.next/standalone /app/frontend
COPY --from=frontend-builder /build/.next/static /app/frontend/.next/static
COPY --from=frontend-builder /build/public /app/frontend/public

# Config files
COPY litestream.yml /app/litestream.yml
COPY start.sh /app/start.sh
RUN chmod +x /app/start.sh

EXPOSE 8090

ENV PORT=8090
ENV DATA_DIR=/data

CMD ["/app/start.sh"]
