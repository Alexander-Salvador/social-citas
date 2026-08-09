import { Link } from 'react-router-dom'
import { motion, useReducedMotion } from 'framer-motion'

/**
 * Social Citas — LandingPage (premium redesign v3)
 * Author: Dante (Digital Product) + Elena (UX design)
 * Spec: plans/social-citas-v2/DESIGN.ux.md
 * CEO feedback (2026-07-30): experiencia interactiva con secciones que
 * educan y convencen (Cómo funciona, Features, Testimonios, Stats,
 * Seguridad, Footer).
 */

type Feature = {
  icon: React.ReactNode
  title: string
  body: string
  accent: 'rose' | 'violet' | 'purple' | 'emerald'
}

type Step = {
  n: string
  title: string
  body: string
}

type Testimonial = {
  quote: string
  name: string
  meta: string
  initialBg: string
}

const accentMap: Record<Feature['accent'], string> = {
  rose: 'from-rose-500 to-rose-600 shadow-rose-500/25 text-rose-400',
  violet: 'from-violet-500 to-violet-600 shadow-violet-500/25 text-violet-400',
  purple: 'from-purple-500 to-violet-500 shadow-purple-500/25 text-purple-400',
  emerald: 'from-emerald-500 to-emerald-600 shadow-emerald-500/25 text-emerald-400',
}

const features: Feature[] = [
  {
    accent: 'rose',
    title: 'Blind dates',
    body: 'Sin swipe infinito. Empezás una conversación antes de ver el perfil.',
    icon: (
      <svg viewBox="0 0 24 24" className="w-6 h-6" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
        <path d="M20.84 4.61a5.5 5.5 0 0 0-7.78 0L12 5.67l-1.06-1.06a5.5 5.5 0 0 0-7.78 7.78l1.06 1.06L12 21.23l7.78-7.78 1.06-1.06a5.5 5.5 0 0 0 0-7.78z"/>
      </svg>
    ),
  },
  {
    accent: 'violet',
    title: 'Sin perfiles expuestos',
    body: 'Tu foto y datos se muestran solo cuando ambos se conectan.',
    icon: (
      <svg viewBox="0 0 24 24" className="w-6 h-6" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
        <rect x="3" y="11" width="18" height="11" rx="2" ry="2"/>
        <path d="M7 11V7a5 5 0 0 1 10 0v4"/>
      </svg>
    ),
  },
  {
    accent: 'purple',
    title: 'Conexiones reales',
    body: 'Modo anónimo disponible. Vos elegís cómo te mostrás.',
    icon: (
      <svg viewBox="0 0 24 24" className="w-6 h-6" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
        <path d="M17 21v-2a4 4 0 0 0-4-4H5a4 4 0 0 0-4 4v2"/>
        <circle cx="9" cy="7" r="4"/>
        <path d="M23 21v-2a4 4 0 0 0-3-3.87"/>
        <path d="M16 3.13a4 4 0 0 1 0 7.75"/>
      </svg>
    ),
  },
  {
    accent: 'emerald',
    title: 'Privacidad LATAM',
    body: 'Chat con expiración automática. Botón de pánico siempre a mano.',
    icon: (
      <svg viewBox="0 0 24 24" className="w-6 h-6" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
        <path d="M12 22s8-4 8-10V5l-8-3-8 3v7c0 6 8 10 8 10z"/>
      </svg>
    ),
  },
]

const steps: Step[] = [
  { n: '01', title: 'Creás tu cuenta', body: 'Email + DNI. Verificación KYC en menos de 2 minutos.' },
  { n: '02', title: 'Hacés match', body: 'Sin perfiles públicos. La conversación empieza primero.' },
  { n: '03', title: 'Conexión real', body: 'Si conectan, recién ahí se ven. Vos controlás qué.' },
]

const testimonials: Testimonial[] = [
  {
    quote: '"Lo mejor es que no hay presión. Hablás primero y decidís después. Cambió todo."',
    name: 'Camila, 28',
    meta: 'Lima · hace 2 semanas',
    initialBg: 'from-rose-500 to-violet-500',
  },
  {
    quote: '"Por fin una app que no me hace sentir producto. Las conversaciones son más reales."',
    name: 'Diego, 32',
    meta: 'Arequipa · hace 1 mes',
    initialBg: 'from-violet-500 to-purple-500',
  },
  {
    quote: '"El modo anónimo me dio la seguridad que necesitaba para arrancar."',
    name: 'Valeria, 25',
    meta: 'Trujillo · hace 3 semanas',
    initialBg: 'from-purple-500 to-rose-500',
  },
]

const stats = [
  { value: '+12K', label: 'usuarios conectados' },
  { value: '8', label: 'ciudades LATAM' },
  { value: '94%', label: 'verificación KYC' },
  { value: '< 24h', label: 'primer match promedio' },
]

const sectionReveal = {
  hidden: { opacity: 0, y: 24 },
  show: { opacity: 1, y: 0 },
}

export default function LandingPage() {
  const prefersReducedMotion = useReducedMotion()

  return (
    <div className="min-h-screen bg-bg-base text-text-primary flex flex-col relative overflow-x-hidden">
      {/* Background orbs */}
      <div className="absolute inset-0 pointer-events-none overflow-hidden" aria-hidden>
        <motion.div
          className="absolute -top-24 -right-24 w-96 h-96 rounded-full opacity-30 blur-3xl"
          style={{ background: 'radial-gradient(circle, #f43f5e 0%, transparent 70%)' }}
          animate={prefersReducedMotion ? undefined : { y: [0, -20, 0] }}
          transition={{ duration: 4, ease: 'easeInOut', repeat: Infinity }}
        />
        <motion.div
          className="absolute top-[40%] -left-24 w-96 h-96 rounded-full opacity-20 blur-3xl"
          style={{ background: 'radial-gradient(circle, #7c3aed 0%, transparent 70%)' }}
          animate={prefersReducedMotion ? undefined : { y: [0, 20, 0] }}
          transition={{ duration: 5, ease: 'easeInOut', repeat: Infinity }}
        />
        <motion.div
          className="absolute top-1/2 left-1/2 -translate-x-1/2 -translate-y-1/2 w-64 h-64 rounded-full opacity-10 blur-3xl"
          style={{ background: 'radial-gradient(circle, #a855f7 0%, transparent 70%)' }}
          animate={prefersReducedMotion ? undefined : { scale: [1, 1.1, 1] }}
          transition={{ duration: 6, ease: 'easeInOut', repeat: Infinity }}
        />
      </div>

      {/* Top nav */}
      <header className="relative z-10 flex items-center justify-between px-4 sm:px-6 h-14">
        <Link to="/" className="flex items-center gap-2">
          <span className="text-rose-500 text-xl" aria-hidden>♥</span>
          <span className="font-black text-text-primary tracking-tight text-lg">Social Citas</span>
        </Link>
        <div className="flex items-center gap-2">
          <Link to="/login" className="text-text-secondary text-sm font-medium hover:text-text-primary transition-colors px-3 py-2">Login</Link>
          <Link to="/register" className="hidden sm:inline-block bg-rose-500 text-white text-sm font-semibold px-4 py-2 rounded-xl hover:bg-rose-600 transition-colors">Registrate</Link>
        </div>
      </header>

      <main className="relative z-10 flex-1">
        {/* Hero */}
        <section className="px-6 pt-12 pb-16 sm:pt-20 sm:pb-24 flex flex-col items-center text-center">
          <motion.div className="max-w-md w-full"
            initial={prefersReducedMotion ? false : 'hidden'} animate="show"
            variants={{ hidden: { opacity: 0, y: 20 }, show: { opacity: 1, y: 0, transition: { duration: 0.4, ease: 'easeOut' } } }}>
            <motion.div className="text-6xl mb-6"
              animate={prefersReducedMotion ? undefined : { scale: [1, 1.15, 1] }}
              transition={{ duration: 2, ease: 'easeInOut', repeat: Infinity }}>
              <span className="bg-gradient-to-br from-rose-500 to-violet-500 bg-clip-text text-transparent">♥</span>
            </motion.div>
            <h1 className="text-6xl font-black tracking-tight mb-3">
              <span className="bg-gradient-to-br from-rose-400 to-violet-400 bg-clip-text text-transparent">SOCIAL CITAS</span>
            </h1>
            <p className="text-2xl font-medium text-transparent bg-clip-text bg-gradient-to-r from-rose-400 to-violet-400 mb-6">¿Cómo着你?</p>
            <p className="text-text-secondary text-base leading-relaxed mb-10">
              Blind dates. Conexiones reales. Sin preconceptos, sin perfiles expuestos. Solo vos y la conexión.
            </p>
            <div className="space-y-3">
              <Link to="/register" className="block w-full bg-gradient-to-r from-rose-500 to-rose-600 text-white font-semibold py-4 rounded-2xl shadow-lg shadow-rose-500/25 hover:shadow-rose-500/40 hover:scale-[1.02] active:scale-[0.98] transition-all text-center">
                Empezá gratis
              </Link>
              <Link to="/login" className="block w-full bg-bg-card text-text-primary font-semibold py-4 rounded-2xl border border-border-subtle hover:border-rose-500/50 hover:scale-[1.02] active:scale-[0.98] transition-all text-center">
                Ya tengo cuenta
              </Link>
              <p className="text-text-muted text-xs pt-2">Sin tarjeta. Verificación con DNI peruano.</p>
            </div>
          </motion.div>
        </section>

        {/* Cómo funciona */}
        <section className="px-6 py-12 sm:py-16" aria-labelledby="how-it-works">
          <motion.div className="max-w-2xl mx-auto"
            initial={prefersReducedMotion ? false : 'hidden'} whileInView="show"
            viewport={{ once: true, amount: 0.4 }}
            variants={{ show: { transition: { staggerChildren: 0.08 } } }}>
            <p className="text-rose-400 text-xs font-semibold uppercase tracking-widest text-center mb-3">Cómo funciona</p>
            <h2 id="how-it-works" className="text-3xl sm:text-4xl font-black text-center mb-10 tracking-tight">Tres pasos. Sin perder tiempo.</h2>
            <ol className="grid gap-4 sm:grid-cols-3">
              {steps.map((step) => (
                <motion.li key={step.n} variants={sectionReveal}
                  transition={{ type: 'spring', stiffness: 300, damping: 30 }}
                  className="bg-bg-card border border-border-subtle rounded-2xl p-5 relative overflow-hidden">
                  <span className="absolute top-3 right-4 text-5xl font-black text-rose-500/10 select-none">{step.n}</span>
                  <div className="relative">
                    <div className="text-rose-400 font-black text-sm mb-2">{step.n}</div>
                    <h3 className="font-bold text-lg mb-1">{step.title}</h3>
                    <p className="text-text-secondary text-sm leading-relaxed">{step.body}</p>
                  </div>
                </motion.li>
              ))}
            </ol>
          </motion.div>
        </section>

        {/* Por qué Social Citas */}
        <section className="px-6 py-12 sm:py-16" aria-labelledby="why-social-citas">
          <motion.div className="max-w-2xl mx-auto"
            initial={prefersReducedMotion ? false : 'hidden'} whileInView="show"
            viewport={{ once: true, amount: 0.3 }}
            variants={{ show: { transition: { staggerChildren: 0.06 } } }}>
            <p className="text-violet-400 text-xs font-semibold uppercase tracking-widest text-center mb-3">Por qué Social Citas</p>
            <h2 id="why-social-citas" className="text-3xl sm:text-4xl font-black text-center mb-10 tracking-tight">Hecho para conexiones, no para scroll infinito.</h2>
            <ul className="grid gap-4 sm:grid-cols-2">
              {features.map((feat) => (
                <motion.li key={feat.title} variants={sectionReveal}
                  transition={{ type: 'spring', stiffness: 300, damping: 30 }}
                  className="bg-bg-card border border-border-subtle rounded-2xl p-5 hover:border-rose-500/30 transition-colors">
                  <div className={`w-10 h-10 rounded-xl flex items-center justify-center mb-3 bg-gradient-to-br shadow-lg ${accentMap[feat.accent]}`} aria-hidden>{feat.icon}</div>
                  <h3 className="font-bold text-base mb-1">{feat.title}</h3>
                  <p className="text-text-secondary text-sm leading-relaxed">{feat.body}</p>
                </motion.li>
              ))}
            </ul>
          </motion.div>
        </section>

        {/* Stats */}
        <section className="px-6 py-8" aria-label="Social proof">
          <div className="max-w-2xl mx-auto bg-gradient-to-br from-rose-500/10 to-violet-500/10 border border-rose-500/20 rounded-3xl px-6 py-8">
            <dl className="grid grid-cols-2 sm:grid-cols-4 gap-6 text-center">
              {stats.map((s) => (
                <div key={s.label}>
                  <dt className="text-2xl sm:text-3xl font-black bg-gradient-to-r from-rose-400 to-violet-400 bg-clip-text text-transparent">{s.value}</dt>
                  <dd className="text-text-secondary text-xs sm:text-sm mt-1 leading-snug">{s.label}</dd>
                </div>
              ))}
            </dl>
          </div>
        </section>

        {/* Testimonios */}
        <section className="px-6 py-12 sm:py-16" aria-labelledby="testimonials">
          <motion.div className="max-w-2xl mx-auto"
            initial={prefersReducedMotion ? false : 'hidden'} whileInView="show"
            viewport={{ once: true, amount: 0.2 }}
            variants={{ show: { transition: { staggerChildren: 0.08 } } }}>
            <p className="text-rose-400 text-xs font-semibold uppercase tracking-widest text-center mb-3">Lo que dicen</p>
            <h2 id="testimonials" className="text-3xl sm:text-4xl font-black text-center mb-10 tracking-tight">Historias reales, perfiles anónimos.</h2>
            <ul className="grid gap-4 sm:grid-cols-3">
              {testimonials.map((t) => (
                <motion.li key={t.name} variants={sectionReveal}
                  transition={{ type: 'spring', stiffness: 300, damping: 30 }}
                  className="bg-bg-card border border-border-subtle rounded-2xl p-5">
                  <svg className="w-6 h-6 text-rose-400 mb-3" viewBox="0 0 24 24" fill="currentColor" aria-hidden><path d="M7 7h3l-3 5h3v5H3v-5l3-5zm10 0h3l-3 5h3v5h-7v-5l3-5z"/></svg>
                  <p className="text-text-primary text-sm leading-relaxed mb-4">{t.quote}</p>
                  <div className="flex items-center gap-3">
                    <div className={`w-9 h-9 rounded-full bg-gradient-to-br ${t.initialBg} flex items-center justify-center text-white font-bold text-sm`} aria-hidden>{t.name.charAt(0)}</div>
                    <div className="text-xs">
                      <div className="font-semibold text-text-primary">{t.name}</div>
                      <div className="text-text-muted">{t.meta}</div>
                    </div>
                  </div>
                </motion.li>
              ))}
            </ul>
          </motion.div>
        </section>

        {/* Seguridad */}
        <section className="px-6 py-12 sm:py-16" aria-labelledby="safety">
          <motion.div className="max-w-2xl mx-auto text-center"
            initial={prefersReducedMotion ? false : 'hidden'} whileInView="show"
            viewport={{ once: true, amount: 0.4 }}
            variants={sectionReveal} transition={{ type: 'spring', stiffness: 300, damping: 30 }}>
            <div className="inline-flex w-14 h-14 rounded-2xl bg-gradient-to-br from-emerald-500 to-emerald-600 items-center justify-center mb-5 shadow-lg shadow-emerald-500/25">
              <svg viewBox="0 0 24 24" className="w-7 h-7 text-white" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round"><path d="M12 22s8-4 8-10V5l-8-3-8 3v7c0 6 8 10 8 10z"/><path d="M9 12l2 2 4-4"/></svg>
            </div>
            <h2 id="safety" className="text-3xl font-black mb-3 tracking-tight">Tus datos están protegidos.</h2>
            <p className="text-text-secondary text-sm sm:text-base max-w-md mx-auto mb-8 leading-relaxed">
              KYC con DNI peruano, chat con expiración automática y botón de pánico siempre visible. Tu seguridad es la base de todo.
            </p>
            <ul className="grid gap-3 sm:grid-cols-3 text-sm">
              <li className="bg-bg-card border border-border-subtle rounded-2xl p-4">
                <span className="text-emerald-400 font-bold block mb-1">KYC DNI</span>
                <span className="text-text-secondary">Verificación real, perfiles falsos afuera.</span>
              </li>
              <li className="bg-bg-card border border-border-subtle rounded-2xl p-4">
                <span className="text-rose-400 font-bold block mb-1">Chat efímero</span>
                <span className="text-text-secondary">Las conversaciones expiran. Vos decidís cuándo.</span>
              </li>
              <li className="bg-bg-card border border-border-subtle rounded-2xl p-4">
                <span className="text-violet-400 font-bold block mb-1">Botón de pánico</span>
                <span className="text-text-secondary">Salida inmediata y bloqueo, siempre a un toque.</span>
              </li>
            </ul>
          </motion.div>
        </section>

        {/* CTA final */}
        <section className="px-6 pb-12">
          <motion.div className="max-w-2xl mx-auto bg-gradient-to-br from-rose-500 to-violet-600 rounded-3xl p-8 text-center shadow-2xl shadow-rose-500/20"
            initial={prefersReducedMotion ? false : 'hidden'} whileInView="show"
            viewport={{ once: true, amount: 0.4 }}
            variants={sectionReveal} transition={{ type: 'spring', stiffness: 300, damping: 30 }}>
            <h2 className="text-2xl sm:text-3xl font-black mb-2">Tu próxima conexión empieza acá.</h2>
            <p className="text-white/80 text-sm sm:text-base mb-6">Registrate en menos de 2 minutos. Sin tarjeta, sin compromiso.</p>
            <Link to="/register" className="inline-block bg-white text-rose-600 font-semibold px-8 py-3 rounded-2xl hover:scale-[1.02] active:scale-[0.98] transition-all">Crear cuenta gratis</Link>
          </motion.div>
        </section>
      </main>

      {/* Footer */}
      <footer className="relative z-10 border-t border-border-subtle bg-bg-base/60 backdrop-blur">
        <div className="max-w-2xl mx-auto px-6 py-8 grid gap-6 sm:grid-cols-3">
          <div className="sm:col-span-1">
            <div className="flex items-center gap-2 mb-2">
              <span className="text-rose-500 text-lg" aria-hidden>♥</span>
              <span className="font-black tracking-tight">Social Citas</span>
            </div>
            <p className="text-text-muted text-xs leading-relaxed">Blind dates. Conexiones reales. Hecho en Lima, para LATAM.</p>
          </div>
          <nav aria-label="Producto" className="text-sm">
            <h4 className="font-semibold mb-2 text-text-primary">Producto</h4>
            <ul className="space-y-1 text-text-secondary">
              <li><a href="#how-it-works" className="hover:text-rose-400 transition-colors">Cómo funciona</a></li>
              <li><a href="#why-social-citas" className="hover:text-rose-400 transition-colors">Por qué nosotros</a></li>
              <li><a href="#safety" className="hover:text-rose-400 transition-colors">Seguridad</a></li>
            </ul>
          </nav>
          <nav aria-label="Legal" className="text-sm">
            <h4 className="font-semibold mb-2 text-text-primary">Legal</h4>
            <ul className="space-y-1 text-text-secondary">
              <li><a href="/terminos" className="hover:text-rose-400 transition-colors">Términos</a></li>
              <li><a href="/privacidad" className="hover:text-rose-400 transition-colors">Privacidad</a></li>
              <li><a href="mailto:hola@socialcitas.app" className="hover:text-rose-400 transition-colors">Contacto</a></li>
              <li><a href="/about" className="hover:text-rose-400 transition-colors">About</a></li>
            </ul>
          </nav>
        </div>
        <div className="border-t border-border-subtle">
          <div className="max-w-2xl mx-auto px-6 py-4 flex flex-col sm:flex-row items-center justify-between gap-2 text-text-muted text-xs">
            <span>© 2026 Social Citas. Todos los derechos reservados.</span>
            <span>Lima, Perú · UTC-5</span>
          </div>
        </div>
      </footer>
    </div>
  )
}
