#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT_DIR"

for env_file in "$ROOT_DIR/.env.deploy" "$ROOT_DIR/.env.deploy.local"; do
  if [[ -f "$env_file" ]]; then
    set -a
    # shellcheck disable=SC1090
    source "$env_file"
    set +a
  fi
done

DEPLOY_HOST="${DEPLOY_HOST:-}"
DEPLOY_DIR="${DEPLOY_DIR:-}"
DEPLOY_BIN_NAME="${DEPLOY_BIN_NAME:-sorak}"
DEPLOY_PM2_APP="${DEPLOY_PM2_APP:-sorak}"
DEPLOY_PORT="${DEPLOY_PORT:-1039}"
DEPLOY_OS="${DEPLOY_OS:-linux}"
DEPLOY_ARCH="${DEPLOY_ARCH:-amd64}"
DEPLOY_HEALTH_URL="${DEPLOY_HEALTH_URL:-}"
DEPLOY_DEMO_RESET="${DEPLOY_DEMO_RESET:-false}"
SKIP_TEST=0
RUN_SEED=0

usage() {
  cat <<EOF
Usage: $(basename "$0") [options]

Build frontend + cross-compile Go binary, upload via scp, siapkan .env/ecosystem/migrasi, swap binary, dan start/restart PM2.
Konfigurasi otomatis dibaca dari .env.deploy / .env.deploy.local atau environment variable.

Options:
  --host <ssh-host>      SSH host target (env: DEPLOY_HOST)
  --dir <remote-dir>     Direktori aplikasi di server (env: DEPLOY_DIR)
  --app <pm2-name>       Nama proses PM2 (default: sorak, env: DEPLOY_PM2_APP)
  --bin <binary-name>    Nama file binary (default: sorak, env: DEPLOY_BIN_NAME)
  --port <port>          Port HTTP aplikasi (default: 1039, env: DEPLOY_PORT)
  --os <goos>            Target GOOS (default: linux, env: DEPLOY_OS)
  --arch <goarch>        Target GOARCH (default: amd64, env: DEPLOY_ARCH)
  --url <health-url>     URL verifikasi HTTP setelah restart (env: DEPLOY_HEALTH_URL)
  --demo                 Aktifkan mode demo (DEMO_RESET=true + PM2 scheduler reset jam 00:00 WIB)
  --no-demo              Nonaktifkan mode demo
  --seed                 Paksa jalankan db:seed --force (otomatis jalan jika database belum ada)
  --skip-test            Lewati 'make test' sebelum build
  -h, --help             Tampilkan bantuan ini
EOF
}

while [[ $# -gt 0 ]]; do
  case "$1" in
    --host)       DEPLOY_HOST="$2"; shift 2 ;;
    --dir)        DEPLOY_DIR="$2"; shift 2 ;;
    --app)        DEPLOY_PM2_APP="$2"; shift 2 ;;
    --bin)        DEPLOY_BIN_NAME="$2"; shift 2 ;;
    --port)       DEPLOY_PORT="$2"; shift 2 ;;
    --os)         DEPLOY_OS="$2"; shift 2 ;;
    --arch)       DEPLOY_ARCH="$2"; shift 2 ;;
    --url)        DEPLOY_HEALTH_URL="$2"; shift 2 ;;
    --demo)       DEPLOY_DEMO_RESET="true"; shift ;;
    --no-demo)    DEPLOY_DEMO_RESET="false"; shift ;;
    --seed)       RUN_SEED=1; shift ;;
    --skip-test)  SKIP_TEST=1; shift ;;
    -h|--help)    usage; exit 0 ;;
    *)            echo "Opsi tidak dikenal: $1" >&2; usage; exit 1 ;;
  esac
done

if [[ -z "$DEPLOY_HOST" || -z "$DEPLOY_DIR" ]]; then
  echo "Error: DEPLOY_HOST dan DEPLOY_DIR wajib diisi (lihat scripts/deploy.env.example)." >&2
  exit 1
fi

case "$(printf '%s' "$DEPLOY_DEMO_RESET" | tr '[:upper:]' '[:lower:]')" in
  1|true|yes) DEPLOY_DEMO_RESET="true" ;;
  *)          DEPLOY_DEMO_RESET="false" ;;
esac

OUT_BIN="dist/${DEPLOY_BIN_NAME}-${DEPLOY_OS}-${DEPLOY_ARCH}"

if [[ "$SKIP_TEST" -eq 0 ]]; then
  echo "==> [1/5] Menjalankan test (make test)..."
  make test
else
  echo "==> [1/5] Test dilewati (--skip-test)."
fi

echo "==> [2/5] Build frontend & cross-compile ${DEPLOY_OS}/${DEPLOY_ARCH}..."
make build-frontend
mkdir -p dist
(cd backend && GOOS="$DEPLOY_OS" GOARCH="$DEPLOY_ARCH" CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o "../${OUT_BIN}" .)

echo "==> [3/5] Upload binary & .env.example ke ${DEPLOY_HOST}:${DEPLOY_DIR}..."
ssh -o BatchMode=yes "$DEPLOY_HOST" "mkdir -p '$DEPLOY_DIR' '$DEPLOY_DIR/storage'"
scp -o BatchMode=yes "$OUT_BIN" "${DEPLOY_HOST}:${DEPLOY_DIR}/${DEPLOY_BIN_NAME}.new"
scp -o BatchMode=yes "backend/.env.example" "${DEPLOY_HOST}:${DEPLOY_DIR}/.env.example"

echo "==> [4/5] Setup .env / migrasi, swap binary & start/restart PM2 (${DEPLOY_PM2_APP}:${DEPLOY_PORT}, demo=${DEPLOY_DEMO_RESET})..."
ssh -o BatchMode=yes "$DEPLOY_HOST" bash -s -- "$DEPLOY_DIR" "$DEPLOY_BIN_NAME" "$DEPLOY_PM2_APP" "$DEPLOY_PORT" "$DEPLOY_HEALTH_URL" "$RUN_SEED" "$DEPLOY_DEMO_RESET" <<'REMOTE'
set -euo pipefail
dir="$1"
bin="$2"
app="$3"
port="$4"
health_url="$5"
force_seed="$6"
demo_reset="$7"

cd "$dir"
mkdir -p storage

chmod +x "${bin}.new"
mv -f "${bin}.new" "$bin"

if [[ ! -f .env ]]; then
  cp .env.example .env
  if [[ -n "$health_url" ]]; then
    clean_url="${health_url%/}"
    sed -i "s|^APP_URL=.*|APP_URL=${clean_url}|" .env
  fi
fi

if grep -q '^DEMO_RESET=' .env; then
  sed -i "s|^DEMO_RESET=.*|DEMO_RESET=${demo_reset}|" .env
else
  printf '\nDEMO_RESET=%s\n' "$demo_reset" >> .env
fi

if ! grep -q '^APP_KEY=base64:' .env; then
  "./${bin}" key:generate
fi

if [[ "$demo_reset" == "true" ]]; then
  cat > ecosystem.config.cjs <<EOF
module.exports = {
  apps: [
    {
      name: '${app}',
      cwd: __dirname,
      script: './${bin}',
      args: 'serve --host 0.0.0.0 --port ${port}',
      interpreter: 'none',
      autorestart: true,
      max_restarts: 10,
      restart_delay: 3000,
      env: {
        APP_ENV: 'production',
        APP_DEBUG: 'false',
      },
    },
    {
      name: '${app}-scheduler',
      cwd: __dirname,
      script: './${bin}',
      args: 'schedule:work',
      interpreter: 'none',
      autorestart: true,
      max_restarts: 10,
      restart_delay: 3000,
      env: {
        APP_ENV: 'production',
        APP_DEBUG: 'false',
      },
    },
  ],
};
EOF
elif [[ ! -f ecosystem.config.cjs ]]; then
  cat > ecosystem.config.cjs <<EOF
module.exports = {
  apps: [
    {
      name: '${app}',
      cwd: __dirname,
      script: './${bin}',
      args: 'serve --host 0.0.0.0 --port ${port}',
      interpreter: 'none',
      autorestart: true,
      max_restarts: 10,
      restart_delay: 3000,
      env: {
        APP_ENV: 'production',
        APP_DEBUG: 'false',
      },
    },
  ],
};
EOF
fi

db_is_new=0
if [[ ! -f "storage/${bin}.sqlite" && ! -f "storage/sorak.sqlite" ]]; then
  db_is_new=1
fi

"./${bin}" migrate --force

if [[ "$force_seed" -eq 1 || "$db_is_new" -eq 1 ]]; then
  "./${bin}" db:seed --force
fi

if pm2 describe "$app" >/dev/null 2>&1; then
  pm2 restart "$app" --update-env
else
  pm2 start ecosystem.config.cjs --only "$app"
fi

if [[ "$demo_reset" == "true" ]]; then
  if pm2 describe "${app}-scheduler" >/dev/null 2>&1; then
    pm2 restart "${app}-scheduler" --update-env
  else
    pm2 start ecosystem.config.cjs --only "${app}-scheduler"
  fi
fi

pm2 save
sleep 2
pm2 status "$app"
if [[ "$demo_reset" == "true" ]]; then
  pm2 status "${app}-scheduler"
fi
REMOTE

echo "==> [5/5] Verifikasi deploy..."
if [[ -n "$DEPLOY_HEALTH_URL" ]]; then
  curl -fsSL "${DEPLOY_HEALTH_URL%/}/up" >/dev/null
  echo "Health check OK: ${DEPLOY_HEALTH_URL%/}/up"
fi
echo "Deploy selesai ke ${DEPLOY_HOST}:${DEPLOY_DIR} (PM2: ${DEPLOY_PM2_APP}, port ${DEPLOY_PORT}, demo=${DEPLOY_DEMO_RESET})"
