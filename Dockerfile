# syntax=docker/dockerfile:1

# --- Stage 1: build the Vue frontend ---
FROM node:22-alpine AS web
WORKDIR /web
COPY web/package.json web/package-lock.json* ./
RUN npm install
COPY web/ ./
RUN npm run build

# --- Stage 2: build the Go backend (embeds the frontend) ---
FROM golang:1.25-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
COPY --from=web /web/dist ./web/dist
RUN CGO_ENABLED=0 go build -ldflags="-s -w" -o /out/moneynote ./cmd/server

# --- Stage 3: minimal runtime ---
FROM alpine:3.20
RUN apk add --no-cache tzdata wget ca-certificates
ENV TZ=Asia/Shanghai \
    DATA_DIR=/app/data
WORKDIR /app
COPY --from=build /out/moneynote /app/moneynote
EXPOSE 8080
VOLUME ["/app/data"]
HEALTHCHECK --interval=30s --timeout=5s --retries=3 \
  CMD wget -qO- http://localhost:8080/api/health || exit 1
ENTRYPOINT ["/app/moneynote"]
