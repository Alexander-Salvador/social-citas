# Social Citas — Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use `compose:subagent` (recommended) or `compose:execute` to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Redesarrollar Social Citas con architecture profesional, design system, y seguridad real.

**Architecture:** React 19 SPA con Zustand + Go REST API + SQLite (PostgreSQL-ready). Separación clara frontend/backend. Auth con bcrypt + JWT. Mobile-first responsive.

**Tech Stack:**
- Frontend: React 19, Vite, TypeScript, Tailwind v4, Zustand, React Router 6
- Backend: Go 1.25, go-sqlite3, gorilla/mux, golang.org/x/crypto/bcrypt
- Testing: Vitest + Playwright (frontend), Go testing (backend)
- Package manager: pnpm (frontend), go mod (backend)

---

## Global Constraints

- Passwords: bcrypt cost 12 mínimo
- JWT: HS256 con expiry 24h, secret en variable de entorno
- API versioning: todas las rutas `/api/v1/*`
- Mobile-first: breakpoints 640px / 1024px
- WCAG 2.1 AA: contraste 4.5:1 mínimo
- Rate limiting: 100 req/min por IP
- No secrets hardcoded: variables de entorno obligatorias
- TypeScript strict mode
- Go modules: CGO-free

---

## File Structure

### Frontend
```
frontend/src/
├── api/client.ts          # Axios instance con interceptors auth
├── api/endpoints.ts       # Typed API functions
├── components/
│   ├── atoms/             # 10 atomic components
│   ├── molecules/         # 7 molecular components
│   ├── organisms/         # 5 organism components
│   └── templates/         # 3 layout templates
├── hooks/                # 4 custom hooks
├── stores/               # 4 Zustand stores
├── pages/                # 6 page components
├── types/                # 5 type definition files
├── utils/                # 2 utility files
└── styles/globals.css     # Tailwind + CSS variables
```

### Backend
```
backend/
├── cmd/server/main.go    # Entry point
├── internal/
│   ├── api/
│   │   ├── handlers/    # 7 handler files
│   │   ├── middleware/   # 3 middleware files
│   │   ├── router.go
│   │   └── server.go
│   ├── db/
│   │   ├── db.go        # SQLite WAL setup
│   │   └── migrations/001_initial.sql
│   ├── models/           # 5 model files
│   ├── services/         # 5 service files
│   └── workers/          # expiration worker
├── go.mod
└── Dockerfile
```

---

## Phases

### Phase 1: Foundation (Días 1-2)
- [ ] Backend: Auth handler con bcrypt + JWT
- [ ] Backend: User model + CRUD
- [ ] Backend: SQLite migrations
- [ ] Frontend: Project setup (Vite + Tailwind + TypeScript)
- [ ] Frontend: Design system atoms (Button, Input, Avatar, Badge)
- [ ] Frontend: Auth pages (Login, Register) conectados al backend
- [ ] Frontend: Zustand authStore
- [ ] Testing: Backend auth unit tests (bcrypt, JWT verify)

### Phase 2: Discovery + Swipe (Días 3-4)
- [ ] Backend: Discovery endpoint (blind swipe candidates)
- [ ] Backend: Swipes endpoint + match detection
- [ ] Backend: Matches endpoint
- [ ] Frontend: Discovery page (SwipeCard component)
- [ ] Frontend: Matches list page
- [ ] Frontend: DiscoveryStore + MatchesStore
- [ ] Testing: Backend swipe + match logic tests

### Phase 3: Chat (Días 5-6)
- [ ] Backend: Chat + Messages endpoints
- [ ] Backend: Expiration worker (goroutine)
- [ ] Frontend: Chat page (ChatBubble, MessageInput)
- [ ] Frontend: ChatStore + useChat hook
- [ ] Frontend: ChatLayout template
- [ ] Testing: Backend chat tests

### Phase 4: Profile + Polish (Días 7-8)
- [ ] Backend: User update (mode switch, AKA rotation)
- [ ] Backend: Trust score events
- [ ] Frontend: Profile page con modo Anónimo toggle
- [ ] Frontend: Trust score badge
- [ ] Frontend: BottomNav + responsive layout
- [ ] E2E: Playwright tests (registro → discovery → match → chat)
- [ ] E2E: Visual regression (Percy o Playwright screenshots)

---

## Tasks

### Phase 1.1: Backend Auth Foundation

**Tarea 1.1.1:** Crear migrations SQL
```
Files:
- backend/internal/db/migrations/001_initial.sql

Schema completa: users, swipes, matches, chats, messages, trust_events + indexes
```

**Tarea 1.1.2:** Refactorizar auth handler con bcrypt
```
Files:
- backend/internal/api/handlers/auth.go

Cambios:
- Register: bcrypt.GenerateFromPassword (cost 12)
- Login: bcrypt.CompareHashAndPassword
- JWT: header.payload.signature con time expiry
```

**Tarea 1.1.3:** Middleware JWT validation
```
Files:
- backend/internal/api/middleware/auth.go

Intercepta todas las rutas /api/* → valida Bearer token → inyecta user_id en request context
```

**Tarea 1.1.4:** Rate limiting middleware
```
Files:
- backend/internal/api/middleware/ratelimit.go

100 req/min por IP usando sliding window counter
```

### Phase 1.2: Frontend Foundation

**Tarea 1.2.1:** Setup proyecto + design tokens
```
Files:
- frontend/vite.config.ts (proxy /api → :8080)
- frontend/tailwind.config.ts (custom colors, fonts)
- frontend/src/styles/globals.css (CSS variables)
- frontend/src/types/api.ts (Request/Response types)
```

**Tarea 1.2.2:** Atomic components
```
Files:
- frontend/src/components/atoms/Button.tsx
- frontend/src/components/atoms/Input.tsx
- frontend/src/components/atoms/Avatar.tsx
- frontend/src/components/atoms/Badge.tsx
- frontend/src/components/atoms/Spinner.tsx
- frontend/src/components/atoms/Skeleton.tsx
- frontend/src/components/atoms/Switch.tsx
- frontend/src/components/atoms/Card.tsx
- frontend/src/components/atoms/Text.tsx
- frontend/src/components/atoms/Divider.tsx
```

**Tarea 1.2.3:** Auth pages + API client
```
Files:
- frontend/src/api/client.ts (Axios instance)
- frontend/src/api/endpoints.ts (typed functions)
- frontend/src/stores/authStore.ts
- frontend/src/pages/LoginPage.tsx
- frontend/src/pages/RegisterPage.tsx
- frontend/src/components/templates/AuthLayout.tsx
```

### Phase 2.1: Discovery + Swipe Backend

**Tarea 2.1.1:** Discovery handler
```
Files:
- backend/internal/api/handlers/discovery.go

GET /api/v1/discovery?user_id=
Retorna candidatos que el usuario aún no ha swipado
```

**Tarea 2.1.2:** Swipes + Match detection
```
Files:
- backend/internal/api/handlers/swipes.go
- backend/internal/services/match.go

POST /api/v1/swipes {swiper_id, target_id, direction}
Match = ambos se likearon → crear match + chat
```

### Phase 2.2: Discovery + Swipe Frontend

**Tarea 2.2.1:** SwipeCard + useSwipe hook
```
Files:
- frontend/src/components/molecules/SwipeCard.tsx
- frontend/src/hooks/useSwipe.ts (gesture handler)
- frontend/src/stores/discoveryStore.ts
```

**Tarea 2.2.2:** Discovery page
```
Files:
- frontend/src/pages/discovery/DiscoveryPage.tsx
- frontend/src/components/templates/AppLayout.tsx (con BottomNav)
```

**Tarea 2.2.3:** Matches page
```
Files:
- frontend/src/components/molecules/MatchCard.tsx
- frontend/src/pages/matches/MatchesPage.tsx
- frontend/src/stores/matchesStore.ts
```

### Phase 3.1: Chat Backend

**Tarea 3.1.1:** Chat + Messages handlers
```
Files:
- backend/internal/api/handlers/chats.go
- backend/internal/models/message.go

GET /api/v1/chats/{match_id}/messages
POST /api/v1/chats/{match_id}/messages
```

**Tarea 3.1.2:** Expiration worker
```
Files:
- backend/internal/workers/expiration.go

Goroutine cada 60s: busca chats sin actividad 8h → marca expires_at
```

### Phase 3.2: Chat Frontend

**Tarea 3.2.1:** Chat molecules + ChatStore
```
Files:
- frontend/src/components/molecules/ChatBubble.tsx
- frontend/src/components/molecules/MessageInput.tsx
- frontend/src/stores/chatStore.ts
- frontend/src/hooks/useChat.ts
```

**Tarea 3.2.2:** Chat page
```
Files:
- frontend/src/pages/chat/ChatPage.tsx
- frontend/src/components/templates/ChatLayout.tsx
```

### Phase 4.1: Profile + Polish Backend

**Tarea 4.1.1:** User update + mode switch
```
Files:
- backend/internal/api/handlers/users.go

PUT /api/v1/users/{id}
- Actualizar real_name, aka_name
- Toggle mode: normal ↔ anonymous
- AKA rotation: genera nuevo aka_name aleatorio
```

**Tarea 4.1.2:** Trust score events
```
Files:
- backend/internal/api/handlers/trust.go

POST /api/v1/trust/events
KYC verified → +20
Report filed → -10
Fake detected → -30
```

### Phase 4.2: Profile + Polish Frontend

**Tarea 4.2.1:** Profile page
```
Files:
- frontend/src/pages/profile/ProfilePage.tsx

- Trust score badge
- Modo Anónimo toggle (Switch)
- AKA rotation button
- Edit profile
```

**Tarea 4.2.2:** BottomNav responsive
```
Files:
- frontend/src/components/organisms/BottomNav.tsx
- frontend/src/components/organisms/Sidebar.tsx (desktop)
```

### Phase 4.3: E2E Testing

**Tarea 4.3.1:** Playwright setup
```
Files:
- frontend/e2e/
- frontend/playwright.config.ts

Screenshots baseline para regression visual
```

**Tarea 4.3.2:** E2E test suite
```
Tests:
1. Registro → redirect a /app/discovery
2. Login → redirect a /app/discovery
3. Discovery → swipe like → ver en matches
4. Match → abrir chat → enviar mensaje
5. Profile → toggle anonymous → ver aka_name
```

---

## Squad Assignments

| Lead | Fase | Responsabilidad |
|---|---|---|
| **Thavren** (Platform) | Phases 1-4 | Backend architecture, DB, auth, middleware, workers |
| **Dante** (Digital Product) | Phases 1-4 | Frontend components, stores, pages, API client |
| **Elena** (UX Design) | Phase 1 | Design tokens, atom/molecule specs, visual QA |

---

## Definition of Done

- [ ] Todos los endpoints tienen tests unitarios
- [ ] E2E test suite pasa 100%
- [ ] Lighthouse score ≥ 90 (Performance, Accessibility)
- [ ] WCAG 2.1 AA contrast ratio verificado
- [ ] No console errors en ninguna page
- [ ] Responsive en 320px, 640px, 1024px, 1440px
- [ ] Auth: bcrypt verify → ok, wrong password → error, JWT expired → 401
