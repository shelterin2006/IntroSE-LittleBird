#!/bin/sh
set -eu

API_PORT="${API_PORT:-8080}"

write_nginx_fullstack() {
  cat <<EOF > /etc/nginx/conf.d/default.conf
server {
    listen 80;
    server_name _;
    root /usr/share/nginx/html;
    index index.html;
    client_max_body_size 2m;

    gzip on;
    gzip_types text/plain text/css application/json application/javascript text/xml application/xml image/svg+xml;

    location = /health {
        access_log off;
        proxy_pass http://127.0.0.1:${API_PORT}/api/v1/health;
        proxy_http_version 1.1;
        proxy_set_header Host \$http_host;
    }

    location /api/ {
        proxy_pass http://127.0.0.1:${API_PORT};
        proxy_http_version 1.1;
        proxy_set_header Host \$http_host;
        proxy_set_header X-Real-IP \$remote_addr;
        proxy_set_header X-Forwarded-For \$proxy_add_x_forwarded_for;
    }

    location /media/ {
        proxy_pass http://127.0.0.1:${API_PORT};
        proxy_http_version 1.1;
        proxy_set_header Host \$http_host;
    }

    location /assets/ {
        expires 1y;
        add_header Cache-Control "public, immutable";
        try_files \$uri =404;
    }

    location = /index.html {
        add_header Cache-Control "no-cache";
    }

    location / {
        try_files \$uri \$uri/ /index.html;
    }
}
EOF
}

write_nginx_static_only() {
  cat <<'EOF' > /etc/nginx/conf.d/default.conf
server {
    listen 80;
    server_name _;
    root /usr/share/nginx/html;
    index index.html;

    gzip on;
    gzip_types text/plain text/css application/json application/javascript text/xml application/xml image/svg+xml;

    location = /health {
        access_log off;
        default_type text/plain;
        return 200 "ok\n";
    }

    location = /api/v1/auth/me {
        default_type application/json;
        return 401 '{"error":{"code":"unauthorized","message":"Sign in is required"}}';
    }

    location /api/ {
        default_type application/json;
        return 503 '{"error":{"code":"service_unavailable","message":"Backend API is unavailable because DATABASE_URL is not configured."}}';
    }

    location /assets/ {
        expires 1y;
        add_header Cache-Control "public, immutable";
        try_files $uri =404;
    }

    location = /index.html {
        add_header Cache-Control "no-cache";
    }

    location / {
        try_files $uri $uri/ /index.html;
    }
}
EOF
}

if [ -z "${DATABASE_URL:-}" ]; then
  echo "WARN: DATABASE_URL is not set. Serving Little Bird client UI in static mode; set DATABASE_URL to enable the Go API and PostgreSQL." >&2
  write_nginx_static_only
  exec nginx -g "daemon off;"
fi

echo "Running PostgreSQL migrations..."
attempt=1
until /usr/local/bin/littlebird-migrate; do
  if [ "$attempt" -ge 15 ]; then
    echo "ERROR: Database migration failed after 15 attempts." >&2
    exit 1
  fi
  echo "Waiting for PostgreSQL before migrating (attempt $attempt/15)..." >&2
  attempt=$((attempt + 1))
  sleep 2
done

echo "Provisioning Timed Mock Tests from imported exams..."
/usr/local/bin/littlebird-mockprovision -auto || echo "WARN: mockprovision skipped or failed; continuing startup." >&2

echo "Starting Little Bird Go API on 127.0.0.1:${API_PORT}..."
PORT="$API_PORT" /usr/local/bin/littlebird-api &
API_PID=$!

attempt=1
until wget -q --spider "http://127.0.0.1:${API_PORT}/api/v1/health" 2>/dev/null; do
  if ! kill -0 "$API_PID" 2>/dev/null; then
    echo "ERROR: littlebird-api exited unexpectedly during startup." >&2
    wait "$API_PID"
    exit 1
  fi
  if [ "$attempt" -ge 15 ]; then
    echo "ERROR: littlebird-api did not become healthy in time." >&2
    kill -TERM "$API_PID" 2>/dev/null || true
    exit 1
  fi
  attempt=$((attempt + 1))
  sleep 1
done

write_nginx_fullstack
nginx -g "daemon off;" &
NGINX_PID=$!

shutdown() {
  kill -TERM "$NGINX_PID" "$API_PID" 2>/dev/null || true
  wait "$NGINX_PID" 2>/dev/null || true
  wait "$API_PID" 2>/dev/null || true
  exit 0
}
trap shutdown TERM INT

while kill -0 "$API_PID" 2>/dev/null && kill -0 "$NGINX_PID" 2>/dev/null; do
  sleep 2
done

echo "ERROR: A core process exited unexpectedly; stopping container." >&2
kill -TERM "$NGINX_PID" "$API_PID" 2>/dev/null || true
wait 2>/dev/null || true
exit 1
