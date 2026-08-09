/**
 * Design System Showcase — Midnight Hibiscus
 * Visual preview of all tokens, components, and tokens.
 * This screen is the first to display when running the app
 * so Braka can see the design language before any feature is built.
 */

import { Button } from '../components/ui/Button';
import { Card } from '../components/ui/Card';
import { Input } from '../components/ui/Input';
import { Badge } from '../components/ui/Badge';
import { Avatar } from '../components/ui/Avatar';

export function DesignSystem() {
  return (
    <div className="min-h-screen bg-bg-base text-text-primary pb-24">
      {/* Header */}
      <header className="px-6 pt-12 pb-6 border-b border-bg-divider">
        <p className="text-xs uppercase tracking-widest text-text-secondary mb-2">
          v1.0 · "Midnight Hibiscus"
        </p>
        <h1 className="font-display text-4xl text-text-primary">
          Social <span className="text-primary italic">Citas</span>
        </h1>
        <p className="text-text-secondary mt-2 text-sm">
          Design System by Virek · Elena UX squad
        </p>
      </header>

      {/* Color Palette */}
      <section className="px-6 py-8">
        <h2 className="text-xs uppercase tracking-widest text-text-secondary mb-4">
          Paleta de Colores
        </h2>
        <div className="grid grid-cols-2 gap-3">
          <ColorSwatch name="Primary" hex="#FF3D7F" className="bg-primary" />
          <ColorSwatch name="Secondary" hex="#F5B5A0" className="bg-secondary" />
          <ColorSwatch name="Accent" hex="#A78BFA" className="bg-accent" />
          <ColorSwatch name="Anon Mode" hex="#8B7CFF" className="bg-mode-anon" />
          <ColorSwatch name="Success" hex="#34D399" className="bg-success" />
          <ColorSwatch name="Trust" hex="#22D3EE" className="bg-trust" />
          <ColorSwatch name="Warning" hex="#FBBF24" className="bg-warning" />
          <ColorSwatch name="Danger" hex="#F43F5E" className="bg-danger" />
        </div>
      </section>

      {/* Background Scale */}
      <section className="px-6 py-4">
        <h2 className="text-xs uppercase tracking-widest text-text-secondary mb-4">
          Backgrounds
        </h2>
        <div className="space-y-2">
          <BgLayer name="Base" hex="#0B0710" className="bg-bg-base border border-bg-divider" />
          <BgLayer name="Surface" hex="#15101C" className="bg-bg-surface" />
          <BgLayer name="Elevated" hex="#1F1828" className="bg-bg-elevated" />
        </div>
      </section>

      {/* Typography */}
      <section className="px-6 py-8">
        <h2 className="text-xs uppercase tracking-widest text-text-secondary mb-4">
          Tipografía
        </h2>
        <Card variant="elevated" className="space-y-4">
          <div>
            <p className="text-xs text-text-muted mb-1">Display · Instrument Serif</p>
            <p className="font-display text-4xl text-text-primary">
              Encuentra a alguien <span className="text-primary italic">real</span>
            </p>
          </div>
          <div>
            <p className="text-xs text-text-muted mb-1">H1 · Inter 700</p>
            <h1 className="text-3xl font-bold text-text-primary">Conexiones auténticas</h1>
          </div>
          <div>
            <p className="text-xs text-text-muted mb-1">H2 · Inter 600</p>
            <h2 className="text-2xl font-semibold text-text-primary">Modo Anónimo</h2>
          </div>
          <div>
            <p className="text-xs text-text-muted mb-1">Body · Inter 400</p>
            <p className="text-base text-text-primary">
              Tu cuenta siempre verificada. Tu identidad, tu decisión.
            </p>
          </div>
          <div>
            <p className="text-xs text-text-muted mb-1">Mono · JetBrains Mono</p>
            <p className="font-mono text-text-warning text-lg">08:00:00</p>
          </div>
        </Card>
      </section>

      {/* Buttons */}
      <section className="px-6 py-4">
        <h2 className="text-xs uppercase tracking-widest text-text-secondary mb-4">
          Buttons
        </h2>
        <div className="space-y-3">
          <div className="flex gap-3">
            <Button variant="primary">Like</Button>
            <Button variant="secondary">Pass</Button>
            <Button variant="ghost">Más tarde</Button>
          </div>
          <div className="flex gap-3">
            <Button variant="primary" size="sm">Sm</Button>
            <Button variant="primary" size="md">Md</Button>
            <Button variant="primary" size="lg">Lg</Button>
          </div>
          <div className="flex gap-3 items-center">
            <Button variant="icon">♡</Button>
            <Button variant="icon">★</Button>
            <Button variant="icon">⚙</Button>
          </div>
        </div>
      </section>

      {/* Cards */}
      <section className="px-6 py-8">
        <h2 className="text-xs uppercase tracking-widest text-text-secondary mb-4">
          Cards
        </h2>
        <div className="space-y-3">
          <Card variant="default">
            <p className="text-text-primary font-semibold">Default Card</p>
            <p className="text-text-secondary text-sm">Surface bg, divider border</p>
          </Card>
          <Card variant="elevated">
            <p className="text-text-primary font-semibold">Elevated Card</p>
            <p className="text-text-secondary text-sm">Elevated bg, large shadow</p>
          </Card>
          <Card variant="glass">
            <p className="text-text-primary font-semibold">Glass Card</p>
            <p className="text-text-secondary text-sm">Backdrop blur premium</p>
          </Card>
          <Card variant="premium">
            <p className="text-secondary font-semibold">+18 Premium Surface</p>
            <p className="text-text-secondary text-sm">Champagne gradient + iris</p>
          </Card>
        </div>
      </section>

      {/* Inputs */}
      <section className="px-6 py-4">
        <h2 className="text-xs uppercase tracking-widest text-text-secondary mb-4">
          Inputs
        </h2>
        <Card variant="elevated" className="space-y-4">
          <Input label="Email" placeholder="tu@email.com" type="email" />
          <Input label="Contraseña" placeholder="••••••••" type="password" />
          <Input
            label="Con error"
            placeholder="DNI"
            defaultValue="12345678"
            error="DNI inválido"
          />
        </Card>
      </section>

      {/* Badges */}
      <section className="px-6 py-8">
        <h2 className="text-xs uppercase tracking-widest text-text-secondary mb-4">
          Badges
        </h2>
        <div className="flex flex-wrap gap-2">
          <Badge kind="verified">✓ Verificado</Badge>
          <Badge kind="trust">KYC</Badge>
          <Badge kind="online">En línea</Badge>
          <Badge kind="premium">★ Premium</Badge>
          <Badge kind="anon">Anónimo</Badge>
          <Badge kind="new">Nuevo</Badge>
        </div>
      </section>

      {/* Avatars */}
      <section className="px-6 py-4">
        <h2 className="text-xs uppercase tracking-widest text-text-secondary mb-4">
          Avatars
        </h2>
        <Card variant="elevated">
          <div className="flex items-center gap-4 flex-wrap">
            <Avatar name="María López" ring="verified" size="lg" />
            <Avatar name="Carlos" size="lg" />
            <Avatar name="Ana" ring="premium" size="lg" />
            <Avatar size="md" />
            <Avatar size="sm" />
          </div>
        </Card>
      </section>

      {/* Chat Timer Preview */}
      <section className="px-6 py-8">
        <h2 className="text-xs uppercase tracking-widest text-text-secondary mb-4">
          Chat con Expiración (Killer Feature)
        </h2>
        <Card variant="elevated" className="space-y-3">
          <div className="flex items-center justify-between">
            <div className="flex items-center gap-3">
              <Avatar name="Sofía" ring="verified" size="md" />
              <div>
                <p className="text-text-primary font-semibold">Sofía</p>
                <p className="text-text-secondary text-xs">Verificada · Trust 87</p>
              </div>
            </div>
            <div className="text-right">
              <p className="text-text-muted text-xs uppercase">Inactivo</p>
              <p className="font-mono text-text-warning text-lg timer-warning">08:00:00</p>
            </div>
          </div>
          <div className="border-t border-bg-divider pt-3">
            <p className="text-text-muted text-xs mb-2">Vista previa de mensajes</p>
            <div className="space-y-2">
              <div className="bg-bg-elevated rounded-md p-3 max-w-[80%]">
                <p className="text-text-primary text-sm">Hola, ¿cómo estás? 😊</p>
              </div>
              <div className="bg-primary rounded-md p-3 max-w-[80%] ml-auto">
                <p className="text-white text-sm">¡Hola! Bien, ¿y tú?</p>
              </div>
            </div>
          </div>
        </Card>
      </section>

      {/* Footer */}
      <footer className="px-6 pt-8 pb-12 text-center text-text-muted text-xs">
        <p>Social Citas · Design System v1.0</p>
        <p className="mt-1">Midnight Hibiscus · Virek × Elena</p>
      </footer>
    </div>
  );
}

// Helpers
function ColorSwatch({ name, hex, className }: { name: string; hex: string; className: string }) {
  return (
    <div className="space-y-1.5">
      <div className={`${className} h-16 rounded-md`} />
      <p className="text-text-primary text-xs font-medium">{name}</p>
      <p className="text-text-muted text-xs font-mono">{hex}</p>
    </div>
  );
}

function BgLayer({ name, hex, className }: { name: string; hex: string; className: string }) {
  return (
    <div className="flex items-center justify-between px-3 py-2 rounded-md">
      <div className="flex items-center gap-3">
        <div className={`${className} w-8 h-8 rounded`} />
        <span className="text-text-primary text-sm">{name}</span>
      </div>
      <span className="text-text-muted text-xs font-mono">{hex}</span>
    </div>
  );
}
