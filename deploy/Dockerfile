# syntax=docker/dockerfile:1

# ---- Stage 1: build the Vue frontend (Node is only used at build time) ----
FROM node:22-alpine AS web-builder
WORKDIR /src
COPY package.json package-lock.json ./
RUN npm ci
COPY client ./client
RUN ./node_modules/.bin/vite build --config client/vite.config.ts

# ---- Stage 2: build the Go API binary ----
FROM golang:1.24-alpine AS go-builder
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY server ./server
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/campus-fellow ./server/cmd/server

# ---- Stage 3: minimal runtime image (no Node.js) ----
FROM alpine:3.20
RUN apk add --no-cache ca-certificates tzdata \
    && addgroup -S app && adduser -S app -G app
WORKDIR /app
COPY --from=go-builder /out/campus-fellow /app/campus-fellow
COPY --from=web-builder /src/client/dist /app/client/dist
RUN mkdir -p /app/server/uploads && chown -R app:app /app
USER app
EXPOSE 3001
ENV PORT=3001 \
    CLIENT_DIST_DIR=/app/client/dist \
    UPLOAD_DIR=/app/server/uploads
ENTRYPOINT ["/app/campus-fellow"]
