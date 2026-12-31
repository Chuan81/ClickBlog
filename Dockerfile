FROM node:24-alpine AS web
WORKDIR /web
COPY web/package*.json ./
RUN npm ci
COPY web/ ./
RUN npm run build

FROM golang:1.26-alpine AS server
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /clickblog .

FROM python:3.13-slim
WORKDIR /app
RUN mkdir -p /data/live/uploads /backups \
    && chown -R 10001:10001 /data /backups \
    && ln -s /data/live/uploads uploads
COPY --from=web /web/dist ./web/dist
COPY --from=server /clickblog /app/clickblog
COPY scripts/backup.py scripts/restore.py ./scripts/
ENV ADDR=:8080 SQLITE_PATH=/data/live/clickblog.db UPLOAD_DIR=/data/live/uploads \
    GIN_MODE=release PYTHONDONTWRITEBYTECODE=1 PYTHONUNBUFFERED=1
USER 10001:10001
EXPOSE 8080
STOPSIGNAL SIGINT
HEALTHCHECK --interval=30s --timeout=5s --start-period=10s --retries=3 \
    CMD ["python", "-c", "import urllib.request as u; u.urlopen('http://127.0.0.1:8080/healthz',timeout=3).close()"]
CMD ["python", "scripts/backup.py", "serve"]
