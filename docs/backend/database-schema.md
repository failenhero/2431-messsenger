# Phase 1 — Database Schema (PostgreSQL)

## Entity Relationship

```
users 1──N devices 1──1 identity_keys
  │                 │
  │                 └──N prekeys
  │
  N──conversation_members──N conversations
  │
  N messages N──1 message_deliveries (per device)
       │
       └──N attachments
```

## Tables

### users

| Column        | Type         | Constraints              |
|---------------|--------------|--------------------------|
| id            | UUID         | PK                       |
| email         | VARCHAR      | UNIQUE NOT NULL          |
| password_hash | VARCHAR      | NOT NULL                 |
| display_name  | VARCHAR      |                          |
| created_at    | TIMESTAMPTZ  | DEFAULT NOW()            |
| updated_at    | TIMESTAMPTZ  | DEFAULT NOW()            |

### devices

| Column          | Type         | Constraints              |
|-----------------|--------------|--------------------------|
| id              | UUID         | PK                       |
| user_id         | UUID         | FK → users.id            |
| platform        | VARCHAR      | (ios/android)            |
| push_token      | VARCHAR      |                          |
| auth_token_hash | VARCHAR      | hashed JWT refresh token |
| created_at      | TIMESTAMPTZ  | DEFAULT NOW()            |
| last_seen_at    | TIMESTAMPTZ  |                          |

### identity_keys

| Column            | Type         | Constraints              |
|-------------------|--------------|--------------------------|
| device_id         | UUID         | PK, FK → devices.id      |
| identity_key      | BYTEA        | NOT NULL                 |
| signed_prekey     | BYTEA        | NOT NULL                 |
| signed_prekey_sig | BYTEA        | NOT NULL                 |
| signed_prekey_id  | INTEGER      |                          |
| updated_at        | TIMESTAMPTZ  | DEFAULT NOW()            |

### prekeys

| Column     | Type         | Constraints                   |
|------------|--------------|-------------------------------|
| id         | SERIAL       | PK                            |
| device_id  | UUID         | FK → devices.id               |
| prekey_id  | INTEGER      | NOT NULL                      |
| public_key | BYTEA        | NOT NULL                      |
| used       | BOOLEAN      | DEFAULT FALSE                 |
|            |              | UNIQUE(device_id, prekey_id)  |

### messages

| Column           | Type         | Constraints                                      |
|------------------|--------------|--------------------------------------------------|
| id               | UUID         | PK                                               |
| sender_id        | UUID         | FK → users.id                                    |
| recipient_id     | UUID         | FK → users.id                                    |
| sender_device_id | UUID         | FK → devices.id                                  |
| ciphertext       | BYTEA        | NOT NULL                                         |
| message_type     | SMALLINT     | 1=text, 2=attachment, 3=key_exchange             |
| timestamp        | TIMESTAMPTZ  | NOT NULL (client timestamp)                      |
| server_timestamp | TIMESTAMPTZ  | DEFAULT NOW()                                    |

### message_deliveries

| Column       | Type         | Constraints                              |
|--------------|--------------|------------------------------------------|
| id           | SERIAL       | PK                                       |
| message_id   | UUID         | FK → messages.id                         |
| device_id    | UUID         | FK → devices.id (recipient device)       |
| status       | SMALLINT     | 0=pending, 1=delivered, 2=read           |
| delivered_at | TIMESTAMPTZ  |                                          |
|              |              | UNIQUE(message_id, device_id)            |

### attachments

| Column         | Type         | Constraints              |
|----------------|--------------|--------------------------|
| id             | UUID         | PK                       |
| message_id     | UUID         | FK → messages.id         |
| storage_key    | VARCHAR      | NOT NULL (MinIO key)     |
| encrypted_size | BIGINT       |                          |
| content_type   | VARCHAR      | encrypted, so generic    |
| created_at     | TIMESTAMPTZ  | DEFAULT NOW()            |

### conversations

| Column     | Type         | Constraints              |
|------------|--------------|--------------------------|
| id         | UUID         | PK                       |
| type       | SMALLINT     | 1=direct, 2=group        |
| created_at | TIMESTAMPTZ  | DEFAULT NOW()            |
| updated_at | TIMESTAMPTZ  | DEFAULT NOW()            |

### conversation_members

| Column          | Type         | Constraints                          |
|-----------------|--------------|--------------------------------------|
| conversation_id | UUID         | FK → conversations.id                |
| user_id         | UUID         | FK → users.id                        |
| joined_at       | TIMESTAMPTZ  | DEFAULT NOW()                        |
|                 |              | PK(conversation_id, user_id)         |

## Design Notes

- `messages` stores only ciphertext — server never sees plaintext
- `message_deliveries` is separate from `messages` — ready for multi-device fan-out in Phase 2 (one delivery row per device)
- `conversations` exists for client-side UI grouping and sync, not for crypto routing
- `prekeys` table supports one-time prekey bundles consumed during X3DH key agreement
- Single device per user in Phase 1, but `devices` table is already 1:N with `users`
