# Phase 1 — E2E Encryption Flow (Signal Protocol)

**Library:** libsignal-protocol-dart (pure Dart)
**Protocols:** X3DH (key agreement) + Double Ratchet (message encryption)

## Key Types

| Key                    | Where Stored                                  | Purpose                                                                                          |
|------------------------|-----------------------------------------------|--------------------------------------------------------------------------------------------------|
| **Identity key pair**  | Client (secure storage)                       | Long-term identity. Generated once at registration. Public part uploaded to server.              |
| **Signed prekey pair** | Client (secure storage)                       | Medium-term key, rotated periodically. Signed by identity key. Public part + signature uploaded. |
| **One-time prekeys**   | Client generates batch, public parts uploaded | Single-use. Consumed when someone initiates a session. Provides forward secrecy.                 |
| **Session keys**       | Client only (Signal Protocol store)           | Derived via X3DH, then ratcheted per message. Never leave the device.                            |

## Session Establishment (X3DH)

When Alice wants to message Bob for the first time:

1. Alice calls `GET /api/v1/keys/bundle/:bobUserId` → gets Bob's identity key, signed prekey, one one-time prekey
2. Alice runs **X3DH** locally using Bob's bundle → produces a shared secret
3. Alice encrypts the first message with the derived session key
4. Alice sends: `{ ciphertext, message_type: 3 (key_exchange) }` — contains Alice's identity key + ephemeral key so Bob can derive the same shared secret
5. Bob receives the message, runs X3DH on his side, derives the same shared secret
6. Both now have a Signal session → **Double Ratchet** takes over for all subsequent messages

## Message Encryption (Double Ratchet)

- Every message gets a unique key derived from the ratchet
- Each message advances the ratchet — compromising one key doesn't reveal past or future messages
- Out-of-order messages are handled by the protocol (message keys are cached briefly)

## Client-Side Storage

```
Flutter secure storage:
├── identity_key_pair        (Keychain/Keystore)
├── signed_prekey_pair       (Keychain/Keystore)
├── one_time_prekeys[]       (Keychain/Keystore)
└── signal_protocol_store    (encrypted SQLite)
    ├── sessions (per recipient device)
    ├── sender_key_store
    └── pre_key_store
```

## Prekey Replenishment

- Client uploads 100 one-time prekeys at registration
- Server tracks how many unused prekeys remain
- When count drops below 20, server includes a `replenish_prekeys` flag in sync responses
- Client generates and uploads a new batch
