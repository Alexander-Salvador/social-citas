# Social Citas — Implementation Plan v2

> **Versión:** 2.0 | **Fecha:** 2026-07-30 | **Monorepo:** pnpm workspaces + Turborepo
> **Frontend:** React 19 + Vite + Tailwind v4 + Zustand + Framer Motion
> **Backend:** Go 1.22 + gql-yoga + gorilla/websocket + SQLite WAL

---

## Goal

Dating app MVP con modo dual de identidad (Normal + Anónimo) para mercado LATAM (Perú primero). Monorepo con tipos compartidos, PWA-only, GraphQL con subscriptions, React 19 + Go.

---

## Architecture

Monorepo `pnpm workspaces` + `Turborepo`. Paquetes `apps/backend` (Go) y `apps/frontend` (React) comparten `packages/shared` (Zod schemas + TypeScript types) como única fuente de verdad para la API. GraphQL gql-yoga maneja queries/mutations y subscriptions WebSocket para chat en tiempo real.

---

## Tech Stack

| Layer | Technology |
|---|---|
| Frontend | React 19, Vite 6, Tailwind v4, Zustand, Framer Motion, React Router v7 |
| Backend | Go 1.22, gql-yoga, gorilla/websocket, modernc.org/sqlite |
| Shared | TypeScript, Zod |
| Infra | Turborepo, pnpm workspaces, vite-plugin-pwa |
| Auth | JWT RS256 (golang-jwt), bcrypt |

---

## Global Constraints

- **Auth:** JWT RS256 — ningún HS256 placeholder en producción
- **Passwords:** bcrypt.DefaultCost via golang.org/x/crypto
- **DB:** SQLite WAL mode (modernc.org/sqlite) — PostgreSQL cuando sea necesario escalar
- **Rate limit:** 100 req/min por IP
- **CORS:** Solo origen del frontend permitido
- **PWA:** vite-plugin-pwa con Workbox — offline-first
- **Escalabilidad MVP:** <10K usuarios simultáneos
- **Edad:** libre total (cualquier edad adulta)
- **Género:** libre todo (cualquier identidad)
- **Cultura:** LATAM primero PERU
- **Dispositivos:** mobile y desktop

---

## File Structure

```
social-citas/
├── apps/
│   ├── backend/                  # Go 1.22 module
│   │   ├── cmd/server/main.go   # Entry point
│   │   ├── internal/
│   │   │   ├── gql/             # GraphQL schema + resolvers
│   │   │   ├── models/          # Domain models (User, Swipe, Match, Chat, Message)
│   │   │   ├── db/              # SQLite + repositories
│   │   │   ├── services/        # Auth, Discovery, Match, Chat services
│   │   │   ├── handlers/        # HTTP handlers (auth, users, swipes, etc.)
│   │   │   ├── middleware/      # JWT, CORS, rate limit
│   │   │   └── workers/         # Goroutines (chat expiration)
│   │   ├── go.mod
│   │   └── go.sum
│   └── frontend/                # React 19 + Vite
│       ├── src/
│       │   ├── main.tsx        # Entry point
│       │   ├── App.tsx         # Router setup
│       │   ├── api/            # API client + endpoint functions
│       │   ├── components/     # atoms, molecules, organisms, templates
│       │   ├── stores/         # Zustand stores
│       │   ├── pages/          # Route components
│       │   └── hooks/          # Custom hooks
│       ├── public/             # PWA manifest, service worker
│       ├── vite.config.ts
│       └── package.json
├── packages/
│   ├── shared/                 # Zod schemas + TypeScript types — SOLE SOURCE
│   │   ├── src/
│   │   │   ├── schemas.ts     # RegisterSchema, LoginSchema, SwipeSchema, MessageSchema
│   │   │   └── types.ts       # User, Match, Chat, Message interfaces
│   │   └── package.json
│   └── design-system/          # Reusable UI atoms
│       └── src/atoms/
├── turbo.json                  # Turborepo pipeline
├── pnpm-workspace.yaml
└── package.json
```

---

## PHASE 1: Foundation (Days 1-2)

### Task 1: Monorepo scaffold + shared package

**Covers:** §D1 Monorepo Decision

**Files:**
- Create: `pnpm-workspace.yaml`
- Create: `turbo.json`
- Create: `packages/shared/src/schemas.ts`
- Create: `packages/shared/src/types.ts`
- Create: `packages/shared/package.json`
- Create: `packages/shared/tsconfig.json`
- Create: `packages/design-system/src/atoms/Button.tsx`
- Create: `packages/design-system/src/atoms/Input.tsx`
- Create: `packages/design-system/src/atoms/Avatar.tsx`
- Create: `packages/design-system/package.json`
- Create: `apps/backend/go.mod`
- Create: `apps/frontend/package.json`

**Interfaces:**
- Produces: `@social-citas/shared` npm package (Zod schemas + types)
- Produces: `@social-citas/design-system` npm package (UI atoms)
- Consumes (frontend): `packages/shared/src/types.ts` → User, Match, Chat, Message types
- Consumes (backend): types from shared (manual translation required for Go)

- [ ] **Step 1: Create pnpm-workspace.yaml**
```yaml
packages:
  - 'apps/*'
  - 'packages/*'
```

- [ ] **Step 2: Create turbo.json**
```json
{
  "pipeline": {
    "build": { "dependsOn": ["^build"], "outputs": ["dist/**"] },
    "test": { "dependsOn": ["build"], "outputs": ["coverage/**"] },
    "dev": { "cache": false }
  }
}
```

- [ ] **Step 3: Create packages/shared/src/schemas.ts**
```typescript
import { z } from 'zod'

export const RegisterSchema = z.object({
  email: z.string().email(),
  password: z.string().min(8).regex(/[A-Z]/, 'mayúscula requerida'),
  real_name: z.string().min(2).max(50),
  dni: z.string().regex(/^\d{8}$/, 'DNI peruano 8 dígitos'),
  gender: z.string().min(1),
  birth_date: z.string().regex(/^\d{4}-\d{2}-\d{2}$/)
})

export const LoginSchema = z.object({
  email: z.string().email(),
  password: z.string().min(1)
})

export const SwipeSchema = z.object({
  target_id: z.number(),
  direction: z.enum(['like', 'nope'])
})

export const MessageSchema = z.object({
  content: z.string().min(1).max(1000)
})
```

- [ ] **Step 4: Create packages/shared/src/types.ts**
```typescript
export interface User {
  id: number
  email: string
  real_name: string
  bio?: string
  photo_url?: string
  gender: string
  birth_date: string
  trust_score: number
  mode: 'normal' | 'anonimo'
  created_at: string
}

export interface Match {
  id: number
  partner: User
  chat?: Chat
  created_at: string
}

export interface Chat {
  id: number
  match_id: number
  expires_at: string
  messages: Message[]
}

export interface Message {
  id: number
  sender_id: number
  content: string
  read: boolean
  created_at: string
}
```

- [ ] **Step 5: Install frontend dependencies**
```bash
cd apps/frontend && pnpm add react react-dom react-router-dom zustand framer-motion
cd apps/frontend && pnpm add -D vite @vitejs/plugin-react tailwindcss postcss autoprefixer
cd apps/frontend && pnpm add @social-citas/shared @social-citas/design-system
```

- [ ] **Step 6: Verify build**
```bash
cd apps/frontend && pnpm build
# Expected: dist/index.html exists
```

- [ ] **Step 7: Commit**
```bash
git add pnpm-workspace.yaml turbo.json packages/ apps/
git commit -m "feat(monorepo): add pnpm workspaces + shared + design-system packages"
```

---

### Task 2: Backend database + models

**Covers:** §7 Data Model

**Files:**
- Create: `apps/backend/internal/db/migrations/001_initial.sql`
- Create: `apps/backend/internal/models/user.go`
- Create: `apps/backend/internal/models/swipe.go`
- Create: `apps/backend/internal/models/match.go`
- Create: `apps/backend/internal/models/chat.go`
- Create: `apps/backend/internal/models/message.go`
- Create: `apps/backend/internal/db/db.go`
- Create: `apps/backend/internal/db/user_repo.go`
- Create: `apps/backend/internal/db/swipe_repo.go`
- Create: `apps/backend/internal/db/match_repo.go`

**Interfaces:**
- Produces: `models.User`, `models.Swipe`, `models.Match`, `models.Chat`, `models.Message`
- Produces: `db.DB` with `CreateUser`, `GetUserByEmail`, `CreateSwipe`, `GetSwipe`, `CreateMatch`, `GetMatchesByUser`, `CreateChat`, `CreateMessage` methods

- [ ] **Step 1: Create SQL migration**
```sql
CREATE TABLE users (
    id          INTEGER PRIMARY KEY AUTOINCREMENT,
    email       TEXT UNIQUE NOT NULL,
    real_name   TEXT NOT NULL,
    password_hash TEXT NOT NULL,
    dni_hash    TEXT NOT NULL,
    bio         TEXT DEFAULT '',
    photo_url   TEXT DEFAULT '',
    gender      TEXT NOT NULL,
    birth_date  TEXT NOT NULL,
    trust_score REAL DEFAULT 0.5,
    mode        TEXT DEFAULT 'normal',
    created_at  DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at  DATETIME DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE swipes (
    id         INTEGER PRIMARY KEY AUTOINCREMENT,
    swiper_id  INTEGER NOT NULL REFERENCES users(id),
    target_id  INTEGER NOT NULL REFERENCES users(id),
    direction  TEXT NOT NULL CHECK (direction IN ('like', 'nope')),
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(swiper_id, target_id)
);

CREATE TABLE matches (
    id        INTEGER PRIMARY KEY AUTOINCREMENT,
    user1_id  INTEGER NOT NULL REFERENCES users(id),
    user2_id  INTEGER NOT NULL REFERENCES users(id),
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE chats (
    id         INTEGER PRIMARY KEY AUTOINCREMENT,
    match_id   INTEGER UNIQUE NOT NULL REFERENCES matches(id),
    expires_at DATETIME NOT NULL,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE messages (
    id         INTEGER PRIMARY KEY AUTOINCREMENT,
    chat_id    INTEGER NOT NULL REFERENCES chats(id),
    sender_id  INTEGER NOT NULL REFERENCES users(id),
    content    TEXT NOT NULL,
    read       INTEGER DEFAULT 0,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_swipes_swi ON swipes(swiper_id);
CREATE INDEX idx_swipes_tgt ON swipes(target_id);
CREATE INDEX idx_matches_u1 ON matches(user1_id);
CREATE INDEX idx_matches_u2 ON matches(user2_id);
CREATE INDEX idx_chats_match ON chats(match_id);
CREATE INDEX idx_messages_chat ON messages(chat_id);
```

- [ ] **Step 2: Create apps/backend/internal/models/user.go**
```go
package models

type User struct {
    ID           int64     `json:"id"`
    Email        string    `json:"email"`
    RealName     string    `json:"real_name"`
    PasswordHash string    `json:"-"`  // bcrypt — NEVER exposed
    DNIHash      string    `json:"-"`  // FNV-64a — privacy
    Bio          string    `json:"bio"`
    PhotoURL     string    `json:"photo_url"`
    Gender       string    `json:"gender"`
    BirthDate    string    `json:"birth_date"`
    TrustScore   float64   `json:"trust_score"`
    Mode         string    `json:"mode"`  // "normal" | "anonimo"
    CreatedAt    time.Time `json:"created_at"`
    UpdatedAt    time.Time `json:"updated_at"`
}
```

- [ ] **Step 3: Create apps/backend/internal/db/db.go**
```go
package db

import (
    "database/sql"
    _ "modernc.org/sqlite"
)

type DB struct {
    *sql.DB
}

func Open(path string) (*DB, error) {
    db, err := sql.Open("sqlite", path+"?_journal=WAL&_busy_timeout=5000")
    if err != nil {
        return nil, err
    }
    db.SetMaxOpenConns(1)
    return &DB{db}, nil
}

func (db *DB) Migrate(schema string) error {
    _, err := db.Exec(schema)
    return err
}
```

- [ ] **Step 4: Create user_repo.go with CRUD**
```go
func (db *DB) CreateUser(u *User) error {
    res, err := db.Exec(
        `INSERT INTO users (email, real_name, password_hash, dni_hash, bio, photo_url, gender, birth_date, trust_score, mode)
         VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
        u.Email, u.RealName, u.PasswordHash, u.DNIHash, u.Bio, u.PhotoURL, u.Gender, u.BirthDate, u.TrustScore, u.Mode,
    )
    if err != nil {
        return err
    }
    id, _ := res.LastInsertId()
    u.ID = id
    return nil
}

func (db *DB) GetUserByEmail(email string) (*User, error) {
    u := &User{}
    err := db.QueryRow(
        `SELECT id, email, real_name, password_hash, dni_hash, bio, photo_url, gender, birth_date, trust_score, mode, created_at, updated_at
         FROM users WHERE email = ?`, email,
    ).Scan(&u.ID, &u.Email, &u.RealName, &u.PasswordHash, &u.DNIHash, &u.Bio, &u.PhotoURL, &u.Gender, &u.BirthDate, &u.TrustScore, &u.Mode, &u.CreatedAt, &u.UpdatedAt)
    if err != nil {
        return nil, err
    }
    return u, nil
}
```

- [ ] **Step 5: Run Go build**
```bash
cd apps/backend && go build ./...
# Expected: exit 0
```

- [ ] **Step 6: Commit**
```bash
git add apps/backend/internal/models/ apps/backend/internal/db/
git commit -m "feat(backend): add models + SQLite DB + repositories"
```

---

## PHASE 2: Auth + Discovery (Days 3-4)

### Task 3: Auth handler + JWT RS256

**Covers:** §8 Security Model

**Files:**
- Create: `apps/backend/internal/handlers/auth.go`
- Modify: `apps/backend/cmd/server/main.go` (add routes)

**Interfaces:**
- Consumes: `db.CreateUser`, `db.GetUserByEmail`
- Produces: `POST /auth/register`, `POST /auth/login` handlers

- [ ] **Step 1: Write failing test**
```go
func TestRegister(t *testing.T) {
    db, _ := db.Open(":memory:")
    db.Migrate(schema)
    h := NewAuthHandler(db)
    
    req := RegisterRequest{
        Email:     "test@example.com",
        Password:  "Password123",
        RealName:  "Test User",
        DNI:       "12345678",
        Gender:    "male",
        BirthDate: "1990-01-01",
    }
    
    resp, err := h.Register(req)
    if err != nil {
        t.Fatalf("expected no error, got %v", err)
    }
    if resp.User.Email != "test@example.com" {
        t.Fatalf("expected email test@example.com, got %s", resp.User.Email)
    }
}
```

- [ ] **Step 2: Run → verify FAIL** (no handler yet)

- [ ] **Step 3: Implement handler with bcrypt**
```go
func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
    var req RegisterRequest
    json.NewDecoder(r.Body).Decode(&req)

    hash, _ := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
    dniHash := fnv.Hash64([]byte(req.DNI))

    user := &models.User{
        Email:        req.Email,
        PasswordHash: string(hash),
        DNIHash:      fmt.Sprintf("%x", dniHash),
        RealName:     req.RealName,
        Gender:       req.Gender,
        BirthDate:    req.BirthDate,
        Mode:         "normal",
        TrustScore:   0.5,
        CreatedAt:    time.Now(),
        UpdatedAt:    time.Now(),
    }
    h.db.CreateUser(user)
    
    token := generateRS256Token(user.ID) // TODO: implement RS256
    respondJSON(w, AuthPayload{Token: token, User: user})
}
```

- [ ] **Step 4: Run tests → verify PASS**

- [ ] **Step 5: Commit**
```bash
git add apps/backend/internal/handlers/auth.go
git commit -m "feat(auth): add register handler with bcrypt"
```

---

## PHASE 3: Chat (Days 5-6)

### Task 4: Chat service + GraphQL subscriptions

**Covers:** §6 Technical Approach, §D3 GraphQL

**Files:**
- Create: `apps/backend/internal/gql/schema.graphql`
- Create: `apps/backend/internal/gql/resolver.go`
- Create: `apps/backend/internal/services/chat.go`

**Interfaces:**
- Produces: `Subscription.messageReceived` (WebSocket)
- Produces: `Subscription.newMatch` (WebSocket)

- [ ] **Step 1: Create GraphQL schema with subscriptions**

- [ ] **Step 2: Implement resolver**

- [ ] **Step 3: Add gorilla/websocket upgrader**

- [ ] **Step 4: Test subscription end-to-end**

- [ ] **Step 5: Commit**

---

## PHASE 4: Profile + Polish (Days 7-8)

### Task 5: PWA + vite-plugin-pwa

**Covers:** §D2 PWA decision

**Files:**
- Modify: `apps/frontend/vite.config.ts` (add PWA plugin)
- Create: `apps/frontend/public/manifest.json`
- Create: `apps/frontend/src-sw.js` (service worker)

**Interfaces:**
- Produces: offline-first PWA con cached assets
- Consumes: `zustand` stores + React Router

- [ ] **Step 1: Install vite-plugin-pwa**
```bash
cd apps/frontend && pnpm add vite-plugin-pwa workbox-window
```

- [ ] **Step 2: Configure vite.config.ts with PWA**

- [ ] **Step 3: Create manifest.json**

- [ ] **Step 4: Verify PWA audit score**

- [ ] **Step 5: Commit**

---

## Definition of Done

- [ ] All Go tests pass (`go test ./...` → 0 failures)
- [ ] Go build succeeds (`go build ./...` → exit 0)
- [ ] Frontend builds (`pnpm build` → dist/index.html exists)
- [ ] Frontend tests pass (`pnpm test` → 0 failures)
- [ ] Coverage ≥ 80% en backend services
- [ ] GraphQL schema validates (no missing types)
- [ ] PWA passes Lighthouse audit (score ≥ 90)
- [ ] Responsive en mobile (375px) y desktop (1280px)
- [ ] No console errors en login/register flow
- [ ] JWT RS256 token generation working
- [ ] bcrypt password verification working
- [ ] Swipe card animations fluidas (60fps)

---

## Squad Assignment

| Phase | Lead | Squad |
|---|---|---|
| Ph 1 Foundation | Thavren | Marco (architecture), Diana (security), Pablo (review) |
| Ph 2 Auth + Discovery | Thavren | Andrés (senior impl), Lucas (fixtures), Clara (QA) |
| Ph 3 Chat | Thavren | Andrés, Lucas |
| Ph 4 Profile + Polish | Dante | Elena (UX), Clara (QA) |

