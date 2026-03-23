# Phase 1 MVP — Secure Messenger Design Spec

## Overview

A privacy-first mobile messenger with E2E encryption, offline-first behavior, and resilient transport. Phase 1 delivers 1:1 encrypted messaging with a Flutter client and 3 consolidated Go backend services.

## Key Decisions

| Decision | Choice | Rationale |
|----------|--------|-----------|
| Auth | Email + password | No SMS provider dependency for MVP |
| E2E encryption | libsignal-protocol-dart | Pure Dart, native Flutter integration |
| Device model | Single device per user | Simpler crypto; schema supports multi-device for Phase 2 |
| Service architecture | Shared DB + Redis pub/sub (Approach C) | Minimal infra, logical separation, easy to split later |
| Deployment | Docker Compose only | Sufficient for MVP and early testing |
| Attachment storage | MinIO (S3-compatible) | Same API as production S3, zero cloud dependency |

## Phase 1 Scope

**In scope:**
- User registration + login (email/password, JWT)
- Device registration
- 1:1 messaging with E2E encryption (Signal Protocol)
- WebSocket (primary) + HTTP send + polling fallback
- Push notifications (wake-up only, dry-run in local dev)
- Local encrypted message storage (Flutter)
- Attachment upload/download (encrypted, via MinIO)
- Offline message queue + sync on reconnect
- User search by email

**Out of scope (Phase 2+):**
- Multi-device per user
- Group messaging
- Voice/video calls (WebRTC)
- Disappearing messages
- Read receipts
- Desktop client

## Known Limitations (Phase 1)

- Access tokens (15 min) cannot be revoked before expiry; a stolen token is valid until it expires
- No "logout all devices" mechanism (single device per user makes this less critical)
- No rate limiting in Phase 1 beyond basic per-IP throttling

---

## 1. System Architecture

### Service Topology

```
┌────────────────────────────────────────────────────────┐
│                      Flutter Client                    │
│                                                        │
│  ┌──────────┐  ┌───────────┐  ┌───────────┐            │
│  │ REST API │  │ WebSocket │  │  Push     │            │
│  │ (HTTPS)  │  │  (WSS)    │  │ (FCM/APNs)│            │
│  └────┬─────┘  └─────┬─────┘  └────┬──────┘            │
└───────┼──────────────┼─────────────┼───────────────────┘
        │              │             │
        ▼              ▼             │
┌──────────────┐ ┌─────────────────┐ │
│  API Service │ │Messaging Service│ │
│  :8080       │ │  :8081          │ │
│              │ │                 │ │
│ • Auth       │ │ • WebSocket GW  │ │
│ • Users      │ │ • HTTP send     │ │
│ • Devices    │ │ • Msg ingest    │ │
│ • Keys       │ │ • Delivery      │ │
│ • Attachments│ │ • Sync/poll     │ │
└──────┬───────┘ └───────┬─────────┘ │
       │                 │           │
       │    ┌────────────┘           │
       │    │                        │
       ▼    ▼                        ▼
┌──────────────┐  ┌───────────┐  ┌──────────────┐
│  PostgreSQL  │  │  Redis    │  │ Push Service │
│  :5432       │  │  :6379    │  │  (worker)    │
│              │  │           │  │              │
│ • users      │  │ • pub/sub │  │ • FCM/APNs   │
│ • devices    │  │ • sessions│  │ • Wake-up    │
│ • messages   │  │ • rate    │  └──────────────┘
│ • keys       │  │   limit   │
└──────────────┘  └───────────┘
       │
┌──────────────┐
│    MinIO     │
│  :9000       │
│ • Encrypted  │
│   attachments│
└──────────────┘
```

### Service Responsibilities

| Service               | Port | Owns                                                                                                  | Talks to                                                                           |
|-----------------------|------|-------------------------------------------------------------------------------------------------------|------------------------------------------------------------------------------------|
| **API Service**       | 8080 | Users, devices, auth (JWT), keys (prekeys/identity), attachment URLs, conversations, user search      | PostgreSQL, MinIO, Redis (publish events)                                          |
| **Messaging Service** | 8081 | WebSocket connections, HTTP message send, message ingestion + storage, delivery status, sync endpoint | PostgreSQL, Redis (subscribe + publish, session tracking)                          |
| **Push Service**      | none | FCM/APNs delivery (background worker, no exposed ports)                                               | PostgreSQL (read-only: devices), Redis (subscribe to delivery events)              |

### Inter-Service Communication

- No direct HTTP calls between services
- Redis pub/sub channels with defined payloads (see below)
- All services read/write PostgreSQL directly within their domain boundaries
- JWT secret is shared across API Service and Messaging Service (both validate tokens)

### Redis Pub/Sub Event Schemas

```json
Channel: "msg:new"
{
  "message_id": "<uuid>",
  "sender_id": "<uuid>",
  "recipient_id": "<uuid>",
  "recipient_device_id": "<uuid>",
  "timestamp": "<ISO8601>"
}

Channel: "msg:delivered"
{
  "message_id": "<uuid>",
  "device_id": "<uuid>",
  "delivered_at": "<ISO8601>"
}

Channel: "device:online"
{
  "device_id": "<uuid>",
  "user_id": "<uuid>",
  "instance_id": "<service-instance>"
}

Channel: "device:offline"
{
  "device_id": "<uuid>",
  "user_id": "<uuid>"
}
```

---

## 2. Database Schema (PostgreSQL)

### Entity Relationship

```
users 1──N devices 1──1 identity_keys
  │                 │
  │                 └──N prekeys
  │
  N──conversation_members──N conversations
  │
  N messages ──N message_deliveries (per device)
       │
       └──N attachments
```

### Tables

#### users

| Column        | Type         | Constraints              |
|---------------|--------------|--------------------------|
| id            | UUID         | PK                       |
| email         | VARCHAR      | UNIQUE NOT NULL          |
| password_hash | VARCHAR      | NOT NULL                 |
| display_name  | VARCHAR      |                          |
| created_at    | TIMESTAMPTZ  | DEFAULT NOW()            |
| updated_at    | TIMESTAMPTZ  | DEFAULT NOW()            |

#### devices

| Column          | Type         | Constraints              |
|-----------------|--------------|--------------------------|
| id              | UUID         | PK                       |
| user_id         | UUID         | FK → users.id            |
| platform        | VARCHAR      | (ios/android)            |
| push_token      | VARCHAR      |                          |
| auth_token_hash | VARCHAR      | hashed JWT refresh token |
| created_at      | TIMESTAMPTZ  | DEFAULT NOW()            |
| last_seen_at    | TIMESTAMPTZ  |                          |

#### identity_keys

| Column            | Type         | Constraints              |
|-------------------|--------------|--------------------------|
| device_id         | UUID         | PK, FK → devices.id      |
| identity_key      | BYTEA        | NOT NULL                 |
| signed_prekey     | BYTEA        | NOT NULL                 |
| signed_prekey_sig | BYTEA        | NOT NULL                 |
| signed_prekey_id  | INTEGER      |                          |
| updated_at        | TIMESTAMPTZ  | DEFAULT NOW()            |

#### prekeys

| Column      | Type         | Constraints                   |
|-------------|--------------|-------------------------------|
| id          | SERIAL       | PK                            |
| device_id   | UUID         | FK → devices.id               |
| prekey_id   | INTEGER      | NOT NULL                      |
| public_key  | BYTEA        | NOT NULL                      |
| used        | BOOLEAN      | DEFAULT FALSE                 |
| consumed_at | TIMESTAMPTZ  | NULL until consumed            |
|             |              | UNIQUE(device_id, prekey_id)  |

#### conversations

| Column     | Type         | Constraints              |
|------------|--------------|--------------------------|
| id         | UUID         | PK                       |
| type       | SMALLINT     | 1=direct, 2=group        |
| created_at | TIMESTAMPTZ  | DEFAULT NOW()            |
| updated_at | TIMESTAMPTZ  | DEFAULT NOW()            |

#### conversation_members

| Column          | Type         | Constraints                          |
|-----------------|--------------|--------------------------------------|
| conversation_id | UUID         | FK → conversations.id                |
| user_id         | UUID         | FK → users.id                        |
| joined_at       | TIMESTAMPTZ  | DEFAULT NOW()                        |
|                 |              | PK(conversation_id, user_id)         |

#### messages

| Column           | Type         | Constraints                                      |
|------------------|--------------|--------------------------------------------------|
| id               | UUID         | PK                                               |
| conversation_id  | UUID         | FK → conversations.id                            |
| sender_id        | UUID         | FK → users.id                                    |
| recipient_id     | UUID         | FK → users.id                                    |
| sender_device_id | UUID         | FK → devices.id                                  |
| ciphertext       | BYTEA        | NOT NULL                                         |
| message_type     | SMALLINT     | 1=text, 2=attachment, 3=key_exchange             |
| timestamp        | TIMESTAMPTZ  | NOT NULL (client timestamp)                      |
| server_timestamp | TIMESTAMPTZ  | DEFAULT NOW()                                    |

#### message_deliveries

| Column       | Type         | Constraints                              |
|--------------|--------------|------------------------------------------|
| id           | SERIAL       | PK                                       |
| message_id   | UUID         | FK → messages.id                         |
| device_id    | UUID         | FK → devices.id (recipient device)       |
| status       | SMALLINT     | 0=pending, 1=delivered                   |
| delivered_at | TIMESTAMPTZ  |                                          |
|              |              | UNIQUE(message_id, device_id)            |

Note: `read` status (2) and `read_at` column deferred to Phase 2 with read receipts.

#### attachments

| Column         | Type         | Constraints              |
|----------------|--------------|--------------------------|
| id             | UUID         | PK                       |
| message_id     | UUID         | FK → messages.id         |
| storage_key    | VARCHAR      | NOT NULL (MinIO key)     |
| encrypted_size | BIGINT       |                          |
| content_type   | VARCHAR      | encrypted, so generic    |
| created_at     | TIMESTAMPTZ  | DEFAULT NOW()            |

### Key Indexes

| Index | Purpose |
|-------|---------|
| `messages(conversation_id, server_timestamp)` | Conversation history queries |
| `messages(recipient_id, server_timestamp)` | Sync endpoint query |
| `message_deliveries(device_id, status)` | Pending message lookup |
| `prekeys(device_id, used)` | Finding available prekeys |
| `users(email)` | User search (already covered by UNIQUE) |

### Design Notes

- `messages` stores only ciphertext — server never sees plaintext
- `messages.conversation_id` links messages to conversations for efficient listing and history queries
- `message_deliveries` is separate from `messages` — ready for multi-device fan-out in Phase 2
- `conversations` is created when two users first message each other; `GET /api/v1/conversations` joins through `conversation_members` and returns latest message per conversation
- `prekeys` table supports one-time prekey bundles consumed during X3DH key agreement
- Single device per user in Phase 1, but `devices` table is already 1:N with `users`
- **User-to-device resolution (Phase 1):** when creating a `message_deliveries` row, the Messaging Service queries the recipient's single device via `SELECT id FROM devices WHERE user_id = :recipient_id LIMIT 1`

---

## 3. API Service

**Port:** 8080
**Role:** REST gateway for all non-realtime operations

### Authentication Flow

1. **Register**: `POST /api/v1/auth/register` — email + password → creates user + device → returns JWT access token + refresh token
2. **Login**: `POST /api/v1/auth/login` — email + password + device info → returns JWT pair
3. **Refresh**: `POST /api/v1/auth/refresh` — refresh token → new access token
4. **Logout**: `POST /api/v1/auth/logout` — invalidates refresh token

- JWT access tokens: short-lived (15 min)
- Refresh tokens: long-lived (30 days), stored hashed in `devices.auth_token_hash`
- All authenticated endpoints require `Authorization: Bearer <token>` header
- On new login, the existing device record's refresh token is invalidated (single device enforced)

### Full Registration Sequence

The client must complete all steps for a user to be fully operational:

1. `POST /api/v1/auth/register` — create user + device, get JWT tokens
2. Generate identity key pair, signed prekey pair, and 100 one-time prekeys locally
3. `POST /api/v1/keys/bundle` — upload public keys to server

**Recovery for partial state:** if step 3 fails or the app crashes, the client detects missing keys on next launch (no `identity_key` in local secure storage matching server state) and retries the upload. The server's `GET /api/v1/keys/bundle/:userId` returns 404 if no keys exist, signaling to senders that the user is not yet ready to receive messages.

### REST Endpoints

#### Auth

| Method | Path                    | Auth | Description                |
|--------|-------------------------|------|----------------------------|
| POST   | `/api/v1/auth/register` | No   | Register new user + device |
| POST   | `/api/v1/auth/login`    | No   | Login, returns JWT pair    |
| POST   | `/api/v1/auth/refresh`  | No   | Refresh access token       |
| POST   | `/api/v1/auth/logout`   | Yes  | Invalidate refresh token   |

#### Users

| Method | Path                         | Auth | Description                            |
|--------|------------------------------|------|----------------------------------------|
| GET    | `/api/v1/users/me`           | Yes  | Get own profile                        |
| PATCH  | `/api/v1/users/me`           | Yes  | Update own profile                     |
| GET    | `/api/v1/users/:id`          | Yes  | Get public profile (display_name only) |
| GET    | `/api/v1/users/search?email=`| Yes  | Search user by exact email match       |

#### Devices

| Method | Path                             | Auth | Description         |
|--------|----------------------------------|------|---------------------|
| POST   | `/api/v1/devices`                | Yes  | Register a device   |
| DELETE | `/api/v1/devices/:id`            | Yes  | Deregister a device |
| PUT    | `/api/v1/devices/:id/push-token` | Yes  | Update push token   |

#### Keys (Signal Protocol)

| Method | Path                          | Auth | Description                                                     |
|--------|-------------------------------|------|-----------------------------------------------------------------|
| POST   | `/api/v1/keys/bundle`         | Yes  | Upload identity key + signed prekey + batch of one-time prekeys |
| GET    | `/api/v1/keys/bundle/:userId` | Yes  | Fetch prekey bundle for starting a session (rate limited: 10/min per caller) |
| POST   | `/api/v1/keys/prekeys`        | Yes  | Replenish one-time prekeys                                      |

#### Attachments

| Method | Path                                   | Auth | Description                    |
|--------|----------------------------------------|------|--------------------------------|
| POST   | `/api/v1/attachments/upload-url`       | Yes  | Get presigned MinIO upload URL + attachment_id |
| GET    | `/api/v1/attachments/:id/download-url` | Yes  | Get presigned download URL     |

#### Conversations

| Method | Path                    | Auth | Description               |
|--------|-------------------------|------|---------------------------|
| POST   | `/api/v1/conversations` | Yes  | Create 1:1 conversation   |
| GET    | `/api/v1/conversations` | Yes  | List user's conversations |

### Key Design Decisions

- Prekey bundle fetch is the critical endpoint for E2E — returns identity key, signed prekey, and one one-time prekey (consumed on use). Rate limited to prevent prekey exhaustion attacks.
- If all one-time prekeys are exhausted, the bundle is returned without a one-time prekey. X3DH still works but with weaker forward secrecy. The server includes `prekeys_remaining: 0` in the response to alert the recipient's client to replenish.
- Attachment upload/download uses presigned URLs — API never touches the encrypted blob
- Password hashed with bcrypt (cost 12)
- JWT signed with HS256 using a server secret (upgradable to RS256 later)

### Error Response Format

All error responses use a consistent JSON format:

```json
{
  "error": {
    "code": "VALIDATION_ERROR",
    "message": "Human-readable description"
  }
}
```

Standard error codes: `VALIDATION_ERROR`, `UNAUTHORIZED`, `FORBIDDEN`, `NOT_FOUND`, `CONFLICT` (e.g., email already registered), `RATE_LIMITED`, `INTERNAL_ERROR`.

---

## 4. Messaging Service

**Port:** 8081
**Role:** Realtime messaging — WebSocket connections, HTTP message send, delivery tracking, sync/polling

### WebSocket Protocol

Client connects to `wss://host:8081/ws?token=<JWT>`. The server validates the JWT from the query parameter before upgrading the connection. If invalid, the server responds with HTTP 401 and does not upgrade.

Note: JWT in query params is acceptable for mobile clients (no browser history risk). The token is short-lived (15 min) and the connection is over TLS.

#### Message Frames (JSON over WebSocket)

**Client → Server:**

| Type           | Payload                                                                                                                                                   |
|----------------|-----------------------------------------------------------------------------------------------------------------------------------------------------------|
| `send_message` | `{ "type": "send_message", "id": "<client-uuid>", "recipient_id": "<user-uuid>", "ciphertext": "<base64>", "message_type": 1, "timestamp": "<ISO8601>" }` |
| `ack_received` | `{ "type": "ack_received", "message_id": "<uuid>" }`                                                                                                      |

**Server → Client:**

| Type        | Payload                                                                      |
|-------------|------------------------------------------------------------------------------|
| `message`   | `{ "type": "message", "message": { ... } }` — incoming message               |
| `ack`       | `{ "type": "ack", "id": "<client-uuid>", "message_id": "<server-uuid>" }` — server accepted your message |
| `delivered` | `{ "type": "delivered", "message_id": "<uuid>", "device_id": "<uuid>" }`     |
| `error`     | `{ "type": "error", "id": "<client-uuid>", "code": "<error-code>", "reason": "..." }` |

WebSocket error codes: `INVALID_RECIPIENT` (user not found), `NO_KEYS` (recipient has no key bundle), `INVALID_PAYLOAD` (malformed frame), `RATE_LIMITED`.

### HTTP Send Endpoint (Polling Fallback)

| Method | Path                          | Auth | Description                    |
|--------|-------------------------------|------|--------------------------------|
| POST   | `/messaging/v1/messages`      | Yes  | Send a message via HTTP        |

Request body matches the `send_message` WebSocket frame. Returns `{ "message_id": "<uuid>" }` on success.

This endpoint lives on the Messaging Service (:8081), not the API Service. The client's `TransportManager` calls this when WebSocket is unavailable.

### Message Ingestion Flow

1. Client sends `send_message` via WebSocket OR `POST /messaging/v1/messages` via HTTP
2. Messaging Service resolves recipient's device: `SELECT id FROM devices WHERE user_id = :recipient_id LIMIT 1`
3. Writes to `messages` + `message_deliveries` (status=pending)
4. Publishes `msg:new` event to Redis pub/sub (see event schema in Section 1)
5. If recipient is connected via WebSocket → deliver immediately, update status to `delivered`
6. If recipient is offline → Push Service picks up the `msg:new` event and sends a wake-up push

### Sync / Polling Endpoint

| Method | Path                          | Auth | Description                    |
|--------|-------------------------------|------|--------------------------------|
| GET    | `/messaging/v1/sync`          | Yes  | Fetch messages since cursor    |

Query params: `cursor=<server_timestamp>&limit=50`

Response:
```json
{
  "messages": [ { "id": "...", "sender_id": "...", "ciphertext": "...", ... } ],
  "next_cursor": "<server_timestamp of last message>",
  "has_more": true,
  "replenish_prekeys": false
}
```

- Returns messages with `server_timestamp > cursor`, ordered ascending
- Client stores `next_cursor` for the next request
- `replenish_prekeys` is `true` when the server detects fewer than 20 unused prekeys for the caller's device (checked by querying the `prekeys` table)
- Used on reconnect after WebSocket drops, and as a fallback transport

### Delivery Status Updates

- When client receives a message via WebSocket, it sends back: `{ "type": "ack_received", "message_id": "..." }`
- Messaging Service updates `message_deliveries.status` to `delivered` and sets `delivered_at`
- Publishes `msg:delivered` to Redis so sender gets notified

### Connection Management

- Redis tracks active connections: `SET ws:device:<device_id> → <service_instance_id>`
- On disconnect: remove from Redis, publish `device:offline`
- On connect: publish `device:online`, flush any pending messages immediately

---

## 5. Push Service

**Role:** Background worker — listens for Redis events, sends wake-up push notifications. No exposed ports.

### How It Works

1. Subscribes to Redis pub/sub channel `msg:new`
2. Reads `recipient_device_id` from the event payload
3. Checks if the recipient device is online (Redis key `ws:device:<device_id>`)
4. If device is **offline** → looks up `push_token` from `devices` table → sends a silent/wake-up push via FCM (Android) or APNs (iOS)
5. Push payload is minimal — no message content, just a signal to sync: `{ "type": "sync", "timestamp": "..." }`
6. Client receives push → wakes up → calls `GET /messaging/v1/sync?cursor=...` on the Messaging Service

### What It Accesses

| Resource                          | Access    | Purpose                          |
|-----------------------------------|-----------|----------------------------------|
| PostgreSQL `devices` table        | Read-only | Look up push tokens by device_id |
| Redis pub/sub `msg:new`           | Subscribe | Trigger for new message events   |
| Redis key `ws:device:<device_id>` | Read      | Check if device is online        |
| FCM HTTP API                      | Write     | Send Android push notifications  |
| APNs HTTP/2 API                   | Write     | Send iOS push notifications      |

### Phase 1 Simplification

- For local development, the Push Service **logs** what it would send instead of calling real FCM/APNs
- Real push integration requires FCM/APNs credentials via environment variables
- No batching or rate limiting in Phase 1

---

## 6. E2E Encryption Flow (Signal Protocol)

**Library:** libsignal-protocol-dart (pure Dart)
**Protocols:** X3DH (key agreement) + Double Ratchet (message encryption)

### Key Types

| Key                    | Where Stored                                  | Purpose                                                                                          |
|------------------------|-----------------------------------------------|--------------------------------------------------------------------------------------------------|
| **Identity key pair**  | Client (secure storage)                       | Long-term identity. Generated once at registration. Public part uploaded to server.              |
| **Signed prekey pair** | Client (secure storage)                       | Medium-term key, rotated periodically. Signed by identity key. Public part + signature uploaded. |
| **One-time prekeys**   | Client generates batch, public parts uploaded | Single-use. Consumed when someone initiates a session. Provides forward secrecy.                 |
| **Session keys**       | Client only (Signal Protocol store)           | Derived via X3DH, then ratcheted per message. Never leave the device.                            |

### Session Establishment (X3DH)

1. Alice calls `GET /api/v1/keys/bundle/:bobUserId` → gets Bob's identity key, signed prekey, and one one-time prekey (if available)
2. Alice runs **X3DH** locally using Bob's bundle → produces a shared secret
3. Alice encrypts the first message with the derived session key
4. Alice sends: `{ ciphertext, message_type: 3 (key_exchange) }` — contains Alice's identity key + ephemeral key so Bob can derive the same shared secret
5. Bob receives the message, runs X3DH on his side, derives the same shared secret
6. Both now have a Signal session → **Double Ratchet** takes over for all subsequent messages

If no one-time prekey is available (all exhausted), X3DH proceeds without it. The session is still established but with weaker forward secrecy until Bob replenishes prekeys.

### Message Encryption (Double Ratchet)

- Every message gets a unique key derived from the ratchet
- Each message advances the ratchet — compromising one key doesn't reveal past or future messages
- Out-of-order messages are handled by the protocol (message keys are cached briefly)

### Attachment Encryption

1. Client generates a random 256-bit AES key per attachment
2. Encrypts the file with AES-256-GCM using the random key
3. Calls `POST /api/v1/attachments/upload-url` → gets presigned URL + `attachment_id`
4. Uploads encrypted blob directly to MinIO via presigned URL
5. Includes `attachment_id` and the AES key inside the message ciphertext (encrypted by Double Ratchet along with the text)
6. Recipient decrypts the message → gets `attachment_id` + AES key → calls `GET /api/v1/attachments/:id/download-url` → downloads and decrypts the blob

The server never sees the attachment encryption key — it is embedded in the E2E-encrypted message payload.

### Client-Side Storage

```
Flutter secure storage:
├── identity_key_pair        (Keychain/Keystore)
├── signed_prekey_pair       (Keychain/Keystore)
├── one_time_prekeys[]       (Keychain/Keystore)
└── signal_protocol_store    (encrypted SQLite)
    ├── sessions (per recipient device)
    └── pre_key_store
```

### Prekey Replenishment

- Client uploads 100 one-time prekeys at registration
- Server tracks how many unused prekeys remain per device
- When count drops below 20, the sync response includes `replenish_prekeys: true`
- Client generates and uploads a new batch via `POST /api/v1/keys/prekeys`

---

## 7. Flutter Client Architecture

### Module Structure

```
lib/
├── main.dart
├── app.dart
│
├── core/
│   ├── config/              -- env, API URLs, constants
│   ├── network/
│   │   ├── api_client.dart          -- HTTP client (REST calls to API Service :8080)
│   │   ├── messaging_client.dart    -- HTTP client (calls to Messaging Service :8081)
│   │   ├── websocket_client.dart    -- WebSocket connection to Messaging Service
│   │   └── transport_manager.dart   -- transport ladder logic (WS → HTTP send → poll → offline queue)
│   ├── storage/
│   │   ├── secure_storage.dart      -- Keychain/Keystore wrapper
│   │   └── database.dart            -- encrypted SQLite setup
│   └── auth/
│       ├── auth_service.dart        -- login, register, token refresh
│       └── token_manager.dart       -- JWT storage, auto-refresh
│
├── crypto/
│   ├── signal_protocol_store.dart   -- implements Signal Protocol storage interfaces
│   ├── session_manager.dart         -- X3DH session establishment
│   └── message_encryptor.dart       -- encrypt/decrypt using Double Ratchet
│
├── messaging/
│   ├── message_repository.dart      -- local DB read/write for messages
│   ├── message_service.dart         -- send/receive orchestration
│   ├── sync_service.dart            -- cursor-based sync on reconnect
│   └── outbox.dart                  -- offline queue, retry pending messages
│
├── push/
│   └── push_handler.dart            -- FCM/APNs token registration + incoming push handling
│
├── features/
│   ├── auth/                        -- login/register screens
│   ├── conversations/               -- conversation list screen
│   ├── chat/                        -- chat screen (message list + input)
│   └── settings/                    -- profile, device info
│
└── models/
    ├── user.dart
    ├── device.dart
    ├── message.dart
    └── conversation.dart
```

### Transport Manager (Transport Ladder)

`TransportManager` is the single point of contact for sending/receiving. It implements the fallback ladder:

1. **WebSocket connected** → send via WS, receive via WS
2. **WebSocket dropped** → send via `POST /messaging/v1/messages`, start polling `GET /messaging/v1/sync` every 5s
3. **App backgrounded** → stop polling, rely on push to trigger sync
4. **App foregrounded** → reconnect WS, flush outbox, run full sync from cursor

### Offline-First Behavior

- Every outbound message is written to local SQLite **before** any network call
- `Outbox` retries pending messages with exponential backoff (1s, 2s, 4s, 8s... max 60s)
- Every inbound message is written to local SQLite, then UI updates from the local DB (single source of truth)
- `SyncService` runs on every reconnect: fetches all messages since last cursor, merges into local DB, deduplicates by `message_id`

---

## 8. Docker Compose & Local Development

### Service Topology

```
┌──────────┐  ┌───────────┐  ┌──────────┐
│ API      │  │ Messaging │  │ Push     │
│ :8080    │  │ :8081     │  │ (worker) │
└────┬─────┘  └─────┬─────┘  └────┬─────┘
     │              │             │
     ▼              ▼             ▼
┌──────────┐  ┌───────────┐  ┌──────────┐
│ Postgres │  │  Redis    │  │  MinIO   │
│ :5432    │  │  :6379    │  │ :9000    │
└──────────┘  └───────────┘  │ :9001    │
                             └──────────┘
```

### Docker Compose Configuration

```yaml
services:
  postgres:
    image: postgres:16
    ports: ["5432:5432"]
    volumes: [pgdata:/var/lib/postgresql/data]
    environment:
      POSTGRES_DB: messenger
      POSTGRES_USER: messenger
      POSTGRES_PASSWORD: dev-password

  redis:
    image: redis:7-alpine
    ports: ["6379:6379"]

  minio:
    image: minio/minio
    ports: ["9000:9000", "9001:9001"]
    command: server /data --console-address ":9001"
    environment:
      MINIO_ROOT_USER: minioadmin
      MINIO_ROOT_PASSWORD: minioadmin

  api:
    build: { context: ./backend, dockerfile: Dockerfile, target: api }
    ports: ["8080:8080"]
    depends_on: [postgres, redis, minio]
    environment:
      DATABASE_URL: postgres://messenger:dev-password@postgres:5432/messenger?sslmode=disable
      REDIS_URL: redis://redis:6379
      MINIO_ENDPOINT: minio:9000
      JWT_SECRET: dev-secret-change-in-prod

  messaging:
    build: { context: ./backend, dockerfile: Dockerfile, target: messaging }
    ports: ["8081:8081"]
    depends_on: [postgres, redis]
    environment:
      DATABASE_URL: postgres://messenger:dev-password@postgres:5432/messenger?sslmode=disable
      REDIS_URL: redis://redis:6379
      JWT_SECRET: dev-secret-change-in-prod

  push:
    build: { context: ./backend, dockerfile: Dockerfile, target: push }
    depends_on: [postgres, redis]
    environment:
      DATABASE_URL: postgres://messenger:dev-password@postgres:5432/messenger?sslmode=disable
      REDIS_URL: redis://redis:6379
      PUSH_DRY_RUN: "true"

volumes:
  pgdata:
```

### Key Points

- Multi-stage Dockerfile with `api`, `messaging`, `push` build targets — single Dockerfile, three binaries
- `JWT_SECRET` shared between API and Messaging services (both validate tokens)
- `PUSH_DRY_RUN=true` for local dev — Push Service just logs
- MinIO web console on `:9001` for inspecting attachments
- All services share the same `DATABASE_URL` — shared PostgreSQL as per Approach C
- Push Service has no `ports` mapping — it is a pure worker with no HTTP endpoints
- Migrations run as an init container or a `make migrate` command before starting services
