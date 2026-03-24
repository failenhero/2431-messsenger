# Phase 1 — Docker Compose & Local Development

## Service Topology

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

## Docker Compose Configuration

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
    ports: ["9000:9000", "9001:9001"]    # 9001 = web console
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

  push:
    build: { context: ./backend, dockerfile: Dockerfile, target: push }
    depends_on: [postgres, redis]
    environment:
      DATABASE_URL: postgres://messenger:dev-password@postgres:5432/messenger?sslmode=disable
      REDIS_URL: redis://redis:6379
      PUSH_DRY_RUN: "true"    # logs instead of calling FCM/APNs

volumes:
  pgdata:
```

## Key Points

- Multi-stage Dockerfile with `api`, `messaging`, `push` build targets — single Dockerfile, three binaries
- `PUSH_DRY_RUN=true` for local dev — Push Service just logs
- MinIO web console on `:9001` for inspecting attachments
- All services share the same `DATABASE_URL` — shared PostgreSQL as per Approach C
- Migrations run as an init container or a `make migrate` command before starting services
