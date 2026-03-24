# Phase 1 — Messaging Service Design

**Port:** 8081
**Role:** Realtime messaging — WebSocket connections, message ingestion, delivery tracking, sync/polling

## WebSocket Protocol

Client connects to `wss://host:8081/ws` with JWT in the first message (or query param). The connection is authenticated and tied to a user+device.

### Message Frames (JSON over WebSocket)

**Client → Server:**

| Type           | Payload                                                                                                                                                   |
|----------------|-----------------------------------------------------------------------------------------------------------------------------------------------------------|
| `send_message` | `{ "type": "send_message", "id": "<client-uuid>", "recipient_id": "<user-uuid>", "ciphertext": "<base64>", "message_type": 1, "timestamp": "<ISO8601>" }` |
| `ack_received` | `{ "type": "ack_received", "message_id": "<uuid>" }`                                                                                                      |

**Server → Client:**

| Type        | Payload                                                                      |
|-------------|------------------------------------------------------------------------------|
| `message`   | `{ "type": "message", "message": { ... } }` — incoming message               |
| `ack`       | `{ "type": "ack", "id": "<client-uuid>" }` — server accepted your message    |
| `delivered` | `{ "type": "delivered", "message_id": "<uuid>", "device_id": "<uuid>" }`     |
| `error`     | `{ "type": "error", "id": "<client-uuid>", "code": "...", "reason": "..." }` |

## Message Ingestion Flow

1. Client sends `send_message` via WebSocket (or `POST /api/v1/messages` as HTTP fallback)
2. Messaging Service writes to `messages` + `message_deliveries` (status=pending)
3. Publishes `msg:new` event to Redis pub/sub
4. If recipient is connected via WebSocket → deliver immediately, update status to `delivered`
5. If recipient is offline → Push Service picks up the `msg:new` event and sends a wake-up push

## Sync / Polling Endpoint

```
GET /api/v1/sync?cursor=<server_timestamp>&limit=50
```

- Returns messages with `server_timestamp > cursor`, ordered ascending
- Client stores the latest `server_timestamp` as its cursor
- Used on reconnect after WebSocket drops, and as a fallback transport

## Delivery Status Updates

- When client receives a message via WebSocket, it sends back: `{ "type": "ack_received", "message_id": "..." }`
- Messaging Service updates `message_deliveries.status` to `delivered`
- Publishes `msg:delivered` to Redis so sender gets notified

## Connection Management

- Redis tracks active connections: `SET ws:device:<device_id> → <service_instance_id>`
- On disconnect: remove from Redis, publish `device:offline`
- On connect: publish `device:online`, flush any pending messages immediately
