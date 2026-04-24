#!/bin/sh
set -e

echo "Starting Hydra stack..."
docker compose -f docker-compose.hydra.yml up -d

echo "Waiting for Hydra to be ready..."
sleep 10

echo "Creating OAuth2 client for Go app..."
docker compose -f docker-compose.hydra.yml exec -T hydra \
  hydra create client \
  --endpoint http://127.0.0.1:4445 \
  --id go-client \
  --secret change-me \
  --grant-type authorization_code,refresh_token \
  --response-type code \
  --scope openid \
  --scope offline \
  --scope profile \
  --scope email \
  --redirect-uri http://localhost:3001/callback

echo "Hydra is ready."
echo "Public endpoint: http://localhost:4444"
echo "Admin endpoint:  http://localhost:4445"
echo "Consent app:     http://localhost:3000"