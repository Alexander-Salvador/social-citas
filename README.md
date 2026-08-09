# Social Meet

> Dating app premium con seguridad avanzada y GPS tracking

## Descripción

Social Meet es una aplicación de citas revolucionaria que prioriza la seguridad del usuario. Con características únicas como chat que expira por inactividad, GPS tracking en tiempo real, y verificación de identidad obligatoria.

## Módulos

- **Backend**: Go API + GraphQL (`/social-citas/backend`)
- **Frontend**: React 19 SPA (`/social-citas/frontend`)
- **Plans**: Documentación del proyecto

## Features

- **Chat con Timer** - 24h para primer mensaje, 8h entre mensajes
- **Cita Segura** - GPS tracking con compartir a autoridades
- **KYC Obligatorio** - Verificación de identidad
- **Trust Score** - Reputación visible
- **Username Rotativo** - Privacidad post-encuentro
- **Blind Swipe** - Fotos ocultas hasta match

## Stack

| Capa | Tech |
|------|------|
| Frontend | React 19, TypeScript, Tailwind v4, Zustand |
| Backend | Go 1.22, GraphQL, SQLite |
| Auth | JWT RS256 |

## Desarrollo

```bash
# Backend
cd social-citas/backend && go run cmd/server/main.go

# Frontend  
cd social-citas/frontend && pnpm dev
```

## Roadmap

Ver `plans/social-meet/PLAN.md`

## Licencia

Proprietario
