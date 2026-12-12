#!/bin/sh
set -e
cd /app
[ -d vendor ] || composer install --no-interaction --prefer-dist
[ -f .env ] || cp .env.example .env
grep -q '^APP_KEY=base64' .env || php artisan key:generate --force --no-interaction
php artisan migrate --force --no-interaction
# Data demo sintetis hanya dimasukkan sekali.
if [ "$SEED_DEMO" = "1" ] && [ ! -f storage/.demo-seeded ]; then
  php artisan db:seed --force --no-interaction
  touch storage/.demo-seeded
  php artisan vera:analyze --method=baseline || echo "Analisis awal dilewati (layanan NLP belum siap)."
fi
exec php artisan serve --host=0.0.0.0 --port=8000
