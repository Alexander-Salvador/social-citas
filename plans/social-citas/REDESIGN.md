# Social Citas — Design Document

> **Versión:** 1.0 | **Fecha:** 2026-07-30 | **Lead:** Elena (UX) + Thavren (Backend) + Dante (Frontend)
> **Status:** Borrador — Pendiente aprobación CEO

---

## 1. Concept & Vision

**¿Qué es Social Citas?**

Social Citas es una dating app con modo dual de identidad (Normal + Anónimo) diseñada para el mercado LATAM, comenzando por Perú. El usuario puede optar por revelar su identidad real post-match ("modo Normal") o mantener un pseudónimo rotativo ("modo Anónimo") hasta que decida confiar en el otro usuario.

**¿Qué problema resuelve?**
- Fake profiles: KYC obligatorio con DNI para verificar identidad real
- Harassment: Chat expira tras 8h de inactividad + botón de pánico
- Identity safety: Modo Anónimo permite explorar sin exposición prematura

**Tono y feeling:**
- Warm, approachabe, seguro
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
| email | email | Formato válido |
| password | password | Min 8 chars |

**Flow:**
1. User llena formulario
2. KYC mock endpoint llamado
3. Si OK → redirect a /app/discovery
4. Si fail → mensaje de error

**Estados:**
- Default: campos vacíos
- Loading: botón deshabilitado + spinner
- Error: mensaje inline bajo el campo
- Success: redirect

### F2: Blind Swipe (Discovery)
**Concepto:** Ver foto de perfil sin nombre hasta que sea match.

**UI:**
- Foto ocupa 100% del viewport height (menos nav)
- Nombre + edad + location debajo de foto (tap para reveal)
- Dos botones: ✗ (nope) y ♥ (like)
- Swipe gesture izquierda/derecha también funcional

**Estados:**
- Loading: skeleton con pulse animation
- Empty: "No hay más perfiles. Vuelve mañana."
- Error: "Error al cargar. Retry?" con botón

### F3: Matches List
**UI:**
- Lista de cards con foto circular + nombre + último mensaje preview
- Badge de unread messages
- Tap → abre chat

**Estados:**
- Empty: "Aún no hay matches. ¡Sigue swipando!"
- Loading: skeleton cards

### F4: Chat
**UI:**
- Header: nombre + online status
- Mensajes: bubbles (azules yo, grises ellos)
- Input fijo abajo con send button
- 8h expiration warning banner si inactivity > 7h

**Estados:**
- Loading: skeleton messages
- Empty: "Aún no hay mensajes. Di hola!"
- Sending: mensaje con spinner → tick verde
- Error: mensaje con retry icon

### F5: Modo Anónimo Toggle
- Switch en profile page
- Activa modo "Anonymous" = usa aka_name en lugar de real_name
- AKA Rotation button: cambia aka_name por uno nuevo

### F6: Trust Score
- Display: badge numérico en profile
- Score inicial: 50
- Events: KYC verified (+20), report filed (-10), fake detected (-30)

---

## 5. Component Inventory

### Atoms

| Component | States | Notes |
|---|---|---|
| `Button` | default, hover, active, disabled, loading | Variants: primary, secondary, ghost |
| `Input` | default, focus, error, disabled | Con label y error message |
| `Avatar` | with-image, fallback (initials), loading | Sizes: sm (32px), md (48px), lg (80px) |
| `Badge` | default, success, error, warning | Para unread counts |
| `IconButton` | default, hover, active, disabled | Para nav icons |
| `Text` | h1, h2, h3, body, caption | Con color variants |
| `Card` | default, hover, selected | Con shadow variants |
| `Switch` | on, off, disabled | Para toggle modo Anónimo |
| `Spinner` | — | 20px, primary color |
| `Skeleton` | — | Pulse animation |
| `Divider` | horizontal, vertical | — |

### Molecules

| Component | States | Notes |
|---|---|---|
| `SwipeCard` | default, dragging, liked, nope | Con gesture handler |
| `MatchCard` | default, unread | Avatar + name + preview |
| `ChatBubble` | sent, received, sending, failed | Con timestamp |
| `MessageInput` | default, focused, sending | Con send button |
| `ProfileHeader` | with-cover, without-cover | Con avatar overlap |
| `KYCCard` | pending, verified, failed | Con status icon |
| `TrustScoreBadge` | low (<30), medium (30-70), high (>70) | Con color coding |

### Organisms

| Component | States | Notes |
|---|---|---|
| `BottomNav` | 4 tabs con icons + labels | Mobile only |
| `DiscoveryStack` | loading, cards, empty | Swipe cards stack |
| `MatchList` | loading, list, empty | Scrollable |
| `ChatWindow` | loading, messages, empty, error | Virtualized |
| `ProfilePage` | own, other-user | Con trust score |

### Templates

| Template | Notes |
|---|---|
| `AppLayout` | Bottom nav + content area |
| `AuthLayout` | Centered card en fondo |
| `ChatLayout` | Header + messages + input |

---

## 6. Technical Approach

### Frontend Architecture

```
frontend/
├── src/
│   ├── main.tsx                 # Entry point
│   ├── App.tsx                  # Router + providers
│   ├── api/
│   │   ├── client.ts            # Axios instance con interceptors
│   │   ├── auth.ts              # /auth/* endpoints
│   │   ├── users.ts             # /users/* endpoints
│   │   ├── discovery.ts         # /discovery endpoint
│   │   ├── swipes.ts            # /swipes endpoint
│   │   ├── matches.ts           # /matches endpoint
│   │   └── chat.ts              # /chats/* endpoints
│   ├── components/
│   │   ├── atoms/               # Button, Input, Avatar, Badge, etc.
│   │   ├── molecules/            # SwipeCard, MatchCard, ChatBubble
│   │   ├── organisms/            # BottomNav, DiscoveryStack, ChatWindow
│   │   └── templates/            # AppLayout, AuthLayout, ChatLayout
│   ├── hooks/
│   │   ├── useAuth.ts           # Auth state hook
│   │   ├── useSwipe.ts          # Swipe gesture logic
│   │   ├── useMatches.ts        # Matches fetching
│   │   └── useChat.ts           # Chat + messages
│   ├── stores/
│   │   ├── authStore.ts         # Zustand: user, token, login/logout
│   │   ├── discoveryStore.ts    # Zustand: current candidates
│   │   ├── matchesStore.ts      # Zustand: matches list
│   │   └── chatStore.ts         # Zustand: active chat messages
│   ├── pages/
│   │   ├── LoginPage.tsx
│   │   ├── RegisterPage.tsx
│   │   ├── discovery/
│   │   │   └── DiscoveryPage.tsx
│   │   ├── matches/
│   │   │   ├── MatchesPage.tsx
│   │   │   └── MatchDetailPage.tsx
│   │   ├── chat/
│   │   │   └── ChatPage.tsx
│   │   └── profile/
│   │       └── ProfilePage.tsx
│   ├── types/
│   │   ├── api.ts               # Request/Response types
│   │   ├── user.ts
│   │   ├── match.ts
│   │   ├── message.ts
│   │   └── swipe.ts
│   ├── utils/
│   │   ├── formatters.ts        # Date, time formatters
│   │   └── validators.ts         # Zod schemas
│   └── styles/
│       └── globals.css           # Tailwind + CSS variables
├── public/
│   └── favicon.svg
├── index.html
├── vite.config.ts
├── tailwind.config.ts
├── tsconfig.json
└── package.json
```

### Backend Architecture

```
backend/
├── cmd/
│   └── server/
│       └── main.go              # Entry point, server setup
├── internal/
│   ├── api/
│   │   ├── handlers/
│   │   │   ├── auth.go         # POST /auth/register, POST /auth/login, GET /auth/me
│   │   │   ├── users.go         # GET /users/{id}, PUT /users/{id}
│   │   │   ├── discovery.go     # GET /discovery?user_id=
│   │   │   ├── swipes.go        # POST /swipes
│   │   │   ├── matches.go       # GET /matches?user_id=
│   │   │   ├── chats.go         # GET /chats/{match_id}, POST /chats/{match_id}/messages
│   │   │   └── kyc.go           # POST /kyc/verify
│   │   ├── middleware/
│   │   │   ├── auth.go          # JWT validation middleware
│   │   │   ├── cors.go          # CORS headers
│   │   │   └── ratelimit.go     # Rate limiting (100 req/min)
│   │   ├── router.go            # gorilla/mux router setup
│   │   └── server.go            # HTTP server config
│   ├── db/
│   │   ├── db.go                # SQLite connection (WAL mode)
│   │   ├── migrations/
│   │   │   └── 001_initial.sql  # Schema DDL
│   │   └── seed.go              # Dev seed data
│   ├── models/
│   │   ├── user.go
│   │   ├── swipe.go
│   │   ├── match.go
│   │   ├── chat.go
│   │   └── message.go
│   ├── services/
│   │   ├── auth.go              # bcrypt, JWT generation
│   │   ├── discovery.go          # Blind swipe algorithm
│   │   ├── match.go             # Match detection (mutual like)
│   │   ├── chat.go               # Chat + messages
│   │   └── kyc.go               # KYC mock
│   └── workers/
│       └── expiration.go         # Goroutine: check chat expiration every 60s
├── go.mod
├── go.sum
└── Dockerfile
```

### State Management (Zustand)

```typescript
// authStore
interface AuthStore {
  userId: string | null;
  token: string | null;
  isAuthenticated: boolean;
  login: (userId: string, token: string) => void;
  logout: () => void;
}

// discoveryStore
interface DiscoveryStore {
  candidates: User[];
  currentIndex: number;
  swipe: (direction: 'like' | 'nope') => Promise<void>;
  loadMore: () => Promise<void>;
}

// matchesStore
interface MatchesStore {
  matches: Match[];
  load: () => Promise<void>;
}

// chatStore
interface ChatStore {
  messages: Record<string, Message[]>; // chatId -> messages
  send: (chatId: string, content: string) => Promise<void>;
  load: (chatId: string) => Promise<void>;
}
```

### API Contract

#### Auth
```
POST /api/v1/auth/register
Body: { dni: string, real_name: string, email: string, password: string }
Response: { user_id: string, token: string }

POST /api/v1/auth/login
Body: { email: string, password: string }
Response: { user_id: string, token: string }

GET /api/v1/auth/me?user_id={id}
Headers: Authorization: Bearer {token}
Response: { id, real_name, aka_name, aka_rotations, mode, trust_score }
```

#### Discovery
```
GET /api/v1/discovery?user_id={id}
Headers: Authorization: Bearer {token}
Response: { candidates: [{ id, photo_url, age, location }] }
```

#### Swipes
```
POST /api/v1/swipes
Headers: Authorization: Bearer {token}
Body: { swiper_id: string, target_id: string, direction: "like" | "nope" }
Response: { matched: boolean }
```

#### Matches
```
GET /api/v1/matches?user_id={id}
Headers: Authorization: Bearer {token}
Response: { matches: [{ id, user1_id, user2_id, created_at, last_message }] }
```

#### Chat
```
GET /api/v1/chats/{match_id}/messages?user_id={id}
Headers: Authorization: Bearer {token}
Response: { messages: [{ id, sender_id, content, created_at }] }

POST /api/v1/chats/{match_id}/messages
Headers: Authorization: Bearer {token}
Body: { sender_id: string, content: string }
Response: { id, created_at }
```

---

## 7. Data Model

### Schema (SQLite)

```sql
CREATE TABLE users (
    id          TEXT PRIMARY KEY,
    dni_hash    TEXT NOT NULL,          -- SHA-256 o bcrypt
    real_name   TEXT NOT NULL,
    email       TEXT UNIQUE NOT NULL,   -- plaintext (búsqueda)
    password_hash TEXT NOT NULL,         -- bcrypt
    aka_name    TEXT,
    aka_rotations INTEGER DEFAULT 0,
    mode        TEXT DEFAULT 'normal',   -- 'normal' | 'anonymous'
    trust_score INTEGER DEFAULT 50,
    created_at  DATETIME DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE swipes (
    id          TEXT PRIMARY KEY,
    swiper_id   TEXT NOT NULL REFERENCES users(id),
    target_id   TEXT NOT NULL REFERENCES users(id),
    direction   TEXT NOT NULL,           -- 'like' | 'nope'
    created_at  DATETIME DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(swiper_id, target_id)
);

CREATE TABLE matches (
    id          TEXT PRIMARY KEY,
    user1_id    TEXT NOT NULL REFERENCES users(id),
    user2_id    TEXT NOT NULL REFERENCES users(id),
    created_at  DATETIME DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE chats (
    id          TEXT PRIMARY KEY,
    match_id    TEXT UNIQUE NOT NULL REFERENCES matches(id),
    expires_at  DATETIME,
    created_at  DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at  DATETIME DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE messages (
    id          TEXT PRIMARY KEY,
    chat_id     TEXT NOT NULL REFERENCES chats(id),
    sender_id   TEXT NOT NULL REFERENCES users(id),
    content     TEXT NOT NULL,
    read        INTEGER DEFAULT 0,
    created_at  DATETIME DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE trust_events (
    id          TEXT PRIMARY KEY,
    user_id     TEXT NOT NULL REFERENCES users(id),
    event_type  TEXT NOT NULL,          -- 'kyc_verified', 'report', 'fake_detected'
    delta       INTEGER NOT NULL,
    created_at  DATETIME DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_swipes_swiper ON swipes(swiper_id);
CREATE INDEX idx_matches_user1 ON matches(user1_id);
CREATE INDEX idx_matches_user2 ON matches(user2_id);
CREATE INDEX idx_chats_match ON chats(match_id);
CREATE INDEX idx_messages_chat ON messages(chat_id);
```

---

## 8. Security Model

| Concern | Mitigación |
|---|---|
| Password storage | bcrypt (cost 12) |
| JWT | HS256 con expiry 24h, secret en env |
| DNI privacy | Almacenado como hash (no reversible) |
| SQL injection | Prepared statements (go-sqlite3) |
| CORS | Origen específico en whitelist |
| Rate limiting | 100 req/min por IP |
| Auth middleware | JWT validation en todas las rutas /api/* |
| Secrets | Variables de entorno, nunca en código |

---

## 9. Folder Structure — Vista Completa

```
social-citas/
├── frontend/                    # React 19 + Vite + TypeScript
│   ├── src/
│   │   ├── api/               # Axios client + endpoint functions
│   │   ├── components/
│   │   │   ├── atoms/        # Button, Input, Avatar, Badge, etc.
│   │   │   ├── molecules/     # SwipeCard, MatchCard, ChatBubble
│   │   │   ├── organisms/     # BottomNav, DiscoveryStack, ChatWindow
│   │   │   └── templates/     # AppLayout, AuthLayout, ChatLayout
│   │   ├── hooks/             # useAuth, useSwipe, useMatches, useChat
│   │   ├── stores/            # Zustand stores
│   │   ├── pages/             # Login, Register, Discovery, Matches, Chat, Profile
│   │   ├── types/             # TypeScript interfaces
│   │   ├── utils/             # Formatters, validators
│   │   └── styles/            # Tailwind + CSS variables
│   ├── public/
│   ├── index.html
│   ├── vite.config.ts
│   ├── tailwind.config.ts
│   └── package.json
├── backend/                    # Go 1.25 + SQLite
│   ├── cmd/server/main.go
│   ├── internal/
│   │   ├── api/
│   │   │   ├── handlers/      # auth, users, discovery, swipes, matches, chats, kyc
│   │   │   ├── middleware/    # auth, cors, ratelimit
│   │   │   ├── router.go
│   │   │   └── server.go
│   │   ├── db/                # db.go, migrations/, seed.go
│   │   ├── models/            # user, swipe, match, chat, message
│   │   ├── services/          # auth, discovery, match, chat, kyc
│   │   └── workers/           # expiration worker
│   ├── go.mod
│   ├── go.sum
│   └── Dockerfile
├── plans/
│   └── social-citas/
│       ├── DESIGN.md          # Este documento
│       └── PLAN.md            # Plan de implementación
└── SPEC.md                    # Spec del skill (referencia)
```

---

## 10. Open Questions (Pendientes CEO)

| # | Pregunta | Opciones |
|---|---|---|
| 1 | ¿Photo upload: propio archivo o URL? | A: File upload (S3) / B: URL externa |
| 2 | ¿Notificaciones push? | A: Firebase / B: No en MVP |
| 3 | ¿Analytics? | A: Posthog / B: No en MVP |
| 4 | ¿Tercero KYC real? | A: Onfido/Veriff / B: Mock MVP |

---

**¿Aprobás este DESIGN.md para proceder a generar el PLAN.md?**
