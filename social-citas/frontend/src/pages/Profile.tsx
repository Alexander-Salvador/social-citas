/**
 * Profile — perfil del usuario + toggle modo dual.
 * SPEC §2: Cuenta verificada, identidad flexible.
 *
 * Layout: Header · avatar card · mode switch · trust breakdown · logout
 */

import { Avatar } from '../components/ui/Avatar';
import { Button } from '../components/ui/Button';
import { Card } from '../components/ui/Card';
import { Badge } from '../components/ui/Badge';
import { useAuthStore } from '../store/auth';
import { useAnonymousStore } from '../store/anonymous';
import { TRUST_DELTAS } from '../lib/types';
import type { Route } from '../App';

export function Profile({
  onNavigate,
}: {
  onNavigate: (r: Route) => void;
}) {
  const user = useAuthStore((s) => s.currentUser);
  const mode = useAuthStore((s) => s.mode);
  const setMode = useAuthStore((s) => s.setMode);
  const logout = useAuthStore((s) => s.logout);
  const { currentAKA, rotateAKA, exitAnonymous } = useAnonymousStore();

  if (!user) {
    return (
      <div className="min-h-screen bg-bg-base flex items-center justify-center p-6 text-text-primary">
        Cargando...
      </div>
    );
  }

  return (
    <div className="min-h-screen bg-bg-base flex flex-col">
      {/* Header */}
      <header className="px-4 pt-12 pb-3 flex items-center justify-between">
        <button
          onClick={() => onNavigate('home')}
          className="w-10 h-10 rounded-full bg-bg-elevated border border-bg-divider flex items-center justify-center text-text-primary active:scale-90"
        >
          ←
        </button>
        <h1 className="text-text-primary font-semibold">Mi perfil</h1>
        <div className="w-10" />
      </header>

      <main className="flex-1 overflow-y-auto px-4 pb-32 space-y-4">
        {/* Avatar Card */}
        <div className="relative">
          <div className="absolute -inset-1 bg-gradient-to-br from-primary/30 to-accent/20 rounded-2xl blur-xl opacity-60" />
          <Card variant="elevated" className="relative text-center py-8">
            <div className="flex justify-center mb-3">
              <Avatar name={user.realName} ring="verified" size="2xl" />
            </div>
            <h2 className="font-display text-2xl text-text-primary">
              {user.realName}
              {user.realAge && (
                <span className="text-text-secondary font-light ml-1">
                  , {user.realAge}
                </span>
              )}
            </h2>
            <p className="text-text-secondary text-sm mt-1">{user.email}</p>
            <div className="flex justify-center gap-2 mt-3">
              {user.kyc.status === 'verified' && (
                <Badge kind="verified">✓ KYC</Badge>
              )}
              <Badge kind="trust">★ {user.trustScore}</Badge>
            </div>
          </Card>
        </div>

        {/* Mode switch */}
        <Card variant="elevated">
          <p className="text-text-muted text-xs uppercase tracking-widest mb-3">
            Modo de identidad
          </p>
          <div className="grid grid-cols-2 gap-2">
            <button
              onClick={() => {
                setMode('normal');
                exitAnonymous();
              }}
              className={`p-4 rounded-xl border text-left transition-all active:scale-95 ${
                mode === 'normal'
                  ? 'bg-primary/15 border-primary'
                  : 'bg-bg-surface border-bg-divider'
              }`}
            >
              <p className="text-3xl mb-2">🌟</p>
              <p
                className={`text-sm font-semibold ${
                  mode === 'normal' ? 'text-primary' : 'text-text-primary'
                }`}
              >
                Normal
              </p>
              <p className="text-text-muted text-xs mt-1 leading-snug">
                Identidad pública, fotos, swipe tradicional
              </p>
            </button>
            <button
              onClick={() => onNavigate('random')}
              className={`p-4 rounded-xl border text-left transition-all active:scale-95 ${
                mode === 'anonymous'
                  ? 'bg-mode-anon/15 border-mode-anon'
                  : 'bg-bg-surface border-bg-divider'
              }`}
            >
              <p className="text-3xl mb-2">🎭</p>
              <p
                className={`text-sm font-semibold ${
                  mode === 'anonymous' ? 'text-mode-anon' : 'text-text-primary'
                }`}
              >
                Anónimo
              </p>
              <p className="text-text-muted text-xs mt-1 leading-snug">
                AKA seudónimo, sin fotos, random
              </p>
            </button>
          </div>

          {mode === 'anonymous' && currentAKA && (
            <div className="mt-3 p-3 rounded-xl bg-mode-anon/10 border border-mode-anon/30 flex items-center justify-between">
              <div className="min-w-0 flex-1">
                <p className="text-text-muted text-xs">Tu AKA actual</p>
                <p className="text-mode-anon font-bold truncate">
                  {currentAKA}
                </p>
              </div>
              <Button
                size="sm"
                onClick={rotateAKA}
                className="shrink-0"
              >
                🔄 Rotar
              </Button>
            </div>
          )}
        </Card>

        {/* Trust Score breakdown */}
        <Card variant="elevated">
          <div className="flex items-center justify-between mb-3">
            <p className="text-text-muted text-xs uppercase tracking-widest">
              Trust Score
            </p>
            <span className="font-mono text-trust font-bold text-lg">
              {user.trustScore}
            </span>
          </div>
          <p className="text-text-secondary text-xs mb-4">
            Tu reputación se construye con el tiempo
          </p>
          <div className="space-y-2.5">
            <TrustRow
              label="KYC verificado"
              value={TRUST_DELTAS.kyc_verified}
              achieved={user.kyc.status === 'verified'}
            />
            <TrustRow
              label="Encuentro completado"
              value={TRUST_DELTAS.date_completed}
              achieved
            />
            <TrustRow
              label="Chat anónimo limpio"
              value={TRUST_DELTAS.anonymous_chat_clean}
              achieved
            />
            <TrustRow
              label="Reportes recibidos"
              value={TRUST_DELTAS.report_received}
              achieved={false}
              isNegative
            />
          </div>
        </Card>

        {/* Premium teaser */}
        <Card variant="premium">
          <div className="flex items-center gap-3 mb-3">
            <span className="text-2xl">★</span>
            <div>
              <p className="text-secondary font-semibold text-sm">
                Premium
              </p>
              <p className="text-text-muted text-xs">
                Juego +18 ilimitado y más
              </p>
            </div>
          </div>
          <Button variant="secondary" size="sm" className="w-full">
            Próximamente
          </Button>
        </Card>

        {/* Logout */}
        <Button variant="ghost" onClick={logout} className="w-full text-danger">
          Cerrar sesión
        </Button>
      </main>
    </div>
  );
}

function TrustRow({
  label,
  value,
  achieved,
  isNegative,
}: {
  label: string;
  value: number;
  achieved: boolean;
  isNegative?: boolean;
}) {
  return (
    <div className="flex items-center justify-between py-1">
      <div className="flex items-center gap-2.5 min-w-0">
        <div
          className={`w-2 h-2 rounded-full shrink-0 ${
            achieved
              ? isNegative
                ? 'bg-danger'
                : 'bg-success'
              : 'bg-bg-divider'
          }`}
        />
        <span className="text-text-primary text-sm truncate">{label}</span>
      </div>
      <span
        className={`font-mono text-xs shrink-0 ${
          isNegative ? 'text-danger' : 'text-text-secondary'
        }`}
      >
        {isNegative ? value : `+${value}`}
      </span>
    </div>
  );
}
