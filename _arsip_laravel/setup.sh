#!/usr/bin/env bash
# Membuat proyek Laravel 12 di web/ lalu menimpa dengan kode VERA dari laravel-overlay/.
set -euo pipefail
cd "$(dirname "$0")"

# Bersihkan sisa instalasi yang gagal (web/ tanpa vendor/).
if [ -d web ] && [ ! -d web/vendor ]; then
  echo "Menghapus web/ yang belum lengkap..."
  rm -rf web
fi

if [ ! -d web ]; then
  if command -v composer >/dev/null 2>&1; then
    composer create-project "laravel/laravel:^12.0" web --prefer-dist --no-interaction
  elif command -v docker >/dev/null 2>&1; then
    docker run --rm -u "$(id -u):$(id -g)" -v "$PWD":/app -w /app composer:2 \
      create-project "laravel/laravel:^12.0" web --prefer-dist --no-interaction
  else
    echo "Butuh Composer atau Docker." >&2; exit 1
  fi
fi

cp -R laravel-overlay/. web/
grep -q '^NLP_URL=' web/.env 2>/dev/null || echo 'NLP_URL=http://127.0.0.1:8001' >> web/.env
echo "Selesai. Lanjut: lihat README.md (Docker atau lokal)."
