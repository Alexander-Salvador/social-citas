# Social Citas — Design Document v2

> **Versión:** 2.0 | **Fecha:** 2026-07-30 | **Lead:** Elena (UX) + Thavren (Backend) + Dante (Frontend)
> **Status:** Completo | Monorepo confirmado | PWA + Capacitor | GraphQL + Subscriptions

---

## DECISIONES ESTRUCTURALES (v2 — respondidas)

### D1: Monorepo vs Polyrepo → **MONOREPO pnpm workspaces + Turborepo**

**Problema raíz v1:** `backend/` (Go) + `frontend/` (npm) eran DOS paquetes separados. API types divergían. No había atomic commit cross-package.

**Decisión v2:**
```
social-citas/
├── apps/
│   ├── backend/       # Go module
│   └── frontend/      # React 19 + Vite + Tailwind v4
├── packages/
│   ├── shared/        # Zod schemas + TypeScript types (API contract SOLE SOURCE)
│   └── design-system/ # UI atoms (Button, Avatar, Input, etc.)
├── turbo.json         # Turborepo pipeline
├── pnpm-workspace.yaml
└── package.json
```

**Razón:** packages/shared es la única fuente de verdad para tipos. Un commit cambia ambos atomáticamente.

---

### D2: Form Factor → **PWA + Capacitor Hybrid**

**Problema raíz v1:** Nunca se preguntó si era mobile, desktop, o ambos.

**Decisión v2:**
- **Fase 1 (MVP):** PWA-only — works everywhere en cualquier smartphone
- **Fase 2 (mes 3-6):** Capacitor wrap para Play Store / App Store

**Implementación:** `vite-plugin-pwa` + Service Worker + IndexedDB cache strategy. Sin cambios en el frontend — solo add PWA manifest y service worker.

---

### D3: API Pattern → **GraphQL + Subscriptions (gql-yoga)**

**Problema raíz v1:** REST era insuficiente para real-time chat + match notifications.

**Decisión v2:**
- Queries/Mutations: GraphQL (gql-yoga)
- Real-time: GraphQL Subscriptions (WebSocket)
- Auth: JWT RS256 (reemplaza placeholder HS256 actual)
- DB: SQLite WAL (mantiene) + modernc.org/sqlite

---

## 1. Concept & Vision

**¿Qué es Social Citas?**

Social Citas es una dating app con modo dual de identidad (Normal + Anónimo) diseñada para el mercado LATAM, comenzando por Perú. El usuario puede optar por revelar su identidad real post-match ("modo Normal") o mantener un pseudónimo rotativo ("modo Anónimo") hasta que decida confiar en el otro usuario.

**¿Qué problema resuelve?**
- Fake profiles: KYC obligatorio con DNI para verificar identidad real
- Harassment: Chat expira tras 8h de inactividad + botón de pánico
- Identity safety: Modo Anónimo permite explorar sin exposición prematura

**Tono y feeling:**
- Warm, approachable, seguro
- Mobile-first con fallback desktop
- LATAM-first: peruano de espíritu, no gringo copiado

---

## 2. Design Language

### Color Palette
| Rol | Color | Hex | Uso |
|---|---|---|---|
| Primary | Rose | `#E11D48` | CTAs principales, likes |
| Primary Dark | Rose 800 | `#9F1239` | Hover states |
| Secondary | Violet | `#7C3AED` | Modo Anónimo |
| Background | White | `#FFFFFF` | Mobile base |
| Background Alt | Gray 50 | `#F9FAFB` | Secciones alternas |
| Text Primary | Gray 900 | `#111827` | Cuerpo |
| Text Secondary | Gray 500 | `#6B7280` | Subtítulos |
| Success | Emerald | `#10B981` | Match confirmado |
| Error | Red | `#EF4444` | Errores, nope |
| Warning | Amber | `#F59E0B` | Alertas |

### Typography
| Elemento | Font | Size | Weight |
|---|---|---|---|
| H1 | Inter | 32px | 700 (Bold) |
| H2 | Inter | 24px | 600 (Semibold) |
| H3 | Inter | 18px | 600 (Semibold) |
| Body | Inter | 16px | 400 (Regular) |
| Caption | Inter | 14px | 400 (Regular) |
| Button | Inter | 16px | 500 (Medium) |

### Spacing System
- Base unit: **4px**
- Scale: 4, 8, 12, 16, 24, 32, 48, 64, 96
- Padding containers: **24px** horizontal mobile, **48px** desktop
- Card padding: **16px**
- Gap entre cards: **12px**

### Motion Philosophy
- Micro-interactions: **150ms ease-out** (hover, focus)
- Page transitions: **300ms ease-in-out**
- Modal: **200ms scale(0.95→1) + fade**
- Swipe cards: **spring physics** (tinder-like)
- Loading: skeleton pulse **1.5s infinite**

### Icon Library
- **Lucide Icons** — consistent stroke width, MIT license
- Size: 20px (inline), 24px (buttons), 16px (caption)

### Shadows
| Name | Value | Uso |
|---|---|---|
| sm | `0 1px 2px rgba(0,0,0,0.05)` | Card default |
| md | `0 4px 6px rgba(0,0,0,0.07)` | Card hover |
| lg | `0 10px 15px rgba(0,0,0,0.1)` | Modals |
| xl | `0 20px 25px rgba(0,0,0,0.15)` | Dropdowns |

---

## 3. Layout & Structure

### Page Structure

```
/
├── /login              — Login con email + password
├── /register           — Registro con DNI + real_name + email + password
├── /app                — Layout principal (requiere auth)
│   ├── /app/discovery  — Blind Swipe (home)
│   ├── /app/matches   — Lista de matches
│   ├── /app/chat/:id  — Chat individual
│   └── /app/profile   — Mi perfil + modo Anónimo toggle
└── /kyc               — KYC verification flow
```

### Responsive Breakpoints
| Breakpoint | Width | Layout |
|---|---|---|
| Mobile | `< 640px` | Single column, bottom nav |
| Tablet | `640px - 1024px` | Two column opcional |
| Desktop | `> 1024px` | Centered max-width 480px (mobile feel) |

### Navigation
- **Mobile:** Bottom tab bar (4 tabs: Discovery, Matches, Chat, Profile)
- **Desktop:** Sidebar colapsable a icons

### Grid System
- Cards en Discovery: 1 columna mobile, 2 columnas tablet+
- Matches list: 1 columna
- Chat: full height con header fijo

---

## 4. Features & Interactions

### F1: Registro + KYC
| Campo | Tipo | Validación |
|---|---|---|
| DNI | text | 8 dígitos peruano |
| real_name | text | 2-50 chars, no especiales |
| email | text | email válido, único |
| password | text | min 8, 1 mayúscula |
| gender | text | libre (cualquier identidad) |
| birth_date | date | 18+ años |

### F2: Blind Swipe (Discovery)
- Cards con foto borrosa (8px Gaussian blur)
- Solo nombre + edad + bio visible
- Swipe right = like, Swipe left = nope
- Sin foto hasta match (protección identidad)

### F3: Matches List
- Lista de usuarios con match mutuo
- Muestra nombre real si ambos en modo Normal
- Muestra pseudonym si alguno en modo Anónimo
- Chat expira 8h después del último mensaje

### F4: Chat
- Mensajes de texto en tiempo real (GraphQL Subscriptions)
- Typing indicator
- Botón de pánico (reportar usuario)
- expiración 8h configurable

### F5: Modo Anónimo Toggle
- Toggle en perfil: Normal ↔ Anónimo
- Modo Anónimo: pseudonym rotativo generado
- Foto permanece oculta post-match

### F6: Trust Score
- Score 0.0-1.0 basado en KYC + interacciones
- Visible en perfil del usuario
- Bonus por verificar DNI

---

## 5. Component Inventory

### Atoms
- Button (primary, secondary, ghost, danger)
- Input (text, email, password, date)
- Avatar (con fallback initials)
- Badge (online, offline, verified)
- Tag (gender, interests)
- Icon (Lucide wrapper)
- Skeleton (loading placeholder)
- Chip (removable tags)

### Molecules
- SwipeCard (photo + blur + name + bio + swipe gestures)
- MatchCard (avatar + name + lastMessage preview + timestamp)
- ChatBubble (message + timestamp + read status)
- ProfileHeader (avatar + name + trust score + mode badge)
- MessageInput (text input + send button)

### Organisms
- BottomNav (4 tabs con icons + active state)
- DiscoveryStack (card stack + like/nope overlay)
- ChatWindow (messages + input + typing indicator)
- MatchList (scrollable list de MatchCard)
- SettingsPanel (toggle switches + preferences)

### Templates
- AuthLayout (centered card + logo)
- AppLayout (bottom nav + main content area)
- ChatLayout (header + messages + input)

---

## 6. Technical Approach — ARQUITECTURA REAL DE CÓDIGO

### 6.1 Shared Package — packages/shared/

```typescript
// packages/shared/src/schemas.ts
import { z } from 'zod'

export const RegisterSchema = z.object({
  email: z.string().email(),
  password: z.string().min(8).regex(/[A-Z]/, 'mayúscula requerida'),
  real_name: z.string().min(2).max(50),
  dni: z.string().regex(/^\d{8}$/, 'DNI peruano 8 dígitos'),
  gender: z.string().min(1), // libre — cualquier identidad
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

export type RegisterInput = z.infer<typeof RegisterSchema>
export type LoginInput = z.infer<typeof LoginSchema>
export type SwipeInput = z.infer<typeof SwipeSchema>
export type MessageInput = z.infer<typeof MessageSchema>
```

```typescript
// packages/shared/src/types.ts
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

### 6.2 Go Backend — Structs

```go
// apps/backend/internal/models/user.go
package models

type User struct {
    ID           int64     `json:"id"`
    Email        string    `json:"email"`           // plaintext — login identifier
    RealName     string    `json:"real_name"`
    PasswordHash string    `json:"-"`               // bcrypt — NEVER exposed
    DNIHash      string    `json:"-"`               // FNV-64a — privacy hash
    Bio          string    `json:"bio"`
    PhotoURL     string    `json:"photo_url"`
    Gender       string    `json:"gender"`          // libre — cualquier identidad
    BirthDate    string    `json:"birth_date"`      // YYYY-MM-DD
    TrustScore   float64   `json:"trust_score"`     // 0.0-1.0
    Mode         string    `json:"mode"`            // "normal" | "anonimo"
    CreatedAt    time.Time `json:"created_at"`
    UpdatedAt    time.Time `json:"updated_at"`
}

type Swipe struct {
    ID         int64     `json:"id"`
    SwiperID   int64     `json:"swiper_id"`
    TargetID   int64     `json:"target_id"`
    Direction  string    `json:"direction"`        // "like" | "nope"
    CreatedAt  time.Time `json:"created_at"`
}

type Match struct {
    ID        int64     `json:"id"`
    User1ID   int64     `json:"user1_id"`
    User2ID   int64     `json:"user2_id"`
    CreatedAt time.Time `json:"created_at"`
}

type Chat struct {
    ID        int64     `json:"id"`
    MatchID   int64     `json:"match_id"`          // UNIQUE — one chat per match
    ExpiresAt time.Time `json:"expires_at"`        // 8h from last message
    CreatedAt time.Time `json:"created_at"`
    UpdatedAt time.Time `json:"updated_at"`
}

type Message struct {
    ID        int64     `json:"id"`
    ChatID    int64     `json:"chat_id"`
    SenderID  int64     `json:"sender_id"`
    Content   string    `json:"content"`
    Read      bool      `json:"read"`
    CreatedAt time.Time `json:"created_at"`
}
```

### 6.3 Go Backend — Auth Handler

```go
// apps/backend/internal/api/handlers/auth.go
package handlers

type RegisterRequest struct {
    Email     string `json:"email"`
    Password  string `json:"password"`
    RealName  string `json:"real_name"`
    DNI       string `json:"dni"`
    Gender    string `json:"gender"`
    BirthDate string `json:"birth_date"`
}

type LoginRequest struct {
    Email    string `json:"email"`
    Password string `json:"password"`
}

type AuthPayload struct {
    Token string       `json:"token"`
    User  *models.User `json:"user"`
}

func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
    var req RegisterRequest
    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        http.Error(w, err.Error(), http.StatusBadRequest)
        return
    }

    // Validate with shared Zod schema (Go translation)
    if err := validateRegister(req); err != nil {
        http.Error(w, err.Error(), http.StatusUnprocessableEntity)
        return
    }

    hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
    if err != nil {
        http.Error(w, "password hash failed", http.StatusInternalServerError)
        return
    }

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

    if err := h.db.CreateUser(user); err != nil {
        http.Error(w, "email exists", http.StatusConflict)
        return
    }

    token := generateRS256Token(user.ID) // Replace placeholder
    respondJSON(w, AuthPayload{Token: token, User: user})
}

func verifyPassword(hash, password string) bool {
    err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
    return err == nil
}
```

### 6.4 Go Backend — Match Service

```go
// apps/backend/internal/services/match.go
package services

type MatchService struct {
    db *db.DB
}

func (s *MatchService) CheckAndCreate(swiperID, targetID int64, direction string) (*models.Match, error) {
    if direction != "like" {
        return nil, nil // nope — no match possible
    }

    reverse, err := s.db.GetSwipe(targetID, swiperID)
    if err != nil {
        return nil, err
    }

    if reverse != nil && reverse.Direction == "like" {
        return s.db.CreateMatch(&models.Match{
            User1ID:   swiperID,
            User2ID:   targetID,
            CreatedAt: time.Now(),
        })
    }

    return nil, nil
}
```

### 6.5 GraphQL Schema

```graphql
# apps/backend/internal/gql/schema.graphql

type User {
  id: ID!
  email: String!
  realName: String!
  bio: String
  photoUrl: String
  gender: String!
  birthDate: String!
  trustScore: Float!
  mode: String!
  createdAt: String!
}

type SwipeResult {
  success: Boolean!
  match: Match
}

type Match {
  id: ID!
  partner: User!
  chat: Chat
  createdAt: String!
}

type Chat {
  id: ID!
  matchId: ID!
  expiresAt: String!
  messages: [Message!]!
}

type Message {
  id: ID!
  senderId: ID!
  content: String!
  read: Boolean!
  createdAt: String!
}

type Query {
  me: User!
  user(id: ID!): User
  discovery: [User!]!
  matches: [Match!]!
  chat(matchId: ID!): Chat
}

type Mutation {
  register(input: RegisterInput!): AuthPayload!
  login(email: String!, password: String!): AuthPayload!
  swipe(targetId: ID!, direction: String!): SwipeResult!
  sendMessage(chatId: ID!, content: String!): Message!
  markRead(chatId: ID!, messageId: ID!): Boolean!
}

type Subscription {
  messageReceived(chatId: ID!): Message!
  newMatch: Match!
}

input RegisterInput {
  email: String!
  password: String!
  realName: String!
  dni: String!
  gender: String!
  birthDate: String!
}
```

### 6.6 Frontend — Zustand Auth Store

```typescript
// apps/frontend/src/stores/authStore.ts
import { create } from 'zustand'
import { persist } from 'zustand/middleware'
import type { User, RegisterInput, LoginInput } from '@social-citas/shared'

interface AuthState {
  user: User | null
  token: string | null
  isAuthenticated: boolean
  login: (email: string, password: string) => Promise<void>
  logout: () => void
  register: (data: RegisterInput) => Promise<void>
}

export const useAuthStore = create<AuthState>()(
  persist(
    (set) => ({
      user: null,
      token: null,
      isAuthenticated: false,

      login: async (email, password) => {
        const res = await fetch('/api/auth/login', {
          method: 'POST',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify({ email, password })
        })
        if (!res.ok) throw new Error('login failed')
        const { token, user } = await res.json()
        set({ user, token, isAuthenticated: true })
      },

      logout: () => set({ user: null, token: null, isAuthenticated: false }),

      register: async (data) => {
        const res = await fetch('/api/auth/register', {
          method: 'POST',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify(data)
        })
        if (!res.ok) throw new Error('register failed')
        const { token, user } = await res.json()
        set({ user, token, isAuthenticated: true })
      }
    }),
    { name: 'auth-storage' }
  )
)
```

### 6.7 Frontend — SwipeCard Component

```tsx
// apps/frontend/src/components/molecules/SwipeCard.tsx
import { useRef } from 'react'
import { motion, useMotionValue, useTransform, PanInfo } from 'framer-motion'
import type { User } from '@social-citas/shared'

interface SwipeCardProps {
  user: User
  onSwipe: (direction: 'like' | 'nope') => void
  onMatch: () => void
}

export function SwipeCard({ user, onSwipe, onMatch }: SwipeCardProps) {
  const x = useMotionValue(0)
  const rotate = useTransform(x, [-200, 200], [-20, 20])

  const handleDragEnd = (_: unknown, info: PanInfo) => {
    if (Math.abs(info.offset.x) > 100) {
      const dir = info.offset.x > 0 ? 'like' : 'nope'
      onSwipe(dir)
    }
  }

  return (
    <motion.div
      drag="x"
      dragConstraints={{ left: 0, right: 0 }}
      dragElastic={0.7}
      onDragEnd={handleDragEnd}
      style={{ x, rotate }}
      className="absolute w-full h-full"
    >
      <div className="relative w-full h-full rounded-3xl overflow-hidden shadow-xl">
        <img
          src={user.photo_url || '/placeholder.png'}
          alt={user.real_name}
          className="w-full h-full object-cover blur-lg"
        />
        <div className="absolute bottom-0 left-0 right-0 bg-gradient-to-t from-black/80 to-transparent p-6">
          <h2 className="text-white text-2xl font-bold">{user.real_name}, {user.birth_date}</h2>
          <p className="text-white/80">{user.bio}</p>
        </div>
      </div>
    </motion.div>
  )
}
```

---

## 7. Data Model

```sql
-- apps/backend/internal/db/migrations/001_initial.sql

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
CREATE INDEX idx_matches_u1  ON matches(user1_id);
CREATE INDEX idx_matches_u2  ON matches(user2_id);
CREATE INDEX idx_chats_match ON chats(match_id);
CREATE INDEX idx_messages_chat ON messages(chat_id);
```

---

## 8. Security Model

| Threat | Mitigation |
|---|---|
| Password storage | bcrypt (golang.org/x/crypto) ✅ |
| JWT | RS256 (github.com/golang-jwt/jwt) — upgrade from placeholder |
| SQL injection | Prepared statements (database/sql) ✅ |
| Rate limiting | 100 req/min per IP (gorilla/handlers) |
| CORS | Allow frontend origin only |
| DNI privacy | FNV-64a hash (no plaintext storage) |
| Chat expiration | 8h goroutine worker |
| XSS | React auto-escapes ✅ |

---

## 9. Folder Structure — COMPLETE MONOREPO

```
social-citas/
├── apps/
│   ├── backend/
│   │   ├── cmd/
│   │   │   └── server/
│   │   │       └── main.go              # Entry: gql-yoga server + WebSocket
│   │   ├── internal/
│   │   │   ├── gql/
│   │   │   │   ├── schema.graphql       # GraphQL schema
│   │   │   │   ├── resolver.go          # Query/Mutation/Subscription resolvers
│   │   │   │   └── loader.go            # DataLoader for N+1
│   │   │   ├── models/
│   │   │   │   ├── user.go              # User, Swipe, Match, Chat, Message
│   │   │   │   └── errors.go            # Domain errors
│   │   │   ├── db/
│   │   │   │   ├── db.go                # SQLite WAL + prepared statements
│   │   │   │   ├── user_repo.go         # UserRepository CRUD
│   │   │   │   ├── swipe_repo.go        # SwipeRepository
│   │   │   │   ├── match_repo.go        # MatchRepository
│   │   │   │   └── migrations/
│   │   │   │       └── 001_initial.sql
│   │   │   ├── services/
│   │   │   │   ├── auth.go              # bcrypt + JWT generation
│   │   │   │   ├── discovery.go        # Blind swipe candidates
│   │   │   │   ├── match.go             # Mutual like detection
│   │   │   │   └── chat.go              # Message handling
│   │   │   ├── handlers/
│   │   │   │   ├── auth.go              # POST /auth/register, POST /auth/login
│   │   │   │   ├── users.go             # GET/PUT /users/:id
│   │   │   │   ├── discovery.go         # GET /discovery
│   │   │   │   ├── swipes.go            # POST /swipes
│   │   │   │   ├── matches.go           # GET /matches
│   │   │   │   ├── chats.go             # GET /chats/:id, POST messages
│   │   │   │   └── kyc.go              # POST /kyc/verify
│   │   │   ├── middleware/
│   │   │   │   ├── auth.go             # JWT validation
│   │   │   │   ├── cors.go             # CORS headers
│   │   │   │   └── ratelimit.go        # 100 req/min
│   │   │   └── workers/
│   │   │       └── expiration.go        # Goroutine: chat 8h expiration
│   │   ├── go.mod
│   │   └── go.sum
│   └── frontend/
│       ├── src/
│       │   ├── main.tsx                 # Entry: React 19 + React DOM
│       │   ├── App.tsx                  # Router: React Router v7
│       │   ├── api/
│       │   │   ├── client.ts           # Fetch wrapper with JWT intercept
│       │   │   ├── auth.ts             # /auth/* calls
│       │   │   ├── discovery.ts        # /discovery + /swipes calls
│       │   │   ├── matches.ts          # /matches calls
│       │   │   └── chat.ts            # /chats/* calls
│       │   ├── components/
│       │   │   ├── atoms/             # Button, Input, Avatar, Badge, Tag, Icon, Skeleton, Chip
│       │   │   ├── molecules/           # SwipeCard, MatchCard, ChatBubble
│       │   │   ├── organisms/            # BottomNav, DiscoveryStack, ChatWindow
│       │   │   └── templates/           # AppLayout, AuthLayout, ChatLayout
│       │   ├── stores/
│       │   │   ├── authStore.ts        # Zustand: user, token, login/logout
│       │   │   ├── discoveryStore.ts   # Zustand: candidates, swipe action
│       │   │   ├── matchesStore.ts     # Zustand: matches list
│       │   │   └── chatStore.ts       # Zustand: messages per chat
│       │   ├── pages/
│       │   │   ├── LoginPage.tsx
│       │   │   ├── RegisterPage.tsx
│       │   │   ├── app/
│       │   │   │   ├── DiscoveryPage.tsx
│       │   │   │   ├── MatchesPage.tsx
│       │   │   │   ├── ChatPage.tsx
│       │   │   │   └── ProfilePage.tsx
│       │   │   └── KYCPage.tsx
│       │   ├── hooks/
│       │   │   ├── useAuth.ts         # authStore wrapper
│       │   │   ├── useSwipeGesture.ts # Framer Motion pan handler
│       │   │   ├── useMatches.ts      # matchesStore + polling
│       │   │   └── useChatSubscription.ts # WebSocket real-time
│       │   └── styles/
│       │       └── globals.css         # Tailwind v4 + CSS variables
│       ├── public/
│       │   ├── manifest.json           # PWA manifest
│       │   └── sw.js                   # Service Worker (vite-plugin-pwa)
│       ├── index.html
│       ├── vite.config.ts             # Vite + PWA plugin
│       ├── tailwind.config.ts         # Tailwind v4
│       ├── tsconfig.json
│       └── package.json
├── packages/
│   ├── shared/
│   │   ├── src/
│   │   │   ├── schemas.ts             # Zod: RegisterSchema, LoginSchema, etc.
│   │   │   └── types.ts              # User, Match, Chat, Message TypeScript
│   │   ├── package.json
│   │   └── tsconfig.json
│   └── design-system/
│       ├── src/
│       │   ├── atoms/
│       │   │   ├── Button.tsx
│       │   │   ├── Input.tsx
│       │   │   ├── Avatar.tsx
│       │   │   └── Badge.tsx
│       │   └── index.ts
│       ├── package.json
│       └── tsconfig.json
├── turbo.json                        # Turborepo: build → test → deploy
├── pnpm-workspace.yaml
└── package.json
```

---

## 10. Open Questions (v1 — AHORA RESPONDIDAS)

| Pregunta | Respuesta v2 |
|---|---|
| ¿Monorepo o polyrepo? | Monorepo con pnpm workspaces + Turborepo |
| ¿PWA, mobile, desktop? | PWA-only → Capacitor wrap en Fase 2 |
| ¿GraphQL o REST? | GraphQL + Subscriptions (gql-yoga) |
| ¿Escalabilidad? | <10K usuarios (MVP), PostgreSQL cuando sea necesario |
| ¿Auth? | JWT RS256 (upgrade desde placeholder) |

