/**
 * Onboarding — flujo KYC obligatorio.
 * SPEC §2: KYC = 100% cuentas verificadas. No existen perfiles no verificados.
 *
 * Pasos: welcome → phone → email → document → selfie → pending → verified
 *
 * Layout: Header sticky con back+progress · body centrado · footer sticky con CTA
 */

import { useState } from 'react';
import { Button } from '../components/ui/Button';
import { Input } from '../components/ui/Input';
import { useAuthStore } from '../store/auth';
import { isValidAKA } from '../lib/aka';

type Step = 'welcome' | 'phone' | 'email' | 'document' | 'selfie' | 'pending' | 'verified';

const STEPS: Step[] = ['phone', 'email', 'document', 'selfie'];
const STEP_LABELS: Record<Step, string> = {
  welcome: '',
  phone: 'Verifica tu número',
  email: 'Tu correo',
  document: 'Tu identidad',
  selfie: 'Tu seudónimo',
  pending: '',
  verified: '',
};

export function Onboarding({ onComplete }: { onComplete: () => void }) {
  const [step, setStep] = useState<Step>('welcome');
  const [phone, setPhone] = useState('');
  const [email, setEmail] = useState('');
  const [docNumber, setDocNumber] = useState('');
  const [realName, setRealName] = useState('');
  const [aka, setAka] = useState('');
  const [age, setAge] = useState('');

  const register = useAuthStore((s) => s.register);
  const verifyKYC = useAuthStore((s) => s.verifyKYC);
  const clearError = useAuthStore((s) => s.clearError);
  // Surface error from store in the UI
  useAuthStore((s) => s.error);

  const handleSubmit = async () => {
    clearError();
    try {
      // Step 1: register (if not yet done)
      const state = useAuthStore.getState();
      if (!state.currentUser) {
        await register(email, phone, aka && isValidAKA(aka) ? aka : undefined);
      }
      setStep('pending');
      // Step 2: verify KYC
      await verifyKYC({
        realName,
        realAge: parseInt(age) || 30,
        documentNumber: docNumber,
        documentType: 'DNI',
      });
      setStep('verified');
      setTimeout(onComplete, 1400);
    } catch (err) {
      // Error is stored in authError from store
      setStep('document');
    }
  };

  const goBack = () => {
    const idx = STEPS.indexOf(step);
    if (idx > 0) setStep(STEPS[idx - 1]!);
    else setStep('welcome');
  };

  return (
    <div className="min-h-screen bg-bg-base flex flex-col">
      {/* Top bar */}
      <TopBar
        step={step}
        onBack={goBack}
      />

      {/* Body */}
      <main className="flex-1 flex flex-col px-6 pt-6 pb-32 overflow-y-auto">
        {step === 'welcome' && <WelcomeStep onStart={() => setStep('phone')} />}
        {step === 'phone' && (
          <FormStep title="Verifica tu número" subtitle="Te enviaremos un código SMS para confirmar que eres tú.">
            <Input
              label="Teléfono"
              type="tel"
              placeholder="+51 999 999 999"
              value={phone}
              onChange={(e) => setPhone(e.target.value)}
              autoFocus
            />
            <p className="text-text-muted text-xs">
              Solo lo usamos para verificación. Nunca lo compartimos.
            </p>
          </FormStep>
        )}
        {step === 'email' && (
          <FormStep title="Tu correo" subtitle="Para recuperación de cuenta y notificaciones importantes.">
            <Input
              label="Email"
              type="email"
              placeholder="tu@email.com"
              value={email}
              onChange={(e) => setEmail(e.target.value)}
              autoFocus
            />
          </FormStep>
        )}
        {step === 'document' && (
          <FormStep
            title="Verifica tu identidad"
            subtitle="Todos los perfiles en Social Citas son verificados. Es lo que nos hace diferentes."
          >
            <Input
              label="Nombre completo"
              placeholder="Como aparece en tu DNI"
              value={realName}
              onChange={(e) => setRealName(e.target.value)}
              autoFocus
            />
            <div className="grid grid-cols-3 gap-3">
              <div className="col-span-1">
                <Input
                  label="Edad"
                  type="number"
                  placeholder="18+"
                  value={age}
                  onChange={(e) => setAge(e.target.value.replace(/\D/g, '').slice(0, 2))}
                />
              </div>
              <div className="col-span-2">
                <Input
                  label="DNI"
                  placeholder="12345678"
                  value={docNumber}
                  onChange={(e) => setDocNumber(e.target.value.replace(/\D/g, '').slice(0, 8))}
                  maxLength={8}
                />
              </div>
            </div>
            <div className="flex items-start gap-2 bg-bg-surface border border-bg-divider rounded-lg p-3">
              <span className="text-warning text-base shrink-0">🔒</span>
              <p className="text-text-secondary text-xs leading-relaxed">
                Tus datos están cifrados y nunca se comparten. Verificación con estándar bancario.
              </p>
            </div>
          </FormStep>
        )}
        {step === 'selfie' && (
          <FormStep
            title="Tu seudónimo"
            subtitle="Opcional. Es el nombre que verán cuando uses el Modo Anónimo en Random."
          >
            <Input
              label="AKA (opcional)"
              placeholder="LunaEstelar"
              value={aka}
              onChange={(e) => setAka(e.target.value)}
              error={aka && !isValidAKA(aka) ? '3-20 caracteres, alfanumérico' : undefined}
              autoFocus
            />
            <div className="bg-bg-surface border border-bg-divider rounded-lg p-3 space-y-2">
              <p className="text-text-primary text-sm font-medium">💡 Sugerencias</p>
              <p className="text-text-secondary text-xs leading-relaxed">
                Si lo dejas vacío, te asignamos uno aleatorio. Puedes cambiarlo o rotarlo cuando quieras.
              </p>
            </div>
            <div className="bg-mode-anon/10 border border-mode-anon/30 rounded-lg p-3 space-y-2">
              <p className="text-mode-anon text-sm font-medium">🎭 Modo Anónimo</p>
              <p className="text-text-secondary text-xs leading-relaxed">
                Con un AKA, puedes entrar al modo anónimo y conectar por intención, no por foto.
              </p>
            </div>
          </FormStep>
        )}
        {step === 'pending' && <PendingStep />}
        {step === 'verified' && <VerifiedStep />}
      </main>

      {/* Bottom CTA */}
      <BottomBar
        step={step}
        onContinue={() => {
          if (step === 'phone' && phone) setStep('email');
          if (step === 'email' && email.includes('@')) setStep('document');
          if (step === 'document' && realName && age && docNumber.length === 8) setStep('selfie');
          if (step === 'selfie') handleSubmit();
          if (step === 'welcome') setStep('phone');
        }}
        canContinue={(() => {
          if (step === 'phone') return !!phone;
          if (step === 'email') return email.includes('@');
          if (step === 'document') return !!realName && !!age && docNumber.length === 8;
          if (step === 'selfie') return !aka || isValidAKA(aka);
          return false;
        })()}
      />
    </div>
  );
}

// ============================================================================
// SUB-COMPONENTS
// ============================================================================

function TopBar({ step, onBack }: { step: Step; onBack: () => void }) {
  if (step === 'welcome') {
    return (
      <header className="px-6 pt-12 pb-4 flex items-center justify-between">
        <div className="w-8" />
        <div className="text-text-muted text-xs uppercase tracking-widest">
          Social Citas
        </div>
        <div className="w-8" />
      </header>
    );
  }
  if (step === 'pending' || step === 'verified') {
    return <div className="h-16" />;
  }

  const currentIdx = STEPS.indexOf(step);
  const pct = ((currentIdx + 1) / STEPS.length) * 100;

  return (
    <header className="px-6 pt-12 pb-4 flex items-center gap-4">
      <button
        onClick={onBack}
        className="w-10 h-10 rounded-full bg-bg-elevated border border-bg-divider flex items-center justify-center text-text-primary active:scale-90 transition-transform"
        aria-label="Atrás"
      >
        ←
      </button>
      <div className="flex-1">
        <p className="text-text-muted text-xs uppercase tracking-wider mb-1.5">
          Paso {currentIdx + 1} de {STEPS.length} · {STEP_LABELS[step]}
        </p>
        <div className="h-1 bg-bg-divider rounded-full overflow-hidden">
          <div
            className="h-full bg-primary transition-all duration-500"
            style={{ width: `${pct}%` }}
          />
        </div>
      </div>
    </header>
  );
}

function FormStep({
  title,
  subtitle,
  children,
}: {
  title: string;
  subtitle: string;
  children: React.ReactNode;
}) {
  return (
    <div className="flex-1 flex flex-col gap-6 animate-[fadeIn_300ms_ease-out]">
      <div className="space-y-2">
        <h1 className="font-display text-3xl text-text-primary leading-tight">
          {title}
        </h1>
        <p className="text-text-secondary text-sm leading-relaxed max-w-sm">
          {subtitle}
        </p>
      </div>
      <div className="flex flex-col gap-4">{children}</div>
    </div>
  );
}

function BottomBar({
  step,
  onContinue,
  canContinue,
}: {
  step: Step;
  onContinue: () => void;
  canContinue: boolean;
}) {
  if (step === 'pending' || step === 'verified') return null;

  const label =
    step === 'welcome'
      ? 'Empezar'
      : step === 'selfie'
      ? 'Verificar identidad'
      : 'Continuar';

  return (
    <footer className="fixed bottom-0 inset-x-0 p-6 bg-gradient-to-t from-bg-base via-bg-base to-transparent">
      <div className="max-w-md mx-auto">
        <Button
          onClick={onContinue}
          disabled={!canContinue}
          size="lg"
          className="w-full"
          glow={step === 'selfie' || step === 'welcome'}
        >
          {label}
        </Button>
        {step === 'welcome' && (
          <p className="text-text-muted text-xs text-center mt-3">
            Al continuar aceptas verificar tu identidad
          </p>
        )}
      </div>
    </footer>
  );
}

function WelcomeStep(_props: { onStart: () => void }) {
  return (
    <div className="flex-1 flex flex-col justify-center items-center text-center gap-8 py-8">
      {/* Hero icon */}
      <div className="relative">
        <div className="absolute inset-0 bg-primary/30 blur-3xl rounded-full" />
        <div className="relative w-28 h-28 rounded-full bg-gradient-to-br from-primary to-accent flex items-center justify-center glow-primary">
          <span className="text-5xl">💜</span>
        </div>
      </div>

      {/* Title */}
      <div className="space-y-3 max-w-sm">
        <h1 className="font-display text-5xl text-text-primary leading-none">
          Social <span className="text-primary italic">Citas</span>
        </h1>
        <p className="text-text-secondary text-base leading-relaxed">
          La única app donde tu cuenta es{' '}
          <span className="text-text-primary font-medium">siempre real</span>,
          pero tu identidad puede ser{' '}
          <span className="text-mode-anon font-medium">quien tú quieras</span>.
        </p>
      </div>

      {/* Value props */}
      <div className="w-full max-w-sm space-y-3">
        <ValueProp
          icon="✓"
          color="success"
          title="KYC obligatorio"
          subtitle="Todos los perfiles verificados con DNI"
        />
        <ValueProp
          icon="🎭"
          color="mode-anon"
          title="Modo dual"
          subtitle="Público o seudónimo, tú decides"
        />
        <ValueProp
          icon="🛡"
          color="primary"
          title="Sin perfiles falsos"
          subtitle="Sin bots, sin catfishing, sin sorpresas"
        />
      </div>
    </div>
  );
}

function ValueProp({
  icon,
  color,
  title,
  subtitle,
}: {
  icon: string;
  color: 'success' | 'mode-anon' | 'primary';
  title: string;
  subtitle: string;
}) {
  const colorClass = {
    success: 'bg-success/20 text-success',
    'mode-anon': 'bg-mode-anon/20 text-mode-anon',
    primary: 'bg-primary/20 text-primary',
  }[color];

  return (
    <div className="flex items-center gap-3 bg-bg-surface border border-bg-divider rounded-lg p-3 text-left">
      <div className={`w-10 h-10 rounded-full ${colorClass} flex items-center justify-center text-lg shrink-0`}>
        {icon}
      </div>
      <div className="flex-1 min-w-0">
        <p className="text-text-primary text-sm font-semibold">{title}</p>
        <p className="text-text-muted text-xs">{subtitle}</p>
      </div>
    </div>
  );
}

function PendingStep() {
  return (
    <div className="flex-1 flex flex-col items-center justify-center text-center gap-6">
      <div className="relative">
        <div className="absolute inset-0 bg-primary/20 blur-2xl rounded-full animate-pulse" />
        <div className="relative w-20 h-20 border-4 border-primary/30 border-t-primary rounded-full animate-spin" />
      </div>
      <div className="space-y-2">
        <h1 className="font-display text-3xl text-text-primary">
          Verificando tu identidad
        </h1>
        <p className="text-text-secondary text-sm max-w-xs">
          Estamos validando tu documento. Esto toma unos segundos.
        </p>
      </div>
    </div>
  );
}

function VerifiedStep() {
  return (
    <div className="flex-1 flex flex-col items-center justify-center text-center gap-6 match-pop">
      <div className="relative">
        <div className="absolute inset-0 bg-success/30 blur-3xl rounded-full" />
        <div className="relative w-24 h-24 rounded-full bg-success/20 flex items-center justify-center glow-accent">
          <span className="text-5xl text-success">✓</span>
        </div>
      </div>
      <div className="space-y-2">
        <h1 className="font-display text-4xl text-text-primary">
          ¡Verificado!
        </h1>
        <p className="text-text-secondary text-sm max-w-xs">
          Tu cuenta está activa. Bienvenido a Social Citas.
        </p>
      </div>
      <div className="bg-bg-surface border border-success/30 rounded-lg p-4 flex items-center gap-3 w-full max-w-xs">
        <div className="w-10 h-10 rounded-full bg-success/20 flex items-center justify-center text-success text-xl">
          +
        </div>
        <div>
          <p className="text-success font-semibold">+15 Trust Score</p>
          <p className="text-text-muted text-xs">Verificación DNI completada</p>
        </div>
      </div>
    </div>
  );
}
