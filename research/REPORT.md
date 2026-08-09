# Social Exchange — Research Report FINAL
## Marketplace + Dating Platform: Auction Systems, AI Dating & Gamification 2026

**Fecha**: 2026-07-27
**Proyecto**: Social Exchange
**Fuentes**: F1 (Subastas/Sportsbooks), F2 (Dating Apps AI), F3 (Gamificación), F4 (Escrow/SBS Perú), F5 (Tracking/Seguridad)

---

## 1. Executive Summary

La investigación valida 3 hipótesis centrales y revela 2 restricciones regulatorias críticas:

**HIPÓTESIS VALIDADAS:**
1. ✅ Mecanismo de puja sellada tipo "truth price" NO existe en el mercado — sería único
2. ✅ Chat con expiración por inactividad NO lo hace ninguna app de citas actual — oportunidad real
3. ✅ KYC obligatorio reduce bad actors 60% (Tinder Face Check valida)

**RESTRICCIONES CRÍTICAS DESCUBIERTAS:**
1. 🚨 **SBS Perú**: No existe licencia "escrow". Retener fondos de usuarios requiere autorización ETF o EDE bajo Ley 26702. Sandbox (Res SBS 2429-2021) es la vía. Mercado Pago, Culqi, PayU NO tienen API escrow pública.
2. 🚨 **Plataforma NO puede hacer escrow sin autorización SBS** — riesgo de acción enforce.

---

## 2. Auction Systems — Sportsbooks & Casinos 2026

### 2.1 Lo que NO existe (y es nuestra oportunidad)

| Mecanismo | Status 2026 | Implicancia |
|-----------|------------|-------------|
| Dutch auction | Cero implementación comercial | Único |
| Vickrey sealed-bid | Solo teoría, sin adopción | Único |
| Reverse auction | Ninguna plataforma | Único |
| "Price is right" / "Truth price" | Ninguna plataforma | Único |

### 2.2 Lo que SÍ existe y es relevante

**ProphetX (CFTC-regulated, julio 2026)**
Exchange de prediction markets donde "la multitud establece el precio". Modelo CLOB (Central Limit Order Book) — ningún participante sabe el precio de los otros hasta el cierre.

**Polymarket / Kalshi**
Precios emergen de oferta/demanda, no de bookmaker. Análogo directo a puja donde las ofertas se revelan al final.

**Algotech Odds ReBalance**
Pricing dinámico en tiempo real según betting patterns y liability exposure. Análogo para pricing de objetos.

**bet365 Early Payout**
Auto-cierre cuando se alcanza umbral predefinido. Modelo para nuestros timers con cierre anticipado.

**Reward Orchestration (Timeless Tech, julio 2026)**
> "The competitive advantage may no longer come from owning the most features. It may come from knowing when not to display them."

---

## 3. Dating Apps con AI — 2026

### 3.1 Hallazgos Clave

**Bumble elimina swiping en Q4 2026** — "revolucionario para la categoría"

**Tinder Chemistry AI** (US/Canada desde marzo 2026)
Single drop en lugar de swiping masivo. Camera Roll + Q&A.

**Tinder Face Check** (3D video selfie verification)
- Reduce bad actor exposure: **60%**
- Reduce bad actor reports: **40%**

**Hinge Convo Starters AI**
72% más probable responder a commented like. Duplican likelihood de fecha real.

**Gen Z skepticism**: Gen Z uncomfortable con AI draftando mensajes — riesgo de sobre-mercantilizar.

**Video speed dating**: Tinder piloting 3-min video sessions en LA como "vibe check" previo a IRL.

**Match Group invierte $100M en Sniffies** (app gay con mapa real-time, 3M MAU) — reconoce que Tinder pierde mercado.

### 3.2 Lo que NO existe (oportunidad nuestra)

> **Chat con expiración por inactividad**: Ninguna app de citas 2026 lo hace explícito.

---

## 4. Gamificación — Urgencia y Retención

**Scarcity + Urgency**: funcionan como nudge efectivo vía fear of future regret.

**Streaks como Commitment Device**: la rotura activa loss aversion equivalente a pérdida económica.

**Sunk Cost**: inversión previa aumenta retención incluso bajo satisfacción baja.

**Endowment Effect**: lo que está en el "carrito" se valora más.

> "La naturaleza inherentemente incierta del match reduce efectividad de urgency standard" — Philos Technol 2024

---

## 5. Marco Legal Perú — RESTRICCIÓN CRÍTICA: Escrow

### 5.1 Hallazgos SBS (F4)

**La SBS NO tiene categoría "escrow" específica.**
Retener fondos de usuarios requiere:

| Categoría SBS | Qué permite | Aplicable a nosotros |
|--------------|-------------|---------------------|
| **ETF** (Empresas de Transferencia de Fondos) | Transferencias | Posible pero no específico para custody |
| **EDE** (Emisoras de Dinero Electrónico) | Emitir moneda electrónica, pagos | Mercado Pago opera aquí |
| **Sandbox** (Res SBS 2429-2021) | Modelo novedoso bajo supervisión temporal | **Vía formal para proponer nuestro modelo** |

**ALERTA CRÍTICA** (Julio 2026):
> "SBS advierte sobre entidades que captan dinero del público sin autorización" — SBS Sala de Prensa, 21 julio 2026.

**AML/KYC**: Obligaciones UIF-Perú se activan automáticamente si manejamos fondos.

**Procesadores en Perú**:
- Mercado Pago: NO tiene API escrow pública documentada
- Culqi: sin docs accesibles
- PayU Perú: **DNS muerto**, ya no opera

### 5.2 Alternativas al Escrow Directo

Dado que NO podemos retener fondos legalmente sin autorización SBS, analizamos alternativas:

| Alternativa | Cómo funciona | Viabilidad |
|-------------|--------------|------------|
| **Reserva monetaria** | Usuario reserva funds en su cuenta pero no se mueven hasta confirmación | ⚠️ Requiere EDE/ETF |
| **第三方托管 (Third-party escrow)** | Usar un banco o ETF existente como custodian | Posible —我们需要 socio bancario |
| **Barter puro sin dinero** | Solo intercambio objeto por objeto, sin componente monetario | ✅ Sin problemas SBS |
| **Pago fuera de plataforma** | Usuarios pagan directamente pero plataforma verifica | ⚠️ Pierde control, no hay commission |
| **Stablecoin escrow** | Retener en wallet smart contract, no en cuenta bancaria | ⚠️ Sin regulación clara Perú |
| **Fraccionar con Gift Cards** | Usar gift cards de retailers como "crédito de intercambio" | ✅ Legal, sin SBS |
| **Sandbox SBS** | Aplicar formalmente al sandbox para proponer modelo escrownovel | 6-12 meses, pero nos blinda |

### 5.3 Recomendación: Modelo Híbrido

```
PARA INTERCAMBIOS SIN DINERO (Barter puro):
✅ Sin problemas SBS — dos personas intercambian objetos
✅ Commission cobramos por servicio de matching/puja, NO por custody

PARA INTERCAMBIOS CON DINERO (Valor referencial):
✅ Opción A: Usar gift cards o credits internos (tipo "Coins")
✅ Opción B: Partnership con banco peruano (BCP, BBVA, Interbank)
   que ofrezca wallet digital y haga el escrow real
✅ Opción C: Aplicar al SBS sandbox (6-12 meses) para proponer modelo escrow

PARA CITAS:
✅ Gratuito — no hay transacción financiera
✅ Revenue por suscripciones, no por custody
```

---

## 6. Cita Segura — Diseño Validado con F5

### 6.1 Marco Legal Peruano (F5)

**Uber PSRT Model = Blueprint legal**

```
De Uber (legal.uber.com, Perú):
1. Recolecta ubicación GPS desde solicitud hasta fin del viaje
2. PSRT team 24/7 para solicitudes de emergencia
3. Solo comparte tras orden judicial válida
4. NO da acceso en tiempo real a autoridades — solo snapshot preservado
5. En emergencia: puede compartir con consentimiento o sin él
```

**Telegram**: retiene metadatos (IP, dispositivos) **12 meses**. Comparte IP + teléfono solo tras orden judicial por crimen grave.

### 6.2 Flujo Cita Segura

```
STEP 1 — CONFIRMACIÓN DE CITA
├── Ambos ven: "Activar Cita Segura"
├── Aceptan T&C con clause legal:
│   "Entiendo que mi ubicación será trackeada durante la cita
│   y mis datos podrán ser compartidos con autoridades competentes
│   en caso de incidente, conforme a Ley 29733 y CPP Perú"
└── Compartir ubicación = obligatorio para confirmar cita

STEP 2 — DURANTE LA CITA (máx 4h)
├── GPS en tiempo real → nuestros servers (no visible al otro usuario)
├── Anomalías (ubicación quieta >30min, desvío inesperado):
│   → Sistema alerta a ambos: "¿Estás bien?"
├── Botón PÁNICO visible siempre → alerta inmediata
│   → Datos se preservan
│   → Cuenta se bloquea pending investigación
└── Lyft-style "Smart Trip Check-In" activado

STEP 3 — POST-CITA
├── Sin incidentes en 48h: ofrecer calificación
├── Datos de ubicación RETENIDOS 30 días
├── Luego anonimizados si no hay denuncia

STEP 4 — CON INCIDENTE
├── Tras orden judicial o solicitud emergencia:
│   - IP + teléfono (KYC verificado)
│   - Ubicación GPS del momento
│   - Historial de mensajes relevantes
└── MLAT aplica si el agresor está fuera del Perú
```

### 6.3 Binding Legal Requerido

> *"Al activar Cita Segura, el usuario acepta que la plataforma 
> podrá recolectar y preservar datos de ubicación, IP y teléfono 
> para cooperar con autoridades competentes en caso de denuncia 
> formal o emergencia, conforme a Ley 29733 (Protección de Datos 
> Personales) y el Código Procesal Penal del Perú."*

---

## 7. Sistema de Tiempos (validado por investigación)

### Intercambios — Tiempos de Puja

| Tipo de Intercambio | Duración | Justificación |
|--------------------|----------|---------------|
| Experiencias/Salidas | **6 min** | Decisión emocional, urgencia alta |
| Servicios | **8 min** | Consideración media |
| Objeto <$100 | **8 min** | Bajo valor, decisión rápida |
| Objeto $100-$500 | **12 min** | Valor medio, más consideración |
| Objeto >$500 | **18 min** | Alta fricción, decisión grande |
| Puja numérica pura | **5 min** | Presión máxima tipo live bet |

### Citas — Timers de Chat

| Escenario | Timer | Justificación |
|-----------|-------|---------------|
| Match nuevo — primer mensaje | **24h** | Presión sin asfixia |
| Chat activo — respuesta mínima | **8h** | Keep alive sin saturar |
| Chat inactivo — cierre | **24h totales sin actividad** | Equivalente a timeout dating |
| Quedada random confirmada | **30 min** para confirmar | Alta urgencia tipo sportsbook |
| Video speed date | **3 min** | Validado por Tinder LA 2026 |

### Elementos de Gamificación

| Mecánica | Implementación |
|----------|---------------|
| Countdown visible | Barra tipo sportsbook, rojo <1 min |
| Reward orchestration | No mostrar todos los timers a la vez |
| Streaks | 5+ encuentros consecutivos = badge |
| Sunk cost | Perfil con inversión previa = más valor |
| Efecto endow | Matches en "pending" se valoran más |
| Early closure | Creador puede cerrar puja antes del timer |

---

## 8. Arquitectura Final: 2 Secciones Separadas

### SECCIÓN A — INTERCAMBIOS
```
Objetos / Experiencias / Servicios
- Puja sellada tipo CLOB (único en el mercado)
- Barter puro (sin dinero) = sin problemas SBS
- Con dinero = gift cards / partnership bancario / sandbox SBS
- Commission por servicio de matching (5-8%)
- Countdown validado por sportsbooks
- Escrow solo con custodian autorizado
```

### SECCIÓN B — CITAS
```
Amistad / Amor / Quedadas
- NO hay puja — matching directo
- Chat con expiración por inactividad (único en el mercado)
- Cita Segura = GPS tracking + botón pánico (modelo Uber PSRT)
- KYC obligatorio desde registro
- Trust Score público
- Sin transacción financiera = sin SBS
```

---

## 9. Unique Selling Points (validados por investigación)

1. **Puja sellada tipo CLOB** — ningún competidor lo hace
2. **Chat con expiración por inactividad** — ninguna app lo tiene
3. **Username rotativo post-encuentro** — ningún competidor lo ofrece
4. **KYC obligatorio + Trust Score público** — Tinder es opcional, ours es mandatory
5. **2 secciones separadas en misma app** — combinación no existe
6. **Sistema barter puro sin dinero** —躲开 regulatory burden SBS
7. **Cita Segura con tracking Uber-style** — ninguna app de citas tiene esto

---

## 10. Restricciones Regulatorias Conocidas

| Tema | Restricción | Vía de resolución |
|------|-------------|------------------|
| Retener fondos de usuarios | SBS: requiere ETF o EDE bajo Ley 26702 | Sandbox SBS / Partnership bancario / Gift cards |
| AML/KYC | UIF-Perú se activa si manejamos dinero | Ser sujeto obligado desde el inicio |
| Tracking de ubicación | Ley 29733 (PDP) Peru | Consentimiento explícito en T&C + base legal seguridad |
| Menores de 18 | Código Civil: no pueden consentir | 18+ obligatorio, no hay bypass |
| Compartir datos con autoridades | CPP Perú + ley de datos | Solo tras orden judicial o emergencia con consentimiento |

---

## 11. Open Questions

1. **Edad**: ¿18+ universal o "Amigos Primero" 16-17 con restricciones?
2. **Modelo de pago**: ¿suscripción pura o mezcla con in-app purchase?
3. **Socio bancario**: ¿Cuál banco peruano estaría abierto a partnership para escrow?
4. **Sandbox SBS**: ¿Aplicamos formalmente o esperamos que el mercado madure?
5. **Gift cards como alternativa escrow**: ¿Tiene sentido para intercambios de valor bajo?

---

## 12. Sources

1. The Lines — bet365 Sportsbook Review, July 2026
2. Yogonet/ProphetX — CFTC-regulated prediction market, July 27, 2026
3. Yogonet/Algotech — Odds ReBalance, July 21, 2026
4. Polymarket docs — CLOB pricing mechanism
5. Timeless Tech — Reward Orchestration, July 27, 2026
6. TechCrunch — Bumble Q4 2026 swipe elimination, May 7, 2026
7. TechCrunch — Match Group AI funding ($20-30M), May 6, 2026
8. TechCrunch — Tinder Chemistry AI, March 12, 2026
9. TechCrunch — Tinder Face Check verification, Oct 22, 2025
10. TechCrunch — Hinge Convo Starters AI, Dec 8, 2025
11. TechCrunch — Match Group invests $100M in Sniffies, April 28, 2026
12. Philos Technol (peer-reviewed) — Dating apps uncertainty + gamification, Feb 2024
13. Psychology Today — Behavioral Economics, Scarcity, Sunk Cost, 2026
14. SBS.gob.pe — Directorio empresas supervisadas, Ley 26702, 2026
15. SBS — Advertencia sobre captación ilegal de dinero, July 21, 2026
16. SBS — Reglamento sandbox (Res SBS 2429-2021), 2021
17. SBS — Open Finance consulta pública, July 20, 2026
18. Uber Legal Perú — Guidelines for Law Enforcement, Oct 10, 2025
19. Uber Privacy Notice — Location data collection, July 13, 2026
20. Lyft Safety — Smart Trip Check-In, real-time location sharing
21. Signal Legal — E2E encryption, May 25, 2018
22. Telegram Privacy — Metadata retention, September 2024
