# Stage 1: Build React + Vite frontend
FROM --platform=$BUILDPLATFORM node:22-alpine AS frontend-builder
WORKDIR /app/frontend
COPY frontend/package.json frontend/package-lock.json* ./
RUN npm ci || npm install
COPY frontend/ ./
RUN npm run build

# Stage 2: Build single Go binary with embedded frontend
FROM --platform=$BUILDPLATFORM golang:1.24-alpine AS backend-builder
ARG TARGETOS=linux
ARG TARGETARCH
WORKDIR /app
COPY go.mod ./
COPY cmd/ ./cmd/
COPY internal/ ./internal/
COPY web/ ./web/
COPY --from=frontend-builder /app/web/dist ./web/dist
RUN CGO_ENABLED=0 GOOS=${TARGETOS} GOARCH=${TARGETARCH} go build -ldflags="-s -w" -o /liuyao-server ./cmd/server

# Stage 3: Minimal runtime image with East-8 timezone data
FROM alpine:3.21
RUN apk add --no-cache tzdata ca-certificates \
    && adduser -D -u 10001 appuser
ENV TZ=Asia/Shanghai \
    PROTOCOL=http \
    PORT=8080 \
    LISTEN_ADDR= \
    SSL_CERT_FILE= \
    SSL_KEY_FILE= \
    AUTO_OPEN_BROWSER=false

WORKDIR /app
COPY --from=backend-builder /liuyao-server /app/liuyao-server
USER appuser

EXPOSE 8080 8443
ENTRYPOINT ["/app/liuyao-server"]
