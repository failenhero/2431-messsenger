# Phase 1 — API Service Design

**Port:** 8080
**Role:** REST gateway for all non-realtime operations (auth, users, devices, keys, attachments, conversations)

## Authentication Flow

1. **Register**: `POST /api/v1/auth/register` — email + password → creates user + device → returns JWT access token + refresh token
2. **Login**: `POST /api/v1/auth/login` — email + password + device info → returns JWT pair
3. **Refresh**: `POST /api/v1/auth/refresh` — refresh token → new access token
4. **Logout**: `POST /api/v1/auth/logout` — invalidates refresh token

- JWT access tokens: short-lived (15 min)
- Refresh tokens: long-lived (30 days), stored hashed in `devices.auth_token_hash`
- All authenticated endpoints require `Authorization: Bearer <token>` header

## REST Endpoints

### Auth

| Method| Path                    | Auth | Description                |
|-------|-------------------------|------|----------------------------|
| POST  | `/api/v1/auth/register` | No   | Register new user + device |
| POST  | `/api/v1/auth/login`    | No   | Login, returns JWT pair    |
| POST  | `/api/v1/auth/refresh`  | No   | Refresh access token       |
| POST  | `/api/v1/auth/logout`   | Yes  | Invalidate refresh token   |

### Users

| Method | Path                | Auth | Description                            |
|--------|---------------------|------|----------------------------------------|
| GET    | `/api/v1/users/me`  | Yes  | Get own profile                        |
| PATCH  | `/api/v1/users/me`  | Yes  | Update own profile                     |
| GET    | `/api/v1/users/:id` | Yes  | Get public profile (display_name only) |

### Devices

| Method | Path                             | Auth | Description         |
|--------|----------------------------------|------|---------------------|
| POST   | `/api/v1/devices`                | Yes  | Register a device   |
| DELETE | `/api/v1/devices/:id`            | Yes  | Deregister a device |
| PUT    | `/api/v1/devices/:id/push-token` | Yes  | Update push token   |

### Keys (Signal Protocol)

| Method | Path                          | Auth | Description                                                     |
|--------|-------------------------------|------|-----------------------------------------------------------------|
| POST   | `/api/v1/keys/bundle`         | Yes  | Upload identity key + signed prekey + batch of one-time prekeys |
| GET    | `/api/v1/keys/bundle/:userId` | Yes  | Fetch prekey bundle for starting a session                      |
| POST   | `/api/v1/keys/prekeys`        | Yes  | Replenish one-time prekeys                                      |

### Attachments

| Method | Path                                   | Auth | Description                    |
|--------|----------------------------------------|------|--------------------------------|
| POST   | `/api/v1/attachments/upload-url`       | Yes  | Get presigned MinIO upload URL |
| GET    | `/api/v1/attachments/:id/download-url` | Yes  | Get presigned download URL     |

### Conversations

| Method | Path                    | Auth | Description               |
|--------|-------------------------|------|---------------------------|
| POST   | `/api/v1/conversations` | Yes  | Create 1:1 conversation   |
| GET    | `/api/v1/conversations` | Yes  | List user's conversations |

## Key Design Decisions

- Prekey bundle fetch (`GET /api/v1/keys/bundle/:userId`) is the critical endpoint for E2E — returns the recipient's identity key, signed prekey, and one one-time prekey (consumed on use)
- Attachment upload/download uses presigned URLs — the API never touches the encrypted blob, client uploads directly to MinIO
- Password hashed with bcrypt (cost 12)
- JWT signed with HS256 using a server secret (upgradable to RS256 later)
