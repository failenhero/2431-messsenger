# Phase 1 — System Architecture Overview

## Service Topology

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
│ • Users      │ │ • Msg ingest    │ │
│ • Devices    │ │ • Delivery      │ │
│ • Keys       │ │ • Sync          │ │
│ • Attachments│ │ • Polling API   │ │
└──────┬───────┘ └───────┬─────────┘ │
       │                 │           │
       │    ┌────────────┘           │
       │    │                        │
       ▼    ▼                        ▼
┌──────────────┐  ┌───────────┐  ┌──────────────┐
│  PostgreSQL  │  │  Redis    │  │ Push Service │
│  :5432       │  │  :6379    │  │  :8082       │
│              │  │           │  │              │
│ • users      │  │ • pub/sub │  │ • FCM/APNs   │
│ • devices    │  │ • sessions│  │ • Wake-up    │
│ • messages   │  │ • rate    │  └──────────────┘
│ • keys       │  │   limit   │
│ • groups     │  └───────────┘
└──────────────┘
       │
┌──────────────┐
│    MinIO     │
│  :9000       │
│ • Encrypted  │
│   attachments│
└──────────────┘
```

## Service Responsibilities

| Service               | Port | Owns                                                                                       | Talks to                                                                           |
|-----------------------|------|--------------------------------------------------------------------------------------------|------------------------------------------------------------------------------------|
| **API Service**       | 8080 | Users, devices, auth (JWT), keys (prekeys/identity), attachment upload URLs                | PostgreSQL, MinIO, Redis (publish events)                                          |
| **Messaging Service** | 8081 | WebSocket connections, message ingestion + storage, delivery status, sync/polling endpoint | PostgreSQL, Redis (subscribe + publish, session tracking)                          |
| **Push Service**      | 8082 | FCM/APNs delivery                                                                          | PostgreSQL (read-only: undelivered messages), Redis (subscribe to delivery events) |

## Inter-Service Communication

- No direct HTTP calls between services
- Redis pub/sub channels: `msg:new`, `msg:delivered`, `device:online`, `device:offline`
- All services read/write PostgreSQL directly within their domain boundaries
