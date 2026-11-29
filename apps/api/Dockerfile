# Stage 1: Compile standalone Go API binary
FROM golang:1.23-bookworm AS go-builder
WORKDIR /build
COPY apps/api/go.mod apps/api/go.sum ./
RUN go mod download
COPY apps/api/ ./
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /animora-api ./cmd/server

# Stage 2: Runtime image with Node 22 + Chromium + FFmpeg for Headless 1080p MP4 Rendering
FROM node:22-bookworm-slim
RUN apt-get update && apt-get install -y --no-install-recommends \
    chromium \
    ffmpeg \
    ca-certificates \
    fonts-liberation \
    && rm -rf /var/lib/apt/lists/*

WORKDIR /workspace
COPY package.json ./
COPY packages/video-engine ./packages/video-engine
RUN npm --prefix packages/video-engine install --omit=dev

COPY --from=go-builder /animora-api /workspace/apps/api/bin/animora-api
RUN mkdir -p /workspace/apps/web/data/renders

ENV GO_ENV=production
ENV GO_API_PORT=8080
ENV ANIMORA_DB_PATH=/workspace/apps/web/data/animora-studio.sqlite
EXPOSE 8080

CMD ["/workspace/apps/api/bin/animora-api"]
