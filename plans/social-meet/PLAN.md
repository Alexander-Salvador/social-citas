# PLAN — Social Meet (Proyecto B)

> **Versión**: 1.0
> **Fecha**: 2026-07-27
> **Estado**: Listo para UX
> **Proyecto**: App de citas premium con seguridad avanzada

---

## Resumen Ejecutivo

**Social Meet** es la primera app de citas con chat que expira por inactividad y con "Cita Segura" — GPS tracking real con sharing a autoridades. El modelo de negocio es suscripciones + features premium.

**Diferenciación clave**:
- Chat que presiona a IRL (no más matches muertos)
- Cita Segura con tracking (modelo Uber PSRT)
- KYC obligatorio + Trust Score visible
- Username rotativo post-encuentro

**Mercado**: Perú (fase 1), LATAM expansión.

---

## Fases del Proyecto

### FASE 0 — Foundation (Semana 1-2)
**Owner**: Dante + Squad
**Entregables**:
- [x] SPEC.md completo (este documento)
- [x] Investigación de mercado (F2, F3, F5)
- [ ] Opinion legal formal (abogado Perú)
- [ ] Nombre del producto
- [ ] Wireframes básicos con Elena (UX)

**Criterio de cierre**: SPEC.md aprobado.

### FASE 1 — Diseño UX (Mes 1-2)
**Owner**: Elena (UX Design) + Elena-frontend
**Entregables**:
- [ ] Flujo de pantallas completo
- [ ] Sistema de diseño (colors, typography, components)
- [ ] Prototipo interactivo (Figma o similar)
- [ ] User journeys: registro, match, chat, cita segura, calificación
- [ ] Mobile-first approach (PWA para inicio)

**Criterio de cierre**: Prototipo aprobado por Braka.

### FASE 2 — MVP Development (Mes 3-4)
**Owner**: Dante + Sergio + Elena-frontend + Nora
**Stack**: React 18 + TypeScript + Vite (frontend), API Go (backend)
**Entregables**:
- [ ] Registro + KYC (Onfido/Veriff integration)
- [ ] Perfil Real + Perfil Anónimo
- [ ] Feed de cards (matching directo, NO swipe)
- [ ] Chat con timer (24h primer mensaje, 8h entre mensajes)
- [ ] Sistema Cita Segura (GPS tracking, botón pánico)
- [ ] Trust Score + Badges
- [ ] Quedadas Random (30 min para confirmar)
- [ ] Sistema de reportes + moderación

**Criterio de cierre**: Tests passing + demo funcional.

### FASE 3 — Beta Cerrada (Mes 5-6)
**Owner**: Uriel-devops + Nora
**Entregables**:
- [ ] Deploy en staging
- [ ] 50-100 usuarios beta en Perú
- [ ] Bug fixing basado en feedback
- [ ] Medición: chats completados, citas concretadas, NPS
- [ ] iteration sobre Cita Segura

**Criterio de cierre**: NPS > 50, < 5% bugs críticos, 30%+ de chats que resultan en cita.

### FASE 4 — Lanzamiento (Mes 7-9)
**Owner**: Todo el squad
**Entregables**:
- [ ] Landing page + marketing
- [ ] Lanzamiento público Perú
- [ ] Primeros 1,000 usuarios activos
- [ ] Posicionamiento en App Stores
- [ ] Press coverage ("la app que elimina matches muertos")

**Criterio de cierre**: 1,000 MAU, Revenue $0 (fase de crecimiento).

### FASE 5 — Escalamiento (Mes 10-12)
**Owner**: Sofía (Commercial) + Squad
**Entregables**:
- [ ] Expansión a países LATAM
- [ ] Video speed dating (3 min, como Tinder piloting LA)
- [ ] Modelo premium detallado
- [ ] 10,000+ usuarios activos

---

## Estructura del Repo

```
social-tbg-2/
├── docs/
│   ├── SPEC.md              ← Este documento
│   ├── ARCHITECTURE.md      ← Pendiente
│   └── LEGAL.md             ← Pendiente
├── research/
│   ├── REPORT.md            ← Investigación completa
│   └── findings/
│       ├── F1.md            ← Subastas/Sportsbooks
│       ├── F2.md            ← Dating Apps AI
│       ├── F3.md            ← Gamificación
│       ├── F4.md            ← SBS/Escrow Perú
│       └── F5.md            ← Tracking/Seguridad
├── plan/
│   └── PLAN.md              ← Este documento
├── src/
│   ├── frontend/            ← React 18 + TypeScript + Vite
│   └── backend/             ← Go API
└── config/
    └── *.md                 ← Configuraciones
```

---

## Equipo

| Rol | Nombre | País | Responsabilidad |
|-----|--------|------|----------------|
| Lead | Dante | 🇨🇴 Colombia | Producto digital, frontend |
| Backend | Sergio | 🇬🇷 Greece | APIs, Go runtime |
| Frontend | Elena-frontend | 🇪🇸 Spain | React, TypeScript, Vite |
| Full-stack | Nora | 🇩🇪 Germany | Feature flags, testing E2E |
| Deploy | Uriel-devops | 🇮🇱 Israel | CI/CD, build pipeline |

---

## Riesgos

| Riesgo | Probabilidad | Impacto | Mitigación |
|--------|-------------|---------|------------|
| Usuarios rechazan GPS tracking | Media | Alto | Onboarding claro de beneficios de seguridad |
| Ley de datos personales bloquea Cita Segura | Baja | Alto | Consentimiento explícito + base legal |
| Competidor copia chat con expiración | Media | Medio | First mover advantage + marca |
| Gen Z skeptical de apps de citas | Media | Medio | UX moderna + AI para matching |

---

## Decisiones Pendientes

1. **Nombre del producto** (pendiente)
2. **Video speed dating** — ¿lo incluimos en MVP o fase 2?
3. **Quedadas grupales** — ¿para usuarios 16-17 con restricciones?
4. **Modelo de apelación de feedback** — cómo funciona exactamente
