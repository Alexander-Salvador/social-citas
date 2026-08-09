# DevOps & Infrastructure — Mandatory Brainstorm Questions

When Uriel (DevOps) enters BRAINSTORM mode, ask these questions ONE BY ONE.

## Q1: Deployment Target
"¿Fly.io, AWS, GCP, Azure, Vercel, Railway, Render, on-prem? ¿Multi-region required?"

Why: Deploy target impacta IaC, secret management, networking.

## Q2: CI/CD
"¿GitHub Actions, GitLab CI, CircleCI, Jenkins, Drone? ¿Deploy on push a main o PR preview environments?"

Why: CI/CD strategy impacta velocity del equipo.

## Q3: Observability
"¿Sentry (errors), Datadog/New Relic (APM), Prometheus + Grafana (metrics), CloudWatch, Logtail, OpenTelemetry?"

Why: Sin observability, problemas en producción son ciegos.

## Q4: Secret Management
"¿Vault, AWS Secrets Manager, Doppler, .env files (NO), encrypted git?"

Why: Secrets hygiene es seguridad crítica.

## Q5: Scaling Strategy
"¿Horizontal (more instances), vertical (bigger machine), database read replicas, caching layer (Redis), CDN?"

Why: Scaling decision impacta arquitectura desde día 1.
