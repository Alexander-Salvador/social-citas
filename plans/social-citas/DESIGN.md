# Social Citas — Design Document

## 1. Project Overview

**Nombre:** Social Citas
**Tipo:** Dating app con modo dual de identidad (Normal + Anónimo)
**Mercado:** Perú (Fase 1), expansión LATAM
**Fase actual:** Rebuild from scratch — diseño profesional + implementación MVP

## 2. Tech Stack

### Frontend
- **Framework:** React 19 + Vite + TypeScript
- **Estilos:** Tailwind CSS v4
- **Estado:** Zustand (store global)
- **Testing:** Vitest + Playwright (E2E)
- **Package manager:** pnpm

### Backend
- **Lenguaje:** Go 1.25+
- **Database:** SQLite (CGO-free, modernc.org/sqlite)
- **Auth:** JWT ( HS256 )
- **Servidor:** net/http estándar (no framework pesado)
- **Testing:** Go testing (17+ tests)

### Infrastructure
- **Deploy:** Fly.io (Dockerfile + fly.toml)
- **Observabilidad:** Sentry (Go)

## 3. Architecture

```
┌─────────────────┐     ┌─────────────────┐     ┌─────────────────┐
│   React 19      │────▶│   Go REST API   │────▶│    SQLite       │
│   Frontend      │     │   :8080         │     │    Database     │
│   Vite dev      │     │                 │     │                 │
└─────────────────┘     └─────────────────┘     └─────────────────┘
        │                       │
        │                       └─ Chat expiration worker (goroutine)
        │                          GPS Safe Date (Uber PSRT model)
        │
        └─ Blind Swipe, AKA rotation, Trust Score (dual-mode)
```

## 4. Database Schema (6 tables)

### users
| Column | Type | Notes |
|---|---|---|
| id | TEXT PK | UUID |
| dni_hash | TEXT | SHA-256 of DNI |
| real_name | TEXT | KYC verified |
| aka_name | TEXT | Anonymous pseudonym |
| aka_rotations | INTEGER | Counter |
| mode | TEXT | 'normal' \| 'anonymous' |
| trust_score | INTEGER | 0-100 |
| created_at | DATETIME | |

### swipes
| Column | Type | Notes |
|---|---|---|
| id | TEXT PK | UUID |
| swiper_id | TEXT FK | users.id |
| target_id | TEXT FK | users.id |
| direction | TEXT | 'like' \| 'nope' |
| created_at | DATETIME | |

### matches
| Column | Type | Notes |
|---|---|---|
| id | TEXT PK | UUID |
| user_a | TEXT FK | users.id |
| user_b | TEXT FK | users.id |
| created_at | DATETIME | |

### chats
| Column | Type | Notes |
|---|---|---|
| id | TEXT PK | UUID |
| match_id | TEXT FK | matches.id |
| last_message_at | DATETIME | Updated on each message |
| expires_at | DATETIME | 8h from last activity |

### messages
| Column | Type | Notes |
|---|---|---|
| id | TEXT PK | UUID |
| chat_id | TEXT FK | chats.id |
| sender_id | TEXT FK | users.id |
| content | TEXT | Encrypted |
| created_at | DATETIME | |

### trust_events
| Column | Type | Notes |
|---|---|---|
| id | TEXT PK | UUID |
| user_id | TEXT FK | users.id |
| event_type | TEXT | 'kyc_verified' \| 'report' \| 'fake_detected' |
| delta | INTEGER | +/- to trust_score |
| created_at | DATETIME | |

## 5. API Design (13 endpoints)

### Auth
- `POST /api/v1/auth/register` — Register with DNI hash

### KYC
- `POST /api/v1/kyc/verify` — Verify DNI (MVP: auto-verify)

### Users
- `GET /api/v1/users/{id}` — Get user profile
- `PUT /api/v1/users/{id}` — Update profile / switch mode

### Discovery
- `GET /api/v1/discovery?userId=` — Get candidates (blind swipe)

### Swipe
- `POST /api/v1/swipes` — Record swipe (like/nope)

### Matches
- `GET /api/v1/matches?userId=` — List matches

### Chat
- `GET /api/v1/chats/{matchId}` — Get chat messages
- `POST /api/v1/chats/{matchId}/messages` — Send message
- `POST /api/v1/chats/{matchId}/read` — Mark as read

### System
- `GET /health` — Health check
- `GET /api/v1/tokens` — Get JWT token

## 6. Features (9 Unique vs Competitors)

| # | Feature | Description | Status |
|---|---|---|---|
| 1 | KYC Mandatory | 100% accounts verified with DNI | MVP |
| 2 | Dual-mode Identity | Normal + Anonymous mode | MVP |
| 3 | AKA Rotation | Rotate anonymous pseudonym | MVP |
| 4 | Blind Swipe | See photo only after match | MVP |
| 5 | Chat Expiration | 8h inactivity → chat expires | MVP |
| 6 | Trust Score | Dual-mode reputation system | MVP |
| 7 | Inactivity Worker | Goroutine checks every 60s | MVP |
| 8 | Random Matching | By intention (not just distance) | Future |
| 9 | GPS Safe Date | Cita Segura — Uber PSRT model | Future |

## 7. Security Considerations

- DNI hashed with SHA-256 before storage
- JWT tokens with HS256, 24h expiry
- Anonymous mode: real identity never exposed to other users
- Chat content encrypted at rest
- Rate limiting (FASE 3)
- Input validation on all endpoints

## 8. Risks

| Risk | Mitigation |
|---|---|
| SQLite concurrency | WAL mode + read replicas (FASE 3) |
| Fake profiles | KYC + Trust Score + reports |
| Chat harassment | Expiration + block + report |
| DNI data breach | Hash only, no plaintext storage |
| Performance at scale | Pagination + caching (FASE 3) |
