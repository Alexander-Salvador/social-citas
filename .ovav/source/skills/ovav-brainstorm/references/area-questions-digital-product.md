# Digital Product — Mandatory Brainstorm Questions

When Dante (Digital Product) enters BRAINSTORM mode, ask these questions ONE BY ONE.

## Q1: Frontend Stack
"¿React + Vite, Next.js, Remix, Astro, Vue, Svelte, otro? ¿SSR/SSG/CSR?"

Why: Stack decisión impacta todo — SEO, performance, DX, deploy. Dante necesita saber si es app pura o contenido + app.

## Q2: Component Library
"¿shadcn/ui, Material UI, Chakra, Ant Design, custom? ¿Necesitas un sistema de diseño interno?"

Why: Reusabilidad y consistencia. Decisión basada en UX Design Q3.

## Q3: State Management
"¿Zustand, Redux Toolkit, Jotai, Recoil, Context API, TanStack Query?"

Why: Depende de complejidad. Dating app = estado complejo (matches, messages, perfil). Chat = estado real-time.

## Q4: Real-time / WebSocket / SSE?
"¿Necesitas features real-time (chat en vivo, notificaciones push, live updates)? ¿WebSocket, SSE, polling?"

Why: Decisión arquitectónica mayor. Impacta backend también.

## Q5: Auth Strategy
"¿Auth con backend propio (JWT/session), Auth0, Clerk, Supabase, NextAuth?"

Why: Auth es transversal a toda la app. Decisión temprano evita rework.
