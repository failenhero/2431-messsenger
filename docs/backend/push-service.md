# Phase 1 — Push Service Design

**Port:** 8082
**Role:** Background worker — listens for Redis events, sends wake-up push notifications via FCM/APNs

## How It Works

1. Subscribes to Redis pub/sub channel `msg:new`
2. When a new message event arrives, checks if the recipient device is online (Redis key `ws:device:<device_id>`)
3. If device is **offline** → sends a silent/wake-up push via FCM (Android) or APNs (iOS)
4. Push payload is minimal — no message content, just a signal to sync: `{ "type": "sync", "timestamp": "..." }`
5. Client receives push → wakes up → calls `GET /api/v1/sync?cursor=...` on the Messaging Service

## Endpoints

None exposed to client. This is a pure background worker.

## What It Accesses

| Resource                          | Access    | Purpose                          |
|-----------------------------------|-----------|----------------------------------|
| PostgreSQL `devices` table        | Read-only | Look up push tokens by device_id |
| Redis pub/sub `msg:new`           | Subscribe | Trigger for new message events   |
| Redis key `ws:device:<device_id>` | Read      | Check if device is online        |
| FCM HTTP API                      | Write     | Send Android push notifications  |
| APNs HTTP/2 API                   | Write     | Send iOS push notifications      |

## Phase 1 Simplification

- For local development, the Push Service **logs** what it would send instead of calling real FCM/APNs
- Real push integration requires FCM/APNs credentials, configured via environment variables:
  - `FCM_SERVER_KEY` or `GOOGLE_APPLICATION_CREDENTIALS`
  - `APNS_KEY_PATH`, `APNS_KEY_ID`, `APNS_TEAM_ID`
- No batching or rate limiting in Phase 1 — one push per message event
