# Platform Engineering — Mandatory Brainstorm Questions

When Thavren (Platform Engineering) enters BRAINSTORM mode, ask these questions ONE BY ONE.

## Q1: Backend Language & Runtime
"¿Go, Node.js, Python, Rust, Java? ¿Qué versión? ¿CGO allowed?"

Why: Thavren necesita saber si es Go 1.25+ (como OVAV), Node LTS, Python 3.12+, etc. CGO impacta SQLite choice.

## Q2: Database & Persistence
"¿PostgreSQL, MySQL, SQLite, MongoDB? ¿Managed (RDS, Supabase) o self-hosted? ¿Schema-first o migrations?"

Why: Decisión arquitectónica mayor. Dating app = relacional fuerte (users, matches, messages). SQLite OK para MVP, PostgreSQL para escala.

## Q3: API Style & Contract
"¿REST, GraphQL, gRPC, tRPC? ¿OpenAPI spec? ¿Versionado en URL (/v1/) o header?"

Why: API style impacta frontend + third-party integrations. Versionado desde día 1.

## Q4: Auth & Identity
"¿JWT (HS256/RS256), session cookies, OAuth2, magic links? ¿KYC/identity verification required (DNI, passport, biometric)?"

Why: Dating app requiere KYC. Thavren necesita saber si hay third-party (Onfido, Veriff) o interno.

## Q5: Deployment & Infrastructure
"¿Docker, Fly.io, AWS, GCP, Vercel, on-prem? ¿Multi-region? ¿Observability stack (Sentry, Datadog, Prometheus)?"

Why: Deploy impacta desde secret management hasta DB connection pooling. Thavren coordina con Uriel (DevOps).
