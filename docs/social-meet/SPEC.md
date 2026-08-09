# SPEC.md — Social Meet (Proyecto B)

> **Estado**: SPEC.md — Concepto validado por investigación
> **Versión**: 1.0
> **Fecha**: 2026-07-27
> **Tipo**: App de citas premium con seguridad avanzada

---

## 1. Concepto & Visión

Plataforma de citas que fusiona:
- Matching directo (NO swiping — eliminamos fricción como Bumble Q4 2026)
- Chat con expiración por inactividad (único en el mercado)
- "Cita Segura" con GPS tracking en tiempo real (modelo Uber PSRT)
- Perfil Real vs. Perfil Anónimo con username rotativo
- Trust Score público
- Quedadas Random con alta urgencia (30 min)

**Diferenciación**: La única app de citas que elimina matches muertos con timers obligatorios y que tiene tracking real de seguridad con sharing a autoridades. La confianza se construye con KYC obligatorio + Trust Score visible.

**Mercado inicial**: Perú (fase 1), expansión LATAM con leyes similares.

---

## 2. Sistema de Citas — 2 Modos

### Modo Real
- Nombre real + DNI verificado (KYC obligatorio)
- Username fijo
- Ratings van a perfil permanente
- Sin rotación

### Modo Anónimo (Random)
- Username autoelegido (sin datos personales)
- Username ROTATIVO post-encuentro
- Pool de usernames dinámicos
- Segmentación por género + edad

---

## 3. Flujo de Citas

```
1. USUARIO VE CARDS
   → Edad, género, ubicación, Trust Score, badges
   → Click directo (no swipe) = MATCH INSTANTÁNEO
   → No like/swipe friction — decisión rápida

2. CHAT CON TIMER
   → Timer de 24h para PRIMER MENSAJE
   → Si no hay respuesta en 8h → ALERTA: "Tu chat expira en 16h"
   → Si timer llega a 0 sin actividad → CHAT ARCHIVADO
   → Ambos reciben: "Chat cerrado por inactividad"

3. CONFIRMACIÓN DE QUEDADA
   → Si quieren encontrarse → activan "Cita Segura"
   → Aceptan términos + comparten ubicación + teléfono

4. CITA SEGURA (durante la cita)
   → GPS en tiempo real (máx 4h)
   → Botón PÁNICO visible
   → Anomalías (ubicación quieta >30min) → alerta
   → Lyft-style "Smart Trip Check-In"

5. POST-CITA
   → Sin incidentes: 48h → se ofrece calificar
   → Datos GPS retenidos 30 días → luego anonimizados
   → Con incidentes: datos preservados + autoridades

6. CALIFICACIÓN MUTUA
   → 1-5 stars
   → Feedback de texto
   → Trust Score actualizado
   → Capacidad de apelación si el feedback es injusto
```

---

## 4. Sistema de Chat — Timers Validados

| Escenario | Timer | Justificación |
|-----------|-------|---------------|
| Match nuevo — primer mensaje | 24h | Presión sin asfixia |
| Chat activo — respuesta mínima | 8h | Keep alive sin saturar |
| Chat inactivo — cierre | 24h totales sin actividad | Equivalente a timeout dating apps |
| Quedada random confirmada | 30 min para confirmar | Alta urgencia tipo sportsbook |
| Video speed date (futuro) | 3 min | Validado por Tinder LA 2026 |

---

## 5. CITA SEGURA — Sistema de Seguridad

### Basado en: Uber PSRT + Lyft Smart Trip Check-In

```
STEP 1 — CONFIRMACIÓN
├── Aceptan T&C con clause legal:
│   "Entiendo que mi ubicación será trackeada durante la cita
│   y mis datos podrán ser compartidos con autoridades competentes
│   en caso de incidente, conforme a Ley 29733 y CPP Perú"
└── Compartir ubicación = obligatorio

STEP 2 — DURANTE (máx 4h)
├── GPS en tiempo real → nuestros servers
├── Anomalías → alerta "¿Estás bien?"
├── Botón PÁNICO → alerta inmediata
└── Cuenta bloqueada pending investigación

STEP 3 — POST-CITA
├── 48h sin incidentes → ofrecer calificación
├── Datos retenidos 30 días
├── Anonimizados si no hay denuncia

STEP 4 — CON INCIDENTE
├── Orden judicial o emergencia:
│   - IP + teléfono (KYC verificado)
│   - Ubicación GPS del momento
│   - Historial de mensajes
└── MLAT si el agresor está fuera del Perú
```

### Binding Legal Requerido

> *"Al activar Cita Segura, el usuario acepta que la plataforma 
> podrá recolectar y preservar datos de ubicación, IP y teléfono 
> para cooperar con autoridades competentes en caso de denuncia 
> formal o emergencia, conforme a Ley 29733 (Protección de Datos 
> Personales) y el Código Procesal Penal del Perú."*

---

## 6. Trust Score (Calificación de Integridad)

### Variables

| Componente | Puntos |
|------------|--------|
| Verificación DNI | +15 |
| Encuentros completados | +2 c/u (max +30) |
| Rating promedio (mutuo) | × peso 2.0 |
| Antigüedad en app | +1 pt/mes (max +10) |
| Quedadas random completadas | +3 c/u (max +15) |
| Citas canceladas (sin justificación) | −5 c/u |
| Reportes en contra | −10 c/u |
| Chat abandonado | −3 pts |
| Amonestaciones | −5 c/u |

### Badges
- 🏆 "Verificado" — DNI confirmado
- ⭐ "Top Rater" — 4.5+ promedio + 20+ citas
- 🔥 "Streak" — 5+ citas consecutivas sin cancelación
- 🛡️ "Compañero Seguro" — 10+ citas completadas con buen rating
- ⚡ "Flash" — Quedadas random completadas en <24h
- ❤️ "Popular" — Alta cantidad de matches reales

---

## 7. Modelo de Pagos / Suscripciones

| Plan | Precio | Beneficios |
|------|--------|------------|
| Free | $0 | 10 citas/mes, 1 quedada random |
| Pro | $9.99/mes | 30 citas, 5 quedadas, username fijo |
| Plus | $19.99/mes | Citas ilimitadas, experiencias premium, badge verificado |
| Premium | $39.99/mes | Todo anterior + acceso prioritario + filtro confianza alto |

---

## 8. Moderación

- Términos claros + aceptación de ley penal al registro
- IA: escaneo de mensajes (palabras clave, patrones de grooming)
- Reporte de usuarios en cada chat
- Moderador humano: revisión <4h
- Baneo + reporte a autoridades si aplica
- "Are You Sure?" + "Does This Bother You?" como Tinder (LLM-powered)

---

## 9. Disputas / Incumplimientos

- Se piden evidencias de ambas partes
- Documento de identidad en archivo = prácticamente imposible re-registro
- Cuenta suspendida hasta resolución
- Capacidad de apelación para feedback negativo

---

## 10. Arquitectura Legal

| Tema | Status |
|------|--------|
| KYC obligatorio 18+ | ✅ Obligatorio desde registro |
| Tracking GPS en tiempo real | ✅ Legal con consentimiento explícito |
| Compartir datos con autoridades | ✅ Solo tras orden judicial o emergencia |
| Retención de datos (ubicación) | ✅ 30 días post-cita, luego anonimizado |
| Sin dinero en la plataforma | ✅ Solo suscripciones = sin SBS |

---

## 11. Roadmap Tentativo

| Fase | Timeline | Entregable |
|------|---------|------------|
| F0 | Semana 1-2 | SPEC.md, investigación legal completa |
| F1 | Mes 1-2 | UX con Elena, prototipos |
| F2 | Mes 3-4 | MVP Web (matching + chat timered + Cita Segura) |
| F3 | Mes 5-6 | Beta cerrada Perú |
| F4 | Mes 7-9 | Lanzamiento público |
| F5 | Mes 10-12 | Escalamiento LATAM |

---

## 12. Open Questions

- [ ] ¿Nombre definitivo del producto?
- [ ] ¿Video speed dating como feature adicional?
- [ ] ¿Quedadas grupales (mínimo 4 personas) para usuarios 16-17?
- [ ] ¿Modelo de apelación de feedback cómo funciona exactamente?
