# Stage 1: Build React + Vite + Phaser 4 client (src/client)
FROM node:24.22.2-alpine AS client-builder

WORKDIR /app

RUN test "$(node --version)" = "v24.22.2"

COPY src/client/package.json src/client/package-lock.json ./
RUN npm ci

COPY src/client/ ./
RUN npm run build

# Stage 2: Build Go API server and PostgreSQL migrator (src/server + src/database)
FROM golang:1.27.5-bookworm AS server-builder

RUN test "$(go version | awk '{print $3}')" = "go1.27.5"

WORKDIR /src

COPY src/go.mod src/go.sum ./
RUN go mod download

COPY src/database ./database
COPY src/server ./server

RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/littlebird-api ./server/cmd/api \
  && CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/littlebird-migrate ./server/cmd/migrate \
  && CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/seedfg07dev ./server/cmd/seedfg07dev \
  && CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/littlebird-mockprovision ./server/cmd/mockprovision

# Stage 3: Production runtime (Nginx on port 80 + Go API proxy when DATABASE_URL is configured)
FROM nginx:alpine AS runtime

# Apply Alpine security fixes published after the Nginx image was built.
RUN apk upgrade --no-cache

WORKDIR /usr/share/nginx/html

RUN rm -rf ./*
COPY --from=client-builder /app/dist ./
COPY --from=server-builder /out/littlebird-api /usr/local/bin/littlebird-api
COPY --from=server-builder /out/littlebird-migrate /usr/local/bin/littlebird-migrate
COPY --from=server-builder /out/seedfg07dev /usr/local/bin/seedfg07dev
COPY src/database/dev/fg07/staging-quest.example.json /usr/local/share/littlebird/staging-quest.example.json
COPY --from=server-builder /out/littlebird-mockprovision /usr/local/bin/littlebird-mockprovision
COPY docker/entrypoint.sh /usr/local/bin/littlebird-entrypoint.sh
RUN chmod +x /usr/local/bin/littlebird-entrypoint.sh

EXPOSE 80

HEALTHCHECK --interval=30s --timeout=3s --retries=3 \
  CMD wget --quiet --tries=1 --spider http://127.0.0.1/health || exit 1

ENTRYPOINT ["/usr/local/bin/littlebird-entrypoint.sh"]
