#!/bin/bash
# Smoke test script for the full Docker Compose stack
# Usage: ./scripts/smoke-test.sh
#
# Prerequisites:
#   docker compose up --build -d
#   Run migration: migrate -path backend/migrations -database "postgres://messenger:dev-password@localhost:5432/messenger?sslmode=disable" up

set -e

API_URL="http://localhost:8080"
MSG_URL="http://localhost:8081"

echo "=== Registering Alice ==="
ALICE_RESP=$(curl -s -X POST "$API_URL/api/v1/auth/register" \
  -H "Content-Type: application/json" \
  -d '{"email":"alice@test.com","password":"password123","platform":"android"}')
echo "$ALICE_RESP" | jq .
ALICE_TOKEN=$(echo "$ALICE_RESP" | jq -r '.data.access_token')
ALICE_ID=$(echo "$ALICE_RESP" | jq -r '.data.user.id')

echo ""
echo "=== Registering Bob ==="
BOB_RESP=$(curl -s -X POST "$API_URL/api/v1/auth/register" \
  -H "Content-Type: application/json" \
  -d '{"email":"bob@test.com","password":"password123","platform":"ios"}')
echo "$BOB_RESP" | jq .
BOB_TOKEN=$(echo "$BOB_RESP" | jq -r '.data.access_token')
BOB_ID=$(echo "$BOB_RESP" | jq -r '.data.user.id')

echo ""
echo "=== Alice searches for Bob ==="
curl -s -H "Authorization: Bearer $ALICE_TOKEN" \
  "$API_URL/api/v1/users/search?email=bob@test.com" | jq .

echo ""
echo "=== Alice sends message to Bob (HTTP fallback) ==="
curl -s -X POST "$MSG_URL/messaging/v1/messages" \
  -H "Authorization: Bearer $ALICE_TOKEN" \
  -H "Content-Type: application/json" \
  -d "{\"recipient_id\":\"$BOB_ID\",\"ciphertext\":\"dGVzdA==\",\"message_type\":1,\"timestamp\":\"$(date -u +%Y-%m-%dT%H:%M:%SZ)\"}" | jq .

echo ""
echo "=== Bob syncs messages ==="
curl -s -H "Authorization: Bearer $BOB_TOKEN" \
  "$MSG_URL/messaging/v1/sync" | jq .

echo ""
echo "=== Check push service logs ==="
docker compose logs push --tail 20

echo ""
echo "=== Smoke test complete ==="
