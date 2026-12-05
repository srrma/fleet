# syntax=docker/dockerfile:1

FROM node:24-slim AS web
WORKDIR /app
COPY package.json package-lock.json ./
RUN npm ci
COPY vite.config.ts tsconfig.json ./
COPY resources ./resources
COPY public ./public
RUN npm run build

FROM golang:1.27-bookworm AS go
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -o /out/fleet .

FROM debian:bookworm-slim
RUN apt-get update \
    && apt-get install -y --no-install-recommends ca-certificates tzdata \
    && rm -rf /var/lib/apt/lists/*
WORKDIR /app
COPY .env.example ./
COPY --from=web /app/public ./public
COPY --from=go /out/fleet ./fleet
COPY storage ./storage
COPY docker-entrypoint.sh /usr/local/bin/docker-entrypoint.sh
RUN chmod +x /usr/local/bin/docker-entrypoint.sh && mkdir -p /data
ENV SERVER_HOST=0.0.0.0 \
    SERVER_PORT=8090 \
    DATABASE_URL=sqlite:///data/fleet.db \
    APP_ENV=production \
    APP_DEBUG=false
EXPOSE 8090
VOLUME ["/data"]
ENTRYPOINT ["/usr/local/bin/docker-entrypoint.sh"]
CMD ["./fleet", "serve"]
