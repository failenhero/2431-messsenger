# Secure Messenger Project – System Architecture & Development Plan

## 1. Objective

Build a **highly reliable, privacy-first mobile messenger** optimized for:

* Operation in unstable and constrained networks
* No requirement for VPN or user-side configuration
* Standard internet traffic patterns (HTTPS, WebSocket, WebRTC)
* End-to-end encryption (E2E)
* Offline-first behavior
* Multi-device support

The system must prioritize **resilience, delivery guarantees, and simplicity of network behavior**, not exotic protocols.

---

## 2. Core Principles

1. **Transport Agnostic Communication**

   * WebSocket (primary)
   * HTTPS polling fallback
   * Push-triggered sync
   * Offline queue with retry

2. **End-to-End Encryption by Default**

   * Use Signal Protocol
   * Server must never access plaintext

3. **Store-and-Forward Messaging**

   * Messages persist until delivered to all recipient devices

4. **Offline-First UX**

   * App must function without network
   * Sync when connection is restored

5. **Multi-Device Architecture (from day one)**

   * Each device has independent identity keys
   * Delivery per device

6. **Separation of Concerns**

   * API, realtime, delivery, and crypto services must be logically decoupled
   * Start with consolidated services; split into dedicated microservices when scaling demands it

---

## 3. Technology Stack (No Compromises)

### Mobile Client

* **Flutter (Dart)**
* Local DB: SQLite (encrypted)
* Secure storage: Keychain (iOS), Keystore (Android)
* Signal Protocol (libsignal-compatible implementation)
* WebSocket + HTTP client
* WebRTC (calls)
* Push: FCM + APNs

---

### Backend (Go-first architecture, monorepo)

#### Phase 1 Services (3 consolidated services)

* **API Service (Go)**

  * REST/JSON over HTTPS
  * Auth, users, devices, groups
  * Key management (identity keys, prekeys, device keys)

* **Messaging Service (Go)**

  * WebSocket gateway (WSS) — connection/session management
  * Message routing and delivery
  * Device fan-out with retry logic
  * Delta sync (cursor-based) and state reconciliation

* **Push Service (Go)**

  * APNs / FCM integration
  * Wake-up notifications

#### Future Service Extraction (Phase 2+)

As load grows, split out from the consolidated services:

* **Realtime Gateway** — extracted from Messaging Service
* **Delivery Service** — extracted from Messaging Service
* **Sync Service** — extracted from Messaging Service
* **Key Service** — extracted from API Service
* **Call Signaling Service** — new service for WebRTC (Phase 2)

---

### Supporting Components

* **PostgreSQL**

  * Primary database

* **Redis**

  * Ephemeral state
  * Session tracking
  * Rate limiting

* **Object Storage (S3-compatible)**

  * Encrypted attachments

* **TURN Server (Phase 2+)**

  * WebRTC fallback relay

* **SFU (Phase 3)**

  * Group calls

---

## 4. Network Model

All traffic must use **standard protocols only**:

* HTTPS (TLS 1.3)
* WebSocket over HTTPS (WSS)
* WebRTC (ICE/STUN/TURN)
* Push via APNs/FCM

No custom transport protocols.

---

## 5. Transport Strategy (Critical)

Client must implement a **transport ladder**:

1. WebSocket (primary)
2. Long polling fallback
3. Push-triggered sync
4. Offline queue + retry

### Behavior Rules

* Detect unstable connections
* Auto-switch transport modes
* Retry with exponential backoff
* Never lose messages

---

## 6. Message Flow

### Sending

1. Message created on client
2. Encrypted using Signal Protocol
3. Stored locally
4. Sent to API
5. Stored as encrypted envelope
6. Delivery service distributes to recipient devices

### Receiving

1. Via WebSocket OR
2. Via sync (polling) OR
3. Triggered by push

---

## 7. Data Model (High-Level)

### Users

* id
* created_at

### Devices

* device_id
* user_id
* public_key
* push_token
* platform

### Messages (Encrypted Only)

* message_id
* sender_device_id
* recipient_id / group_id
* ciphertext
* timestamp
* delivery_status (per device)

### Groups

* group_id
* members

---

## 8. Client Architecture (Flutter)

### Core Modules

* UI Layer
* Local DB (encrypted)
* Signal Protocol store
* Transport Manager
* Sync Engine
* Message Queue (outbound)
* Push Handler
* Reconnect Manager
* Media/WebRTC Engine

---

## 9. Key Features (Phased Development)

### Phase 1 (MVP)

* User registration
* Device registration
* 1:1 messaging (E2E)
* WebSocket + polling fallback
* Push notifications (wake-up)
* Local message storage
* Attachment upload/download (encrypted)

---

### Phase 2

* Groups
* Voice messages
* WebRTC 1:1 calls (+ Call Signaling Service)
* Improved reconnect logic
* Multi-device sync
* Service extraction as needed (Realtime Gateway, Delivery, Sync, Key Service)

---

### Phase 3

* Group calls (SFU)
* Disappearing messages
* Desktop client
* Backup/export (encrypted)

---

## 10. Security Requirements

* No plaintext messages on server
* All attachments encrypted client-side
* Keys stored securely on device
* TLS everywhere
* Minimal metadata retention

---

## 11. Reliability Requirements

* Multi-endpoint backend support
* Automatic reconnect
* Message deduplication
* Idempotent APIs
* Retry-safe operations

---

## 12. Deployment Strategy

* Multi-region (minimum 2 regions)
* Load balancing
* Health-based failover
* Rolling updates
* Observability (logs, metrics, tracing)

---

## 13. Repository Structure (Monorepo)

```
/mobile                  (Flutter app)
/backend
  /cmd
    /api                 (API Service entrypoint)
    /messaging           (Messaging Service entrypoint)
    /push                (Push Service entrypoint)
  /internal
    /auth                (authentication logic)
    /user                (user domain)
    /device              (device domain)
    /keys                (Signal Protocol key management)
    /message             (message domain)
    /delivery            (routing, fan-out, retry)
    /sync                (delta sync, reconciliation)
    /websocket           (WebSocket gateway)
    /push                (APNs/FCM integration)
    /storage             (database layer)
  /pkg                   (shared utilities, middleware)
  /migrations            (PostgreSQL migrations)
/infra                   (Docker, deployment configs)
```

---

## 14. What NOT to Do

* Do not rely on a single persistent connection
* Do not store plaintext messages
* Do not couple realtime with business logic
* Do not assume stable network
* Do not use non-standard protocols

---

## 15. Expected Output from Claude Code

Claude must:

1. Generate 3 backend services in Go (API, Messaging, Push) as a monorepo
2. Generate Flutter mobile app
3. Implement Signal Protocol integration
4. Implement WebSocket + polling fallback
5. Implement message queue + sync system
6. Provide database schema (PostgreSQL)
7. Provide API specifications
8. Provide deployment configs (Docker Compose for local dev)

---

## 16. Final Goal

A **production-ready, resilient, secure messenger** that:

* Works in unstable networks
* Requires no user configuration
* Uses only standard internet protocols
* Ensures message delivery and privacy

---