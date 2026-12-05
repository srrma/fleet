#!/bin/sh
set -e
cd /app

mkdir -p /data storage/logs storage/framework/sessions storage/app/public storage/app/private

# First boot (or a fresh container): create .env with a generated APP_KEY.
# An APP_KEY passed through the environment takes precedence over .env.
if [ ! -f .env ] || ! grep -q '^APP_KEY=base64:' .env; then
    ./fleet key:generate
fi

./fleet migrate --force

exec "$@"
