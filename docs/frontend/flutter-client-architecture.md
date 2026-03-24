# Phase 1 — Flutter Client Architecture

## Module Structure

```
lib/
├── main.dart
├── app.dart
│
├── core/
│   ├── config/              -- env, API URLs, constants
│   ├── network/
│   │   ├── api_client.dart          -- HTTP client (REST calls to API Service)
│   │   ├── websocket_client.dart    -- WebSocket connection to Messaging Service
│   │   └── transport_manager.dart   -- transport ladder logic (WS → poll → offline queue)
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

## Transport Manager (Transport Ladder)

`TransportManager` is the single point of contact for sending/receiving. It implements the fallback ladder:

1. **WebSocket connected** → send via WS, receive via WS
2. **WebSocket dropped** → queue outbound in `Outbox`, start polling `GET /sync` every 5s
3. **App backgrounded** → stop polling, rely on push to trigger sync
4. **App foregrounded** → reconnect WS, flush outbox, run full sync from cursor

## Offline-First Behavior

- Every outbound message is written to local SQLite **before** any network call
- `Outbox` retries pending messages with exponential backoff (1s, 2s, 4s, 8s... max 60s)
- Every inbound message is written to local SQLite, then UI updates from the local DB (single source of truth)
- `SyncService` runs on every reconnect: fetches all messages since last cursor, merges into local DB, deduplicates by `message_id`
