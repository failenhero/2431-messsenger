# Backend Services Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Build 3 Go backend services (API, Messaging, Push) for the secure messenger MVP with shared PostgreSQL, Redis pub/sub, and MinIO attachment storage.

**Architecture:** Monorepo with 3 service binaries (`cmd/api`, `cmd/messaging`, `cmd/push`), shared domain packages in `internal/`, and common utilities in `pkg/`. Services share a PostgreSQL database and communicate via Redis pub/sub. See `docs/superpowers/specs/2026-03-23-phase1-messenger-design.md` for the full spec.

**Tech Stack:** Go 1.22+, chi (router), pgx (PostgreSQL), go-redis, golang-jwt, gorilla/websocket, minio-go, golang-migrate, testify, Docker Compose

**Spec:** `docs/superpowers/specs/2026-03-23-phase1-messenger-design.md`

---

## File Map

### Infrastructure
- `docker-compose.yml` — Postgres, Redis, MinIO, 3 service containers
- `backend/Dockerfile` — multi-stage build with api/messaging/push targets
- `backend/go.mod` — Go module definition
- `backend/Makefile` — build, test, migrate, lint commands
- `backend/migrations/001_initial_schema.up.sql` — full DB schema
- `backend/migrations/001_initial_schema.down.sql` — drop all tables
- `.gitignore`

### Shared Packages (`backend/pkg/`)
- `pkg/config/config.go` — env-based config struct
- `pkg/database/postgres.go` — pgxpool connection helper
- `pkg/database/redis.go` — go-redis client helper
- `pkg/jwt/jwt.go` — JWT create/validate (access + refresh)
- `pkg/middleware/auth.go` — JWT auth middleware for chi
- `pkg/middleware/logging.go` — structured request logging
- `pkg/response/response.go` — standard JSON success/error responses
- `pkg/events/publisher.go` — Redis pub/sub publish helper
- `pkg/events/subscriber.go` — Redis pub/sub subscribe helper
- `pkg/events/types.go` — event payload structs

### Domain Models (`backend/internal/models/`)
- `models/user.go` — User, CreateUserParams
- `models/device.go` — Device, CreateDeviceParams
- `models/keys.go` — IdentityKeys, Prekey, KeyBundle
- `models/message.go` — Message, MessageDelivery, SendMessageParams
- `models/conversation.go` — Conversation, ConversationMember
- `models/attachment.go` — Attachment

### API Service (`backend/cmd/api/`, `backend/internal/auth|user|device|keys|attachment|conversation/`)
- `cmd/api/main.go` — entrypoint, router setup, dependency wiring
- `internal/auth/handler.go` — register, login, refresh, logout HTTP handlers
- `internal/auth/service.go` — auth business logic (bcrypt, JWT creation)
- `internal/auth/repository.go` — user+device DB queries for auth
- `internal/user/handler.go` — profile, search HTTP handlers
- `internal/user/repository.go` — user DB queries
- `internal/device/handler.go` — device CRUD HTTP handlers
- `internal/device/repository.go` — device DB queries
- `internal/keys/handler.go` — key bundle + prekey HTTP handlers
- `internal/keys/repository.go` — keys DB queries
- `internal/attachment/handler.go` — presigned URL HTTP handlers
- `internal/attachment/service.go` — MinIO presigned URL logic
- `internal/conversation/handler.go` — conversation HTTP handlers
- `internal/conversation/repository.go` — conversation DB queries

### Messaging Service (`backend/cmd/messaging/`, `backend/internal/ws|message|delivery|sync/`)
- `cmd/messaging/main.go` — entrypoint, WS hub, HTTP router, Redis subscriber
- `internal/ws/hub.go` — WebSocket connection registry, broadcast
- `internal/ws/client.go` — single WebSocket connection lifecycle
- `internal/ws/handler.go` — WS upgrade handler with JWT auth from query param
- `internal/message/handler.go` — `POST /messaging/v1/messages` HTTP handler
- `internal/message/service.go` — message ingestion logic (shared by WS and HTTP)
- `internal/message/repository.go` — messages + message_deliveries DB queries
- `internal/sync/handler.go` — `GET /messaging/v1/sync` HTTP handler
- `internal/sync/service.go` — cursor-based sync + prekey count check

### Push Service (`backend/cmd/push/`)
- `cmd/push/main.go` — entrypoint, Redis subscriber, push loop
- `internal/push/worker.go` — subscribe to `msg:new`, check online, dispatch push
- `internal/push/sender.go` — FCM/APNs sender interface + dry-run impl

### Tests (alongside source files)
- `pkg/jwt/jwt_test.go`
- `pkg/middleware/auth_test.go`
- `internal/auth/handler_test.go`
- `internal/user/handler_test.go`
- `internal/device/handler_test.go`
- `internal/keys/handler_test.go`
- `internal/attachment/handler_test.go`
- `internal/conversation/handler_test.go`
- `internal/message/service_test.go`
- `internal/message/handler_test.go`
- `internal/sync/handler_test.go`
- `internal/ws/hub_test.go`
- `internal/ws/handler_test.go`
- `internal/push/worker_test.go`
- `tests/integration/message_flow_test.go`

---

## Task 1: Project Scaffolding

**Files:**
- Create: `.gitignore`
- Create: `backend/go.mod`
- Create: `backend/Makefile`

- [ ] **Step 1: Initialize git repo**

```bash
cd C:\pet\2431-messenger
git init
```

- [ ] **Step 2: Create .gitignore**

```gitignore
# Go
backend/bin/
*.exe
*.test
*.out

# IDE
.idea/
.vscode/
*.swp

# OS
.DS_Store
Thumbs.db

# Env
.env
*.env.local

# Docker
docker-compose.override.yml
```

- [ ] **Step 3: Initialize Go module**

```bash
cd backend
go mod init github.com/2431-messenger/backend
```

- [ ] **Step 4: Create Makefile**

```makefile
.PHONY: build test lint migrate-up migrate-down docker-up docker-down

build:
	go build -o bin/api ./cmd/api
	go build -o bin/messaging ./cmd/messaging
	go build -o bin/push ./cmd/push

test:
	go test ./... -v -race -count=1

lint:
	golangci-lint run ./...

migrate-up:
	migrate -path migrations -database "$(DATABASE_URL)" up

migrate-down:
	migrate -path migrations -database "$(DATABASE_URL)" down

docker-up:
	docker compose up -d

docker-down:
	docker compose down
```

- [ ] **Step 5: Create directory structure**

```bash
mkdir -p backend/cmd/api backend/cmd/messaging backend/cmd/push
mkdir -p backend/internal/auth backend/internal/user backend/internal/device
mkdir -p backend/internal/keys backend/internal/attachment backend/internal/conversation
mkdir -p backend/internal/message backend/internal/sync backend/internal/ws
mkdir -p backend/internal/push backend/internal/models
mkdir -p backend/pkg/config backend/pkg/database backend/pkg/jwt
mkdir -p backend/pkg/middleware backend/pkg/response backend/pkg/events
mkdir -p backend/migrations
```

- [ ] **Step 6: Commit**

```bash
git add -A
git commit -m "chore: scaffold project structure"
```

---

## Task 2: Docker Compose & Dockerfile

**Files:**
- Create: `docker-compose.yml`
- Create: `backend/Dockerfile`

- [ ] **Step 1: Create docker-compose.yml**

As specified in the design spec Section 8. All 6 services (postgres, redis, minio, api, messaging, push). Note: `JWT_SECRET` must be on both `api` and `messaging` services.

- [ ] **Step 2: Create multi-stage Dockerfile**

```dockerfile
FROM golang:1.22-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .

FROM builder AS build-api
RUN go build -o /bin/api ./cmd/api

FROM builder AS build-messaging
RUN go build -o /bin/messaging ./cmd/messaging

FROM builder AS build-push
RUN go build -o /bin/push ./cmd/push

FROM alpine:3.19 AS api
COPY --from=build-api /bin/api /bin/api
ENTRYPOINT ["/bin/api"]

FROM alpine:3.19 AS messaging
COPY --from=build-messaging /bin/messaging /bin/messaging
ENTRYPOINT ["/bin/messaging"]

FROM alpine:3.19 AS push
COPY --from=build-push /bin/push /bin/push
ENTRYPOINT ["/bin/push"]
```

Docker Compose `target` field selects the final runner stage by name: `api`, `messaging`, `push`. These match the spec's docker-compose.yml exactly.

- [ ] **Step 3: Verify infra starts**

```bash
docker compose up -d postgres redis minio
docker compose ps
```

Expected: 3 containers running (postgres:5432, redis:6379, minio:9000).

- [ ] **Step 4: Commit**

```bash
git add docker-compose.yml backend/Dockerfile
git commit -m "chore: add Docker Compose and multi-stage Dockerfile"
```

---

## Task 3: Database Migration

**Files:**
- Create: `backend/migrations/001_initial_schema.up.sql`
- Create: `backend/migrations/001_initial_schema.down.sql`

- [ ] **Step 1: Write up migration**

Full schema from spec Section 2. All tables: `users`, `devices`, `identity_keys`, `prekeys`, `conversations`, `conversation_members`, `messages`, `message_deliveries`, `attachments`. Include all indexes from the Key Indexes table. Use `CREATE EXTENSION IF NOT EXISTS "uuid-ossp"` for UUID generation.

```sql
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

CREATE TABLE users (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    email VARCHAR(255) UNIQUE NOT NULL,
    password_hash VARCHAR(255) NOT NULL,
    display_name VARCHAR(100),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE devices (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    platform VARCHAR(20) NOT NULL,
    push_token VARCHAR(500),
    auth_token_hash VARCHAR(255),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    last_seen_at TIMESTAMPTZ
);

CREATE TABLE identity_keys (
    device_id UUID PRIMARY KEY REFERENCES devices(id) ON DELETE CASCADE,
    identity_key BYTEA NOT NULL,
    signed_prekey BYTEA NOT NULL,
    signed_prekey_sig BYTEA NOT NULL,
    signed_prekey_id INTEGER NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE prekeys (
    id SERIAL PRIMARY KEY,
    device_id UUID NOT NULL REFERENCES devices(id) ON DELETE CASCADE,
    prekey_id INTEGER NOT NULL,
    public_key BYTEA NOT NULL,
    used BOOLEAN NOT NULL DEFAULT FALSE,
    consumed_at TIMESTAMPTZ,
    UNIQUE(device_id, prekey_id)
);

CREATE INDEX idx_prekeys_device_used ON prekeys(device_id, used);

CREATE TABLE conversations (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    type SMALLINT NOT NULL DEFAULT 1,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE conversation_members (
    conversation_id UUID NOT NULL REFERENCES conversations(id) ON DELETE CASCADE,
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    joined_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (conversation_id, user_id)
);

CREATE TABLE messages (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    conversation_id UUID NOT NULL REFERENCES conversations(id),
    sender_id UUID NOT NULL REFERENCES users(id),
    recipient_id UUID NOT NULL REFERENCES users(id),
    sender_device_id UUID NOT NULL REFERENCES devices(id),
    ciphertext BYTEA NOT NULL,
    message_type SMALLINT NOT NULL DEFAULT 1,
    timestamp TIMESTAMPTZ NOT NULL,
    server_timestamp TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_messages_conversation_ts ON messages(conversation_id, server_timestamp);
CREATE INDEX idx_messages_recipient_ts ON messages(recipient_id, server_timestamp);

CREATE TABLE message_deliveries (
    id SERIAL PRIMARY KEY,
    message_id UUID NOT NULL REFERENCES messages(id) ON DELETE CASCADE,
    device_id UUID NOT NULL REFERENCES devices(id),
    status SMALLINT NOT NULL DEFAULT 0,
    delivered_at TIMESTAMPTZ,
    UNIQUE(message_id, device_id)
);

CREATE INDEX idx_message_deliveries_device_status ON message_deliveries(device_id, status);

CREATE TABLE attachments (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    message_id UUID REFERENCES messages(id) ON DELETE SET NULL,
    storage_key VARCHAR(500) NOT NULL,
    encrypted_size BIGINT,
    content_type VARCHAR(100),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
```

- [ ] **Step 2: Write down migration**

```sql
DROP TABLE IF EXISTS attachments;
DROP TABLE IF EXISTS message_deliveries;
DROP TABLE IF EXISTS messages;
DROP TABLE IF EXISTS conversation_members;
DROP TABLE IF EXISTS conversations;
DROP TABLE IF EXISTS prekeys;
DROP TABLE IF EXISTS identity_keys;
DROP TABLE IF EXISTS devices;
DROP TABLE IF EXISTS users;
DROP EXTENSION IF EXISTS "uuid-ossp";
```

- [ ] **Step 3: Run migration against Docker Postgres**

```bash
docker compose up -d postgres
# Install migrate CLI if not available, then:
migrate -path backend/migrations -database "postgres://messenger:dev-password@localhost:5432/messenger?sslmode=disable" up
```

Expected: `1/u initial_schema` applied successfully.

- [ ] **Step 4: Verify schema**

```bash
docker compose exec postgres psql -U messenger -d messenger -c "\dt"
```

Expected: 9 tables listed.

- [ ] **Step 5: Commit**

```bash
git add backend/migrations/
git commit -m "feat: add initial database schema migration"
```

---

## Task 4: Shared Packages — Config, Database, Response Helpers

**Files:**
- Create: `backend/pkg/config/config.go`
- Create: `backend/pkg/database/postgres.go`
- Create: `backend/pkg/database/redis.go`
- Create: `backend/pkg/response/response.go`

- [ ] **Step 1: Install dependencies**

```bash
cd backend
go get github.com/jackc/pgx/v5/pgxpool
go get github.com/redis/go-redis/v9
go get github.com/go-chi/chi/v5
go get github.com/golang-jwt/jwt/v5
go get github.com/google/uuid
go get github.com/gorilla/websocket
go get github.com/minio/minio-go/v7
go get golang.org/x/crypto
go get github.com/stretchr/testify
```

- [ ] **Step 2: Create config package**

`backend/pkg/config/config.go` — struct with fields: `DatabaseURL`, `RedisURL`, `JWTSecret`, `MinioEndpoint`, `MinioAccessKey`, `MinioSecretKey`, `PushDryRun`, `Port`. Load from env with sensible defaults. One `Load()` function that returns `*Config`.

- [ ] **Step 3: Create postgres connection helper**

`backend/pkg/database/postgres.go` — `NewPostgresPool(ctx, databaseURL) (*pgxpool.Pool, error)`. Configure pool with max 25 connections, 5 min idle timeout. Ping on connect.

- [ ] **Step 4: Create redis connection helper**

`backend/pkg/database/redis.go` — `NewRedisClient(redisURL) (*redis.Client, error)`. Parse URL, ping on connect.

- [ ] **Step 5: Create response helpers**

`backend/pkg/response/response.go`:
- `JSON(w, status, data)` — writes `{"data": ...}` with status code
- `Error(w, status, code, message)` — writes `{"error": {"code": "...", "message": "..."}}` with status code
- Standard error codes as constants: `ErrValidation`, `ErrUnauthorized`, `ErrForbidden`, `ErrNotFound`, `ErrConflict`, `ErrRateLimited`, `ErrInternal`

- [ ] **Step 6: Commit**

```bash
git add backend/pkg/ backend/go.mod backend/go.sum
git commit -m "feat: add shared packages (config, database, response)"
```

---

## Task 5: Shared Packages — JWT and Auth Middleware

**Files:**
- Create: `backend/pkg/jwt/jwt.go`
- Create: `backend/pkg/jwt/jwt_test.go`
- Create: `backend/pkg/middleware/auth.go`
- Create: `backend/pkg/middleware/auth_test.go`
- Create: `backend/pkg/middleware/logging.go`

- [ ] **Step 1: Write JWT test**

`backend/pkg/jwt/jwt_test.go`:
- `TestCreateAccessToken` — create token, verify claims (user_id, device_id, exp = 15 min)
- `TestCreateRefreshToken` — create token, verify claims (user_id, device_id, exp = 30 days)
- `TestValidateToken_Valid` — create then validate, assert claims match
- `TestValidateToken_Expired` — create with past expiry, validate returns error
- `TestValidateToken_InvalidSignature` — validate with wrong secret, returns error

- [ ] **Step 2: Run tests, verify they fail**

```bash
cd backend && go test ./pkg/jwt/ -v
```

Expected: compilation error (package doesn't exist yet).

- [ ] **Step 3: Implement JWT package**

`backend/pkg/jwt/jwt.go`:
- `type Claims struct` with `UserID`, `DeviceID` UUIDs + `jwt.RegisteredClaims`
- `CreateAccessToken(secret, userID, deviceID) (string, error)` — 15 min expiry
- `CreateRefreshToken(secret, userID, deviceID) (string, error)` — 30 day expiry
- `ValidateToken(secret, tokenString) (*Claims, error)` — parse and validate

- [ ] **Step 4: Run tests, verify they pass**

```bash
cd backend && go test ./pkg/jwt/ -v
```

Expected: all 5 tests PASS.

- [ ] **Step 5: Write auth middleware test**

`backend/pkg/middleware/auth_test.go`:
- `TestAuthMiddleware_ValidToken` — send request with valid Bearer token, handler receives user_id in context
- `TestAuthMiddleware_MissingHeader` — no Authorization header, returns 401
- `TestAuthMiddleware_InvalidToken` — expired/bad token, returns 401
- `TestAuthMiddleware_MalformedHeader` — "Bearer" without token, returns 401

- [ ] **Step 6: Run tests, verify they fail**

```bash
cd backend && go test ./pkg/middleware/ -v
```

- [ ] **Step 7: Implement auth middleware**

`backend/pkg/middleware/auth.go`:
- `Auth(jwtSecret string) func(next http.Handler) http.Handler` — chi middleware
- Extract token from `Authorization: Bearer <token>` header
- Validate with `jwt.ValidateToken`
- Set `user_id` and `device_id` in request context via `context.WithValue`
- Helper functions: `UserIDFromContext(ctx)`, `DeviceIDFromContext(ctx)`

- [ ] **Step 8: Run tests, verify they pass**

```bash
cd backend && go test ./pkg/middleware/ -v
```

- [ ] **Step 9: Create logging middleware**

`backend/pkg/middleware/logging.go` — log method, path, status, duration using `log/slog`. Simple `wrapResponseWriter` to capture status code.

- [ ] **Step 10: Commit**

```bash
git add backend/pkg/jwt/ backend/pkg/middleware/
git commit -m "feat: add JWT and auth middleware with tests"
```

---

## Task 6: Shared Packages — Redis Events

**Files:**
- Create: `backend/pkg/events/types.go`
- Create: `backend/pkg/events/publisher.go`
- Create: `backend/pkg/events/subscriber.go`

- [ ] **Step 1: Create event type structs**

`backend/pkg/events/types.go`:
- Channel constants: `ChannelMsgNew = "msg:new"`, `ChannelMsgDelivered = "msg:delivered"`, `ChannelDeviceOnline = "device:online"`, `ChannelDeviceOffline = "device:offline"`
- `MsgNewEvent` struct: `MessageID`, `SenderID`, `RecipientID`, `RecipientDeviceID` UUIDs, `Timestamp` time.Time
- `MsgDeliveredEvent` struct: `MessageID`, `DeviceID` UUIDs, `DeliveredAt` time.Time
- `DeviceOnlineEvent` struct: `DeviceID`, `UserID` UUIDs, `InstanceID` string
- `DeviceOfflineEvent` struct: `DeviceID`, `UserID` UUIDs

- [ ] **Step 2: Create publisher**

`backend/pkg/events/publisher.go`:
- `type Publisher struct` wrapping `*redis.Client`
- `NewPublisher(client) *Publisher`
- `Publish(ctx, channel, event any) error` — JSON marshal + `client.Publish`

- [ ] **Step 3: Create subscriber**

`backend/pkg/events/subscriber.go`:
- `type Subscriber struct` wrapping `*redis.Client`
- `NewSubscriber(client) *Subscriber`
- `Subscribe(ctx, channel) (<-chan *redis.Message, func())` — returns message channel + cancel func

- [ ] **Step 4: Commit**

```bash
git add backend/pkg/events/
git commit -m "feat: add Redis pub/sub event types and helpers"
```

---

## Task 7: Domain Models

**Files:**
- Create: `backend/internal/models/user.go`
- Create: `backend/internal/models/device.go`
- Create: `backend/internal/models/keys.go`
- Create: `backend/internal/models/message.go`
- Create: `backend/internal/models/conversation.go`
- Create: `backend/internal/models/attachment.go`

- [ ] **Step 1: Create all model structs**

Each file contains the Go struct matching the database table, plus any request/response-specific structs.

`models/user.go`:
```go
type User struct {
    ID           uuid.UUID  `json:"id"`
    Email        string     `json:"email"`
    PasswordHash string     `json:"-"`
    DisplayName  *string    `json:"display_name,omitempty"`
    CreatedAt    time.Time  `json:"created_at"`
    UpdatedAt    time.Time  `json:"updated_at"`
}

type PublicUser struct {
    ID          uuid.UUID `json:"id"`
    DisplayName *string   `json:"display_name,omitempty"`
}
```

`models/device.go`:
```go
type Device struct {
    ID            uuid.UUID  `json:"id"`
    UserID        uuid.UUID  `json:"user_id"`
    Platform      string     `json:"platform"`
    PushToken     *string    `json:"push_token,omitempty"`
    AuthTokenHash *string    `json:"-"`
    CreatedAt     time.Time  `json:"created_at"`
    LastSeenAt    *time.Time `json:"last_seen_at,omitempty"`
}
```

`models/keys.go`:
```go
type IdentityKeys struct {
    DeviceID        uuid.UUID `json:"device_id"`
    IdentityKey     []byte    `json:"identity_key"`
    SignedPrekey    []byte    `json:"signed_prekey"`
    SignedPrekeySig []byte    `json:"signed_prekey_sig"`
    SignedPrekeyID  int       `json:"signed_prekey_id"`
    UpdatedAt       time.Time `json:"updated_at"`
}

type Prekey struct {
    ID        int        `json:"id"`
    DeviceID  uuid.UUID  `json:"device_id"`
    PrekeyID  int        `json:"prekey_id"`
    PublicKey []byte     `json:"public_key"`
    Used      bool       `json:"used"`
    ConsumedAt *time.Time `json:"consumed_at,omitempty"`
}

type KeyBundle struct {
    IdentityKey     []byte  `json:"identity_key"`
    SignedPrekey    []byte  `json:"signed_prekey"`
    SignedPrekeySig []byte  `json:"signed_prekey_sig"`
    SignedPrekeyID  int     `json:"signed_prekey_id"`
    OneTimePrekey   []byte  `json:"one_time_prekey,omitempty"`
    OneTimePrekeyID *int    `json:"one_time_prekey_id,omitempty"`
    PrekeysRemaining int   `json:"prekeys_remaining"`
}
```

`models/message.go`:
```go
type Message struct {
    ID              uuid.UUID `json:"id"`
    ConversationID  uuid.UUID `json:"conversation_id"`
    SenderID        uuid.UUID `json:"sender_id"`
    RecipientID     uuid.UUID `json:"recipient_id"`
    SenderDeviceID  uuid.UUID `json:"sender_device_id"`
    Ciphertext      []byte    `json:"ciphertext"`
    MessageType     int16     `json:"message_type"`
    Timestamp       time.Time `json:"timestamp"`
    ServerTimestamp time.Time `json:"server_timestamp"`
}

type MessageDelivery struct {
    ID          int        `json:"id"`
    MessageID   uuid.UUID  `json:"message_id"`
    DeviceID    uuid.UUID  `json:"device_id"`
    Status      int16      `json:"status"`
    DeliveredAt *time.Time `json:"delivered_at,omitempty"`
}
```

`models/conversation.go`:
```go
type Conversation struct {
    ID        uuid.UUID `json:"id"`
    Type      int16     `json:"type"` // 1=direct, 2=group
    CreatedAt time.Time `json:"created_at"`
    UpdatedAt time.Time `json:"updated_at"`
}

type ConversationMember struct {
    ConversationID uuid.UUID `json:"conversation_id"`
    UserID         uuid.UUID `json:"user_id"`
    JoinedAt       time.Time `json:"joined_at"`
}

type ConversationWithLastMessage struct {
    Conversation
    LastMessage *Message `json:"last_message,omitempty"`
}
```

`models/attachment.go`:
```go
type Attachment struct {
    ID            uuid.UUID  `json:"id"`
    MessageID     *uuid.UUID `json:"message_id,omitempty"`
    StorageKey    string     `json:"-"`
    EncryptedSize *int64     `json:"encrypted_size,omitempty"`
    ContentType   *string    `json:"content_type,omitempty"`
    CreatedAt     time.Time  `json:"created_at"`
}
```

- [ ] **Step 2: Verify compilation**

```bash
cd backend && go build ./internal/models/
```

- [ ] **Step 3: Commit**

```bash
git add backend/internal/models/
git commit -m "feat: add domain model structs"
```

---

## Task 8: API Service — Auth (Register + Login)

**Files:**
- Create: `backend/internal/auth/repository.go`
- Create: `backend/internal/auth/service.go`
- Create: `backend/internal/auth/handler.go`
- Create: `backend/internal/auth/handler_test.go`
- Create: `backend/cmd/api/main.go`

- [ ] **Step 1: Write auth handler tests**

`backend/internal/auth/handler_test.go` — use `httptest` + a mock repository interface.

Tests for register:
- `TestRegister_Success` — valid email+password+platform → 201, returns access_token + refresh_token + user object
- `TestRegister_DuplicateEmail` — existing email → 409 CONFLICT
- `TestRegister_InvalidInput` — missing email or password → 400 VALIDATION_ERROR
- `TestRegister_WeakPassword` — password < 8 chars → 400 VALIDATION_ERROR

Tests for login:
- `TestLogin_Success` — correct email+password → 200, returns tokens
- `TestLogin_WrongPassword` — incorrect password → 401 UNAUTHORIZED
- `TestLogin_UserNotFound` — nonexistent email → 401 UNAUTHORIZED

- [ ] **Step 2: Run tests, verify they fail**

```bash
cd backend && go test ./internal/auth/ -v
```

- [ ] **Step 3: Implement auth repository interface and mock**

`backend/internal/auth/repository.go`:
```go
type Repository interface {
    CreateUser(ctx context.Context, email, passwordHash string) (*models.User, error)
    GetUserByEmail(ctx context.Context, email string) (*models.User, error)
    CreateDevice(ctx context.Context, userID uuid.UUID, platform string) (*models.Device, error)
    GetDeviceByUserID(ctx context.Context, userID uuid.UUID) (*models.Device, error)
    UpdateDeviceAuthToken(ctx context.Context, deviceID uuid.UUID, tokenHash string) error
}
```

Create a `PostgresRepository` struct implementing this interface with real pgxpool queries.

- [ ] **Step 4: Implement auth service**

`backend/internal/auth/service.go`:
- `type Service struct` with `repo Repository`, `jwtSecret string`
- `Register(ctx, email, password, platform) (accessToken, refreshToken string, user *models.User, err error)`
  - Validate email format, password >= 8 chars
  - Hash password with bcrypt cost 12
  - Create user + device in DB
  - Create JWT pair
  - Store hashed refresh token in device
- `Login(ctx, email, password, platform) (accessToken, refreshToken string, user *models.User, err error)`
  - Find user by email
  - Verify bcrypt
  - Get/create device, invalidate old refresh token
  - Create JWT pair

- [ ] **Step 5: Implement auth handler**

`backend/internal/auth/handler.go`:
- `type Handler struct` with `service *Service`
- `Register(w, r)` — decode JSON body `{email, password, platform}`, call service, return tokens + user
- `Login(w, r)` — decode JSON body `{email, password, platform}`, call service, return tokens + user

- [ ] **Step 6: Run tests, verify they pass**

```bash
cd backend && go test ./internal/auth/ -v
```

- [ ] **Step 7: Implement refresh + logout handlers**

Add to handler_test.go:
- `TestRefresh_Success` — valid refresh token → new access token
- `TestRefresh_ExpiredToken` — expired refresh → 401
- `TestLogout_Success` — valid token → 200, refresh token invalidated

Implement:
- `service.Refresh(ctx, refreshToken) (newAccessToken, error)`
- `service.Logout(ctx, deviceID) error`
- `handler.Refresh(w, r)` and `handler.Logout(w, r)`

- [ ] **Step 8: Run all auth tests**

```bash
cd backend && go test ./internal/auth/ -v
```

- [ ] **Step 9: Wire up API service entrypoint**

`backend/cmd/api/main.go`:
- Load config
- Connect to Postgres, Redis, MinIO
- Create chi router
- Mount middleware (logging)
- Wire auth handler:
  - `POST /api/v1/auth/register` → auth.Register
  - `POST /api/v1/auth/login` → auth.Login
  - `POST /api/v1/auth/refresh` → auth.Refresh
  - `POST /api/v1/auth/logout` → auth.Logout (with auth middleware)
- Start HTTP server on config.Port (default 8080)

- [ ] **Step 10: Smoke test with Docker**

```bash
docker compose up -d postgres redis
cd backend && go run ./cmd/api
# In another terminal:
curl -X POST http://localhost:8080/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{"email":"test@example.com","password":"password123","platform":"android"}'
```

Expected: 201 with `{data: {access_token, refresh_token, user: {id, email}}}`.

- [ ] **Step 11: Commit**

```bash
git add backend/internal/auth/ backend/cmd/api/
git commit -m "feat: implement auth endpoints (register, login, refresh, logout)"
```

---

## Task 9: API Service — Users

**Files:**
- Create: `backend/internal/user/repository.go`
- Create: `backend/internal/user/handler.go`
- Create: `backend/internal/user/handler_test.go`
- Modify: `backend/cmd/api/main.go` — mount user routes

- [ ] **Step 1: Write user handler tests**

- `TestGetMe_Success` — authed request → 200, returns full user profile
- `TestUpdateMe_Success` — PATCH with `{display_name: "Alice"}` → 200
- `TestGetUser_Success` — GET `/users/:id` → 200, returns PublicUser (display_name only)
- `TestGetUser_NotFound` → 404
- `TestSearchByEmail_Found` — `?email=alice@example.com` → 200, returns PublicUser
- `TestSearchByEmail_NotFound` → 200, empty result

- [ ] **Step 2: Run tests, verify fail**

- [ ] **Step 3: Implement repository + handler**

`user/repository.go`:
```go
type Repository interface {
    GetByID(ctx, id uuid.UUID) (*models.User, error)
    UpdateDisplayName(ctx, id uuid.UUID, name string) error
    SearchByEmail(ctx, email string) (*models.PublicUser, error)
}
```

`user/handler.go`:
- `GetMe` — get user_id from context, fetch from DB
- `UpdateMe` — get user_id from context, update display_name
- `GetByID` — get :id from URL param, return PublicUser
- `SearchByEmail` — get email query param, return PublicUser or empty

- [ ] **Step 4: Run tests, verify pass**

- [ ] **Step 5: Mount routes in main.go**

```go
r.Route("/api/v1/users", func(r chi.Router) {
    r.Use(middleware.Auth(cfg.JWTSecret))
    r.Get("/me", userHandler.GetMe)
    r.Patch("/me", userHandler.UpdateMe)
    r.Get("/search", userHandler.SearchByEmail)
    r.Get("/{id}", userHandler.GetByID)
})
```

- [ ] **Step 6: Commit**

```bash
git add backend/internal/user/ backend/cmd/api/main.go
git commit -m "feat: implement user endpoints (profile, search)"
```

---

## Task 10: API Service — Devices

**Files:**
- Create: `backend/internal/device/repository.go`
- Create: `backend/internal/device/handler.go`
- Create: `backend/internal/device/handler_test.go`
- Modify: `backend/cmd/api/main.go`

- [ ] **Step 1: Write device handler tests**

- `TestRegisterDevice_Success` → 201
- `TestDeleteDevice_Success` → 204
- `TestDeleteDevice_NotOwned` → 403 (can't delete another user's device)
- `TestUpdatePushToken_Success` → 200

- [ ] **Step 2: Run tests, verify fail**

- [ ] **Step 3: Implement repository + handler**

`device/repository.go`:
```go
type Repository interface {
    Create(ctx, userID uuid.UUID, platform string) (*models.Device, error)
    Delete(ctx, deviceID uuid.UUID) error
    GetByID(ctx, deviceID uuid.UUID) (*models.Device, error)
    UpdatePushToken(ctx, deviceID uuid.UUID, token string) error
    GetByUserID(ctx, userID uuid.UUID) (*models.Device, error)
}
```

- [ ] **Step 4: Run tests, verify pass**

- [ ] **Step 5: Mount routes in main.go**

```go
r.Route("/api/v1/devices", func(r chi.Router) {
    r.Use(middleware.Auth(cfg.JWTSecret))
    r.Post("/", deviceHandler.Register)
    r.Delete("/{id}", deviceHandler.Delete)
    r.Put("/{id}/push-token", deviceHandler.UpdatePushToken)
})
```

- [ ] **Step 6: Commit**

```bash
git add backend/internal/device/ backend/cmd/api/main.go
git commit -m "feat: implement device endpoints (register, delete, push token)"
```

---

## Task 11: API Service — Keys (Signal Protocol)

**Files:**
- Create: `backend/internal/keys/repository.go`
- Create: `backend/internal/keys/handler.go`
- Create: `backend/internal/keys/handler_test.go`
- Modify: `backend/cmd/api/main.go`

- [ ] **Step 1: Write key handler tests**

- `TestUploadBundle_Success` — POST with identity_key + signed_prekey + prekeys[] → 201
- `TestUploadBundle_MissingFields` → 400
- `TestFetchBundle_Success` — GET with userId → 200, returns KeyBundle with one prekey consumed
- `TestFetchBundle_NoPrekeys` — all prekeys used → 200, returns bundle without one_time_prekey, `prekeys_remaining: 0`
- `TestFetchBundle_UserNotFound` → 404
- `TestReplenishPrekeys_Success` — POST with new prekeys[] → 201
- `TestUploadBundle_WrongDevice` — cannot upload keys for another user's device → 403

Note: The spec requires rate limiting (10/min per caller) on `GET /api/v1/keys/bundle/:userId`. This is deferred to match the "Known Limitations" section — Phase 1 has no rate limiting beyond basic per-IP throttling. Add a `// TODO: rate limit 10/min per caller` comment in the handler.

- [ ] **Step 2: Run tests, verify fail**

- [ ] **Step 3: Implement repository**

`keys/repository.go`:
```go
type Repository interface {
    UpsertIdentityKeys(ctx, deviceID uuid.UUID, keys *models.IdentityKeys) error
    GetIdentityKeys(ctx, deviceID uuid.UUID) (*models.IdentityKeys, error)
    InsertPrekeys(ctx, deviceID uuid.UUID, prekeys []models.Prekey) error
    ConsumeOnePrekey(ctx, deviceID uuid.UUID) (*models.Prekey, error)  // atomic: SELECT + UPDATE used=true
    CountUnusedPrekeys(ctx, deviceID uuid.UUID) (int, error)
    GetIdentityKeysByUserID(ctx, userID uuid.UUID) (*models.IdentityKeys, error)
}
```

`ConsumeOnePrekey` must be atomic — use `UPDATE prekeys SET used = true, consumed_at = NOW() WHERE id = (SELECT id FROM prekeys WHERE device_id = $1 AND used = false ORDER BY prekey_id LIMIT 1) RETURNING *`.

- [ ] **Step 4: Implement handler**

- `UploadBundle` — upsert identity keys + insert prekeys batch
- `FetchBundle` — get identity keys for the target user's device, consume one prekey, count remaining
- `ReplenishPrekeys` — insert new prekeys batch

- [ ] **Step 5: Run tests, verify pass**

- [ ] **Step 6: Mount routes in main.go**

```go
r.Route("/api/v1/keys", func(r chi.Router) {
    r.Use(middleware.Auth(cfg.JWTSecret))
    r.Post("/bundle", keysHandler.UploadBundle)
    r.Get("/bundle/{userId}", keysHandler.FetchBundle)
    r.Post("/prekeys", keysHandler.ReplenishPrekeys)
})
```

- [ ] **Step 7: Commit**

```bash
git add backend/internal/keys/ backend/cmd/api/main.go
git commit -m "feat: implement key management endpoints (bundle upload/fetch, prekey replenish)"
```

---

## Task 12: API Service — Attachments

**Files:**
- Create: `backend/internal/attachment/service.go`
- Create: `backend/internal/attachment/handler.go`
- Create: `backend/internal/attachment/handler_test.go`
- Modify: `backend/cmd/api/main.go`

- [ ] **Step 1: Write attachment handler tests**

- `TestGetUploadURL_Success` → 200, returns `{attachment_id, upload_url, expires_in}`
- `TestGetUploadURL_Unauthorized` → 401
- `TestGetDownloadURL_Success` → 200, returns `{download_url, expires_in}`
- `TestGetDownloadURL_NotFound` → 404
- `TestGetDownloadURL_Unauthorized` → 401

- [ ] **Step 2: Run tests, verify fail**

- [ ] **Step 3: Implement service + handler**

`attachment/service.go`:
- `type Service struct` wrapping `*minio.Client` and `pgxpool.Pool`
- `GenerateUploadURL(ctx) (attachmentID uuid.UUID, uploadURL string, err error)`
  - Create attachment row in DB (with `message_id = NULL`, filled later)
  - Generate presigned PUT URL for `attachments/<uuid>` with 15 min expiry
- `GenerateDownloadURL(ctx, attachmentID) (downloadURL string, err error)`
  - Look up attachment by ID, generate presigned GET URL with 15 min expiry

Ensure MinIO bucket `attachments` is created at startup (create if not exists).

- [ ] **Step 4: Run tests, verify pass**

- [ ] **Step 5: Mount routes in main.go**

```go
r.Route("/api/v1/attachments", func(r chi.Router) {
    r.Use(middleware.Auth(cfg.JWTSecret))
    r.Post("/upload-url", attachmentHandler.GetUploadURL)
    r.Get("/{id}/download-url", attachmentHandler.GetDownloadURL)
})
```

- [ ] **Step 6: Commit**

```bash
git add backend/internal/attachment/ backend/cmd/api/main.go
git commit -m "feat: implement attachment endpoints (presigned upload/download URLs)"
```

---

## Task 13: API Service — Conversations

**Files:**
- Create: `backend/internal/conversation/repository.go`
- Create: `backend/internal/conversation/handler.go`
- Create: `backend/internal/conversation/handler_test.go`
- Modify: `backend/cmd/api/main.go`

- [ ] **Step 1: Write conversation handler tests**

- `TestCreateConversation_Success` — `{participant_id: <user_id>}` → 201, returns conversation with both members
- `TestCreateConversation_AlreadyExists` — same pair → returns existing conversation (idempotent)
- `TestCreateConversation_SelfChat` — own user_id → 400
- `TestListConversations_Success` → 200, returns list with latest message per conversation
- `TestListConversations_Empty` → 200, empty array

- [ ] **Step 2: Run tests, verify fail**

- [ ] **Step 3: Implement repository**

```go
type Repository interface {
    FindDirectConversation(ctx, userA, userB uuid.UUID) (*models.Conversation, error)
    Create(ctx, type_ int16, memberIDs []uuid.UUID) (*models.Conversation, error)
    ListByUserID(ctx, userID uuid.UUID) ([]ConversationWithLastMessage, error)
}
```

`ListByUserID` query joins `conversations` → `conversation_members` → `messages` (latest by `server_timestamp`) to return conversation list with last message preview.

- [ ] **Step 4: Implement handler + run tests**

- [ ] **Step 5: Mount routes in main.go**

```go
r.Route("/api/v1/conversations", func(r chi.Router) {
    r.Use(middleware.Auth(cfg.JWTSecret))
    r.Post("/", conversationHandler.Create)
    r.Get("/", conversationHandler.List)
})
```

- [ ] **Step 6: Commit**

```bash
git add backend/internal/conversation/ backend/cmd/api/main.go
git commit -m "feat: implement conversation endpoints (create, list)"
```

---

## Task 14: Messaging Service — WebSocket Hub

**Files:**
- Create: `backend/internal/ws/hub.go`
- Create: `backend/internal/ws/client.go`
- Create: `backend/internal/ws/handler.go`
- Create: `backend/internal/ws/hub_test.go`

- [ ] **Step 1: Write hub tests**

- `TestHub_RegisterClient` — register a client, verify it's tracked
- `TestHub_UnregisterClient` — unregister, verify removed
- `TestHub_SendToUser` — register two clients, send to one by user_id, verify delivered
- `TestHub_SendToOfflineUser` — send to unregistered user_id, returns false (not delivered)

- [ ] **Step 2: Run tests, verify fail**

- [ ] **Step 3: Implement Hub**

`ws/hub.go`:
```go
type Hub struct {
    clients    map[uuid.UUID]*Client   // device_id → client
    userDevices map[uuid.UUID]uuid.UUID // user_id → device_id (Phase 1: single device)
    register   chan *Client
    unregister chan *Client
    mu         sync.RWMutex
    redis      *redis.Client
    publisher  *events.Publisher
}

func (h *Hub) Run(ctx context.Context)  // goroutine: process register/unregister
func (h *Hub) Register(client *Client)
func (h *Hub) Unregister(client *Client)
func (h *Hub) SendToUser(userID uuid.UUID, msg []byte) bool
func (h *Hub) IsOnline(deviceID uuid.UUID) bool
```

On register: set Redis key `ws:device:<device_id>`, publish `device:online`.
On unregister: delete Redis key, publish `device:offline`.

- [ ] **Step 4: Implement Client**

`ws/client.go`:
```go
type Client struct {
    DeviceID uuid.UUID
    UserID   uuid.UUID
    Conn     *websocket.Conn
    Hub      *Hub
    Send     chan []byte
}

func (c *Client) ReadPump()   // read frames from WS, dispatch to message handler
func (c *Client) WritePump()  // write frames from Send channel to WS
```

- [ ] **Step 5: Implement WS upgrade handler**

`ws/handler.go`:
- `HandleUpgrade(hub, jwtSecret, messageRepo) http.HandlerFunc`
- Extract `token` from query param `?token=<JWT>`
- Validate JWT → get user_id, device_id
- If invalid → respond 401, don't upgrade
- Upgrade to WebSocket via `gorilla/websocket.Upgrader`
- Create Client, register with Hub
- Start ReadPump and WritePump goroutines
- **Flush pending messages**: after registration, query `messageRepo.GetPendingForDevice(deviceID)` and send all pending messages immediately through the new connection

- [ ] **Step 6: Write WS handler tests**

`ws/handler_test.go`:
- `TestHandleUpgrade_ValidToken` — connect with valid JWT in query param → connection upgraded
- `TestHandleUpgrade_InvalidToken` — connect with bad JWT → 401, no upgrade
- `TestHandleUpgrade_MissingToken` — connect with no token → 401

- [ ] **Step 7: Run tests, verify pass**

- [ ] **Step 8: Commit**

```bash
git add backend/internal/ws/
git commit -m "feat: implement WebSocket hub, client, and upgrade handler"
```

---

## Task 15: Messaging Service — Message Ingestion

**Dependencies:** Task 10 (`internal/device` for device resolution), Task 13 (`internal/conversation` for conversation resolution)

**Files:**
- Create: `backend/internal/message/repository.go`
- Create: `backend/internal/message/service.go`
- Create: `backend/internal/message/service_test.go`
- Create: `backend/internal/message/handler.go`
- Create: `backend/internal/message/handler_test.go`

- [ ] **Step 1: Write message service tests**

- `TestIngestMessage_Success` — valid params → message + delivery created, event published, ack returned
- `TestIngestMessage_RecipientNotFound` → error with code `INVALID_RECIPIENT`
- `TestIngestMessage_NoRecipientDevice` → error with code `INVALID_RECIPIENT`
- `TestIngestMessage_AutoCreatesConversation` — no conversation exists between sender/recipient → creates one automatically
- `TestIngestMessage_ReusesExistingConversation` — conversation already exists → uses it

- [ ] **Step 2: Run tests, verify fail**

- [ ] **Step 3: Implement message repository**

```go
type Repository interface {
    Create(ctx, msg *models.Message) error
    CreateDelivery(ctx, messageID, deviceID uuid.UUID) error
    UpdateDeliveryStatus(ctx, messageID, deviceID uuid.UUID, status int16) error
    GetPendingForDevice(ctx, deviceID uuid.UUID) ([]models.Message, error)
}
```

- [ ] **Step 4: Implement message service**

`message/service.go`:
```go
type Service struct {
    repo         Repository
    deviceRepo   device.Repository        // to resolve user → device
    convRepo     conversation.Repository  // to resolve/create conversation
    hub          *ws.Hub
    publisher    *events.Publisher
}

func (s *Service) Ingest(ctx, senderID, senderDeviceID, recipientID uuid.UUID,
    ciphertext []byte, messageType int16,
    clientTimestamp time.Time) (*models.Message, error)
```

Note: `message/service.go` imports `internal/device` and `internal/conversation` — cross-package dependencies required for device and conversation resolution.

Ingest flow:
1. Resolve recipient's device: `deviceRepo.GetByUserID(recipientID)` — if not found, return `INVALID_RECIPIENT` error
2. **Resolve conversation**: `convRepo.FindDirectConversation(senderID, recipientID)` — if not found, `convRepo.Create(1, [senderID, recipientID])` to auto-create
3. Create message row (with resolved `conversation_id`)
4. Create message_delivery row (status=pending)
5. Publish `msg:new` to Redis
6. Try `hub.SendToUser(recipientID, messageJSON)` — if online, mark delivered and publish `msg:delivered`
7. Return message

Note: `conversation_id` is NOT in the client's `send_message` frame. The server resolves it from `(sender_id, recipient_id)`. This keeps the client simple and the conversation model server-managed.

- [ ] **Step 5: Run service tests, verify pass**

- [ ] **Step 6: Write HTTP handler tests**

`message/handler_test.go`:
- `TestSendMessage_HTTP_Success` — POST `/messaging/v1/messages` with valid body → 201 with message_id
- `TestSendMessage_HTTP_Unauthorized` → 401
- `TestSendMessage_HTTP_InvalidBody` → 400

- [ ] **Step 7: Implement HTTP handler**

`message/handler.go`:
- `SendHTTP(w, r)` — decode body (matches send_message WS frame, no conversation_id needed), call `service.Ingest`, return `{message_id}`

- [ ] **Step 8: Wire WebSocket message handling with ack/error frames**

In `ws/client.go` ReadPump: when a `send_message` frame is received:
1. Call `messageService.Ingest`
2. On success → send `ack` frame back to sender: `{"type":"ack","id":"<client-uuid>","message_id":"<server-uuid>"}`
3. On error → send `error` frame: `{"type":"error","id":"<client-uuid>","code":"INVALID_RECIPIENT","reason":"..."}`

When an `ack_received` frame is received:
1. Call `messageRepo.UpdateDeliveryStatus(messageID, deviceID, 1)` (delivered)
2. Publish `msg:delivered` to Redis

WebSocket error codes (from spec): `INVALID_RECIPIENT`, `NO_KEYS`, `INVALID_PAYLOAD`, `RATE_LIMITED`.

- [ ] **Step 9: Run all tests, verify pass**

- [ ] **Step 10: Commit**

```bash
git add backend/internal/message/
git commit -m "feat: implement message ingestion (WebSocket + HTTP)"
```

---

## Task 16: Messaging Service — Sync Endpoint

**Files:**
- Create: `backend/internal/sync/handler.go`
- Create: `backend/internal/sync/service.go`
- Create: `backend/internal/sync/handler_test.go`

- [ ] **Step 1: Write sync handler tests**

- `TestSync_Success` — `?cursor=<timestamp>&limit=10` → 200, returns messages, next_cursor, has_more
- `TestSync_NoCursor` — first sync, returns all messages → 200
- `TestSync_Empty` → 200, empty messages array, has_more=false
- `TestSync_ReplenishPrekeys` — when prekey count < 20 → response has `replenish_prekeys: true`

- [ ] **Step 2: Run tests, verify fail**

- [ ] **Step 3: Implement service + handler**

`sync/service.go`:
```go
type Service struct {
    messageRepo message.Repository
    keysRepo    keys.Repository
}

type SyncResponse struct {
    Messages         []models.Message `json:"messages"`
    NextCursor       *time.Time       `json:"next_cursor,omitempty"`
    HasMore          bool             `json:"has_more"`
    ReplenishPrekeys bool             `json:"replenish_prekeys"`
}

func (s *Service) Sync(ctx, userID, deviceID uuid.UUID, cursor *time.Time, limit int) (*SyncResponse, error)
```

Query: `SELECT * FROM messages WHERE recipient_id = $1 AND server_timestamp > $2 ORDER BY server_timestamp ASC LIMIT $3+1`. If `limit+1` rows returned → `has_more = true`, trim to `limit`.

Check prekey count: `keysRepo.CountUnusedPrekeys(deviceID)` — if < 20, set `replenish_prekeys = true`.

- [ ] **Step 4: Run tests, verify pass**

- [ ] **Step 5: Commit**

```bash
git add backend/internal/sync/
git commit -m "feat: implement sync endpoint with cursor-based pagination"
```

---

## Task 17: Messaging Service — Entrypoint

**Files:**
- Create: `backend/cmd/messaging/main.go`

- [ ] **Step 1: Wire up messaging service**

`cmd/messaging/main.go`:
- Load config
- Connect to Postgres, Redis
- Create Hub, start `hub.Run()` goroutine
- Create message service with hub + repos + publisher
- Create sync service with repos
- **Start Redis subscriber goroutine for `msg:delivered`**: subscribe to `msg:delivered` channel. On each event, find the sender's WebSocket connection via `hub.SendToUser(senderID, deliveredFrame)` where `deliveredFrame = {"type":"delivered","message_id":"...","device_id":"..."}`. This relays delivery confirmations back to the sender in real-time.
- Create chi router:
  - `GET /ws` → ws.HandleUpgrade (no auth middleware, auth is in query param)
  - `POST /messaging/v1/messages` → message.SendHTTP (with auth middleware)
  - `GET /messaging/v1/sync` → sync.Handle (with auth middleware)
- Start HTTP server on port 8081
- Handle graceful shutdown (context cancellation, close hub, close subscribers)

- [ ] **Step 2: Smoke test**

```bash
docker compose up -d postgres redis
cd backend && go run ./cmd/messaging &
# Test sync endpoint:
TOKEN=$(curl -s -X POST http://localhost:8080/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{"email":"test@test.com","password":"password123","platform":"android"}' | jq -r '.data.access_token')
curl -H "Authorization: Bearer $TOKEN" http://localhost:8081/messaging/v1/sync
```

Expected: `{"data":{"messages":[],"has_more":false,"replenish_prekeys":true}}`

- [ ] **Step 3: Commit**

```bash
git add backend/cmd/messaging/
git commit -m "feat: wire up messaging service entrypoint"
```

---

## Task 18: Push Service

**Files:**
- Create: `backend/internal/push/worker.go`
- Create: `backend/internal/push/sender.go`
- Create: `backend/internal/push/worker_test.go`
- Create: `backend/cmd/push/main.go`

- [ ] **Step 1: Write push worker tests**

- `TestWorker_OfflineDevice_SendsPush` — device offline in Redis → calls sender.Send with push token
- `TestWorker_OnlineDevice_SkipsPush` — device online in Redis → does NOT call sender.Send
- `TestWorker_NoPushToken_Skips` — device has no push token → skips without error

- [ ] **Step 2: Run tests, verify fail**

- [ ] **Step 3: Implement sender interface**

`push/sender.go`:
```go
type Sender interface {
    Send(ctx context.Context, pushToken string, platform string, payload []byte) error
}

type DryRunSender struct{}

func (s *DryRunSender) Send(ctx context.Context, pushToken, platform string, payload []byte) error {
    slog.Info("push: dry run", "token", pushToken, "platform", platform, "payload", string(payload))
    return nil
}
```

- [ ] **Step 4: Implement worker**

`push/worker.go`:
```go
type Worker struct {
    subscriber *events.Subscriber
    redis      *redis.Client
    db         *pgxpool.Pool
    sender     Sender
}

func (w *Worker) Run(ctx context.Context) error
```

Run loop:
1. Subscribe to `msg:new` channel
2. On each event: unmarshal `MsgNewEvent`
3. Check `EXISTS ws:device:<recipient_device_id>` in Redis
4. If online → skip
5. If offline → query `devices` table for push_token
6. If no push_token → skip
7. Call `sender.Send` with minimal payload: `{"type":"sync","timestamp":"..."}`

- [ ] **Step 5: Run tests, verify pass**

- [ ] **Step 6: Wire entrypoint**

`cmd/push/main.go`:
- Load config
- Connect to Postgres, Redis
- Create DryRunSender (if `PUSH_DRY_RUN=true`) or real FCM/APNs sender
- Create Worker, call `worker.Run(ctx)`
- Block on context cancellation (graceful shutdown via signal)

- [ ] **Step 7: Commit**

```bash
git add backend/internal/push/ backend/cmd/push/
git commit -m "feat: implement push service worker with dry-run mode"
```

---

## Task 19: Integration Test — Full Message Flow

**Files:**
- Create: `backend/tests/integration/message_flow_test.go`

- [ ] **Step 1: Write integration test**

This test requires a running Postgres and Redis (use Docker or testcontainers).

```go
func TestFullMessageFlow(t *testing.T) {
    // Setup: start Postgres + Redis (or use testcontainers)
    // 1. Register Alice
    // 2. Register Bob
    // 3. Alice uploads key bundle
    // 4. Bob uploads key bundle
    // 5. Alice fetches Bob's key bundle → gets prekey consumed
    // 6. Alice creates conversation with Bob
    // 7. Alice sends message to Bob via HTTP fallback (POST /messaging/v1/messages)
    // 8. Bob syncs (GET /messaging/v1/sync) → receives Alice's message
    // 9. Verify message_deliveries row exists with status=pending
    // 10. Bob connects via WebSocket, receives pending messages
    // 11. Bob sends ack_received → delivery status updated to delivered
}
```

- [ ] **Step 2: Run integration test**

```bash
docker compose up -d postgres redis
cd backend && go test ./tests/integration/ -v -tags=integration
```

- [ ] **Step 3: Commit**

```bash
git add backend/tests/
git commit -m "test: add full message flow integration test"
```

---

## Task 20: Docker Compose Full Stack Test

- [ ] **Step 1: Build and start all services**

```bash
docker compose up --build -d
docker compose ps
```

Expected: all 6 containers running (postgres, redis, minio, api, messaging, push).

- [ ] **Step 2: Run migration**

```bash
docker compose exec api /bin/sh -c "migrate -path /migrations -database $DATABASE_URL up"
```

Or add a `migrate` service to docker-compose.yml that runs migrations on startup.

- [ ] **Step 3: Manual end-to-end test**

```bash
# Register two users
curl -X POST http://localhost:8080/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{"email":"alice@test.com","password":"password123","platform":"android"}'

curl -X POST http://localhost:8080/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{"email":"bob@test.com","password":"password123","platform":"ios"}'

# Search for Bob
curl -H "Authorization: Bearer <alice_token>" \
  "http://localhost:8080/api/v1/users/search?email=bob@test.com"

# Send message (via HTTP fallback)
curl -X POST http://localhost:8081/messaging/v1/messages \
  -H "Authorization: Bearer <alice_token>" \
  -H "Content-Type: application/json" \
  -d '{"recipient_id":"<bob_id>","ciphertext":"dGVzdA==","message_type":1,"timestamp":"2026-03-23T12:00:00Z"}'

# Bob syncs
curl -H "Authorization: Bearer <bob_token>" \
  "http://localhost:8081/messaging/v1/sync"

# Check push service logs
docker compose logs push
```

Expected: push service logs "dry run" push notification for Bob's message.

- [ ] **Step 4: Commit any fixes**

- [ ] **Step 5: Final commit**

```bash
git add -A
git commit -m "chore: verify full Docker Compose stack"
```

---

## Summary

| Task | Component | Key Deliverable |
|------|-----------|-----------------|
| 1 | Scaffolding | Git repo, Go module, directory structure |
| 2 | Docker | docker-compose.yml, multi-stage Dockerfile |
| 3 | Database | Full schema migration (9 tables, indexes) |
| 4 | Shared | Config, Postgres/Redis connections, response helpers |
| 5 | Shared | JWT create/validate + auth middleware (tested) |
| 6 | Shared | Redis pub/sub event types and helpers |
| 7 | Models | All domain model structs |
| 8 | API | Auth: register, login, refresh, logout (tested) |
| 9 | API | Users: profile, search (tested) |
| 10 | API | Devices: register, delete, push token (tested) |
| 11 | API | Keys: bundle upload/fetch, prekey replenish (tested) |
| 12 | API | Attachments: presigned upload/download URLs (tested) |
| 13 | API | Conversations: create, list (tested) |
| 14 | Messaging | WebSocket hub + client + upgrade (tested) |
| 15 | Messaging | Message ingestion: WS + HTTP (tested) |
| 16 | Messaging | Sync endpoint with cursor pagination (tested) |
| 17 | Messaging | Service entrypoint wiring |
| 18 | Push | Worker: Redis subscriber + dry-run sender (tested) |
| 19 | Integration | Full message flow test |
| 20 | Docker | Full stack verification |
