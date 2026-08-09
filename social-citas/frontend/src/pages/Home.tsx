/**
 * Home — Feed principal de Swipe.
 * SPEC §6: Modo Normal → Swipe + Blind Swipe + Group Match.
 *
 * Layout: Top header (logo + mode switch + matches) · card carousel · action buttons · bottom nav
 */

import { useState, useEffect } from 'react';
import { Avatar } from '../components/ui/Avatar';
import { Button } from '../components/ui/Button';
import { Badge } from '../components/ui/Badge';
import { useDiscoveryStore } from '../store/discovery';
import { useAuthStore } from '../store/auth';
import type { Route } from '../App';
import { displayName, type User, type SwipeDirection, type Section } from '../lib/types';

const SECTION_LABELS: Record<Section, string> = {
  general: 'General',
  lifestyle: 'Lifestyle',
  lgbtq: 'LGBTQ+',
  sugar: 'Sugar',
  kink: 'Kink',
  fetishes: 'Fetishes',
};

const SECTION_GRADIENTS: Record<Section, string> = {
  general: 'from-primary/40 via-primary/10',
  lifestyle: 'from-secondary/40 via-secondary/10',
  lgbtq: 'from-accent/40 via-accent/10',
  sugar: 'from-warning/40 via-warning/10',
  kink: 'from-danger/40 via-danger/10',
  fetishes: 'from-mode-anon/40 via-mode-anon/10',
};

export function Home({
  onNavigate,
}: {
  onNavigate: (r: Route, matchId?: string) => void;
}) {
  const feed = useDiscoveryStore((s) => s.feed);
  const swipe = useDiscoveryStore((s) => s.swipe);
  const matches = useDiscoveryStore((s) => s.matches);
  const currentUser = useAuthStore((s) => s.currentUser);
  const mode = useAuthStore((s) => s.mode);
  const setMode = useAuthStore((s) => s.setMode);

  const [currentIdx, setCurrentIdx] = useState(0);
  const [swipeDirection, setSwipeDirection] = useState<SwipeDirection | null>(null);
  const [showMatchModal, setShowMatchModal] = useState<{
    name: string;
    matchId: string;
  } | null>(null);

  const current = feed[currentIdx];

  useEffect(() => {
    if (currentIdx >= feed.length && feed.length > 0) {
      setCurrentIdx(0);
    }
  }, [feed.length, currentIdx]);

  const handleSwipe = (direction: SwipeDirection) => {
    if (!current || !currentUser) return;
    setSwipeDirection(direction);
    setTimeout(async () => {
      const match = await swipe(currentUser.id, current.id, direction);
      setCurrentIdx((i) => i + 1);
      setSwipeDirection(null);
      if (match) {
        setShowMatchModal({ name: displayName(current, 'normal'), matchId: match.id });
      }
    }, 250);
  };

  if (!currentUser) {
    return (
      <div className="min-h-screen bg-bg-base flex items-center justify-center p-6 text-text-primary">
        Cargando...
      </div>
    );
  }

  return (
    <div className="min-h-screen bg-bg-base flex flex-col">
      {/* Header */}
      <HomeHeader
        matchesCount={matches.length}
        trustScore={currentUser.trustScore}
        kycVerified={currentUser.kyc.status === 'verified'}
        mode={mode}
        onModeChange={(m) => {
          if (m === 'anonymous') onNavigate('random');
          else setMode('normal');
        }}
      />

      {/* Match counter pill row */}
      <div className="px-4 pt-3 pb-1 flex gap-2 overflow-x-auto no-scrollbar">
        <Badge kind="premium">{matches.length} matches</Badge>
        <Badge kind="trust">Trust {currentUser.trustScore}</Badge>
        {currentUser.kyc.status === 'verified' && <Badge kind="verified">✓ KYC</Badge>}
      </div>

      {/* Card area */}
      <div className="flex-1 px-4 py-4 flex flex-col">
        {!current ? (
          <EmptyFeed
            onReload={() => {
              if (currentUser) useDiscoveryStore.getState().loadFeed(currentUser.id);
              setCurrentIdx(0);
            }}
          />
        ) : (
          <SwipeCard
            user={current}
            swipeDirection={swipeDirection}
            onSwipe={handleSwipe}
          />
        )}
      </div>

      {/* Bottom nav */}
      <BottomNav
        onProfile={() => onNavigate('profile')}
        onChat={() => matches[0] && onNavigate('chat', matches[0].id)}
        onRandom={() => onNavigate('random')}
        hasMatches={matches.length > 0}
      />

      {/* Match modal */}
      {showMatchModal && (
        <div
          className="fixed inset-0 bg-black/90 backdrop-blur-sm flex items-center justify-center p-6 z-50"
          onClick={() => setShowMatchModal(null)}
        >
          <div
            className="bg-bg-elevated border-2 border-primary rounded-2xl p-8 max-w-sm w-full text-center match-pop shadow-2xl glow-primary"
            onClick={(e) => e.stopPropagation()}
          >
            <div className="text-6xl mb-3">💜</div>
            <h2 className="font-display text-4xl text-primary mb-3">
              ¡Es un Match!
            </h2>
            <p className="text-text-primary text-base mb-6">
              Tú y <strong className="text-primary">{showMatchModal.name}</strong> se gustaron.
            </p>
            <div className="flex gap-3">
              <Button
                variant="secondary"
                onClick={() => setShowMatchModal(null)}
                className="flex-1"
              >
                Seguir viendo
              </Button>
              <Button
                onClick={() => {
                  const id = showMatchModal.matchId;
                  setShowMatchModal(null);
                  onNavigate('chat', id);
                }}
                className="flex-1"
                glow
              >
                Chatear
              </Button>
            </div>
          </div>
        </div>
      )}
    </div>
  );
}

// ============================================================================
// HEADER
// ============================================================================

function HomeHeader({
  mode,
  onModeChange,
}: {
  matchesCount: number;
  trustScore: number;
  kycVerified: boolean;
  mode: 'normal' | 'anonymous';
  onModeChange: (m: 'normal' | 'anonymous') => void;
}) {
  return (
    <header className="px-4 pt-12 pb-2 flex items-center justify-between">
      <div className="flex items-center gap-2">
        <div className="w-8 h-8 rounded-full bg-gradient-to-br from-primary to-accent flex items-center justify-center text-white text-sm font-bold">
          S
        </div>
        <h1 className="font-display text-xl text-text-primary">
          Social <span className="text-primary italic">Citas</span>
        </h1>
      </div>

      <div className="flex items-center gap-1 bg-bg-elevated border border-bg-divider rounded-full p-1">
        <button
          onClick={() => onModeChange('normal')}
          className={`px-3 py-1.5 rounded-full text-xs font-semibold transition-colors ${
            mode === 'normal'
              ? 'bg-primary text-white'
              : 'text-text-secondary'
          }`}
        >
          Normal
        </button>
        <button
          onClick={() => onModeChange('anonymous')}
          className={`px-3 py-1.5 rounded-full text-xs font-semibold transition-colors ${
            mode === 'anonymous'
              ? 'bg-mode-anon text-white'
              : 'text-text-secondary'
          }`}
        >
          🎭
        </button>
      </div>
    </header>
  );
}

// ============================================================================
// SWIPE CARD
// ============================================================================

function SwipeCard({
  user,
  swipeDirection,
  onSwipe,
}: {
  user: User;
  swipeDirection: SwipeDirection | null;
  onSwipe: (d: SwipeDirection) => void;
}) {
  const section = user.sections?.[0] ?? 'general';
  const gradient = SECTION_GRADIENTS[section];

  return (
    <div className="flex-1 flex flex-col gap-4">
      {/* Card */}
      <div
        className={`flex-1 swipe-card rounded-3xl overflow-hidden relative bg-bg-surface border border-bg-divider shadow-2xl ${
          swipeDirection === 'left'
            ? '-translate-x-full -rotate-12 opacity-0'
            : swipeDirection === 'right'
            ? 'translate-x-full rotate-12 opacity-0'
            : ''
        }`}
        style={{ transitionDuration: '300ms' }}
      >
        {user.realPhotos?.[0] ? (
          <img
            src={user.realPhotos[0]}
            alt={user.realName ?? ''}
            className="w-full h-full object-cover"
          />
        ) : (
          <div className="w-full h-full flex items-center justify-center bg-bg-elevated">
            <Avatar name={user.realName} size="2xl" />
          </div>
        )}

        {/* Top gradient + section badge */}
        <div className={`absolute inset-x-0 top-0 h-32 bg-gradient-to-b ${gradient} to-transparent`} />
        {user.sections && user.sections.length > 0 && (
          <div className="absolute top-4 left-4 right-4 flex flex-wrap gap-1.5">
            {user.sections.slice(0, 3).map((s) => (
              <span
                key={s}
                className="px-2.5 py-1 rounded-full bg-black/50 backdrop-blur text-white text-[10px] font-semibold uppercase tracking-wider"
              >
                {SECTION_LABELS[s] ?? s}
              </span>
            ))}
          </div>
        )}

        {/* Trust badge top right */}
        <div className="absolute top-4 right-4 bg-trust/90 backdrop-blur rounded-full px-3 py-1 flex items-center gap-1">
          <span className="text-white text-xs font-bold">★ {user.trustScore}</span>
        </div>

        {/* Bottom gradient + info */}
        <div className="absolute inset-x-0 bottom-0 h-56 gradient-fade-bottom" />
        <div className="absolute inset-x-0 bottom-0 p-5 text-left">
          <div className="flex items-end gap-2 mb-1">
            <h2 className="text-3xl font-bold text-white font-display">
              {user.realName}
            </h2>
            <span className="text-2xl text-white/80 font-light">
              {user.realAge}
            </span>
          </div>
          {user.realBio && (
            <p className="text-white/85 text-sm leading-snug line-clamp-2 mb-3">
              {user.realBio}
            </p>
          )}
          {user.sections && user.sections.length > 0 && (
            <div className="flex flex-wrap gap-1.5">
              {user.sections.map((s: Section) => (
                <span
                  key={s}
                  className="px-2 py-0.5 rounded-sm bg-white/15 backdrop-blur text-white/95 text-xs"
                >
                  {SECTION_LABELS[s] ?? s}
                </span>
              ))}
            </div>
          )}
        </div>
      </div>

      {/* Action buttons */}
      <div className="flex justify-around items-center px-4 py-2">
        <ActionButton
          onClick={() => onSwipe('left')}
          color="bg-bg-elevated"
          borderColor="border-bg-divider"
          textColor="text-text-secondary"
          icon="✕"
          size="md"
        />
        <ActionButton
          onClick={() => onSwipe('up')}
          color="bg-mode-anon/20"
          borderColor="border-mode-anon"
          textColor="text-mode-anon"
          icon="🎲"
          size="sm"
        />
        <ActionButton
          onClick={() => onSwipe('right')}
          color="bg-primary"
          borderColor="border-primary"
          textColor="text-white"
          icon="♥"
          size="lg"
          glow
        />
      </div>
    </div>
  );
}

function ActionButton({
  onClick,
  color,
  borderColor,
  textColor,
  icon,
  size,
  glow,
}: {
  onClick: () => void;
  color: string;
  borderColor: string;
  textColor: string;
  icon: string;
  size: 'sm' | 'md' | 'lg';
  glow?: boolean;
}) {
  const sizeClass = {
    sm: 'w-12 h-12 text-lg',
    md: 'w-14 h-14 text-2xl',
    lg: 'w-16 h-16 text-3xl',
  }[size];

  return (
    <button
      onClick={onClick}
      className={`${sizeClass} ${color} ${borderColor} border-2 ${textColor} rounded-full flex items-center justify-center active:scale-90 transition-transform font-bold ${glow ? 'glow-primary' : ''}`}
    >
      {icon}
    </button>
  );
}

// ============================================================================
// EMPTY FEED
// ============================================================================

function EmptyFeed({ onReload }: { onReload: () => void }) {
  return (
    <div className="flex-1 flex flex-col items-center justify-center text-center gap-6 py-12">
      <div className="relative">
        <div className="absolute inset-0 bg-primary/20 blur-3xl rounded-full" />
        <div className="relative text-7xl">🌹</div>
      </div>
      <div className="space-y-2 max-w-xs">
        <h2 className="font-display text-3xl text-text-primary">
          Has visto a todos
        </h2>
        <p className="text-text-secondary text-sm">
          Vuelve más tarde o ajusta tus filtros para ver nuevas personas cerca de ti.
        </p>
      </div>
      <Button onClick={onReload} variant="secondary">
        Recargar feed
      </Button>
    </div>
  );
}

// ============================================================================
// BOTTOM NAV
// ============================================================================

function BottomNav({
  onProfile,
  onChat,
  onRandom,
  hasMatches,
}: {
  onProfile: () => void;
  onChat: () => void;
  onRandom: () => void;
  hasMatches: boolean;
}) {
  return (
    <nav className="px-6 pt-2 pb-6 border-t border-bg-divider bg-bg-base safe-bottom">
      <div className="flex justify-around items-center">
        <NavButton onClick={onProfile} icon="👤" label="Perfil" />
        <NavButton
          onClick={onChat}
          icon="💬"
          label="Chats"
          disabled={!hasMatches}
        />
        <NavButton
          onClick={onRandom}
          icon="🎲"
          label="Random"
          color="text-mode-anon"
        />
      </div>
    </nav>
  );
}

function NavButton({
  onClick,
  icon,
  label,
  disabled,
  color = 'text-text-secondary',
}: {
  onClick: () => void;
  icon: string;
  label: string;
  disabled?: boolean;
  color?: string;
}) {
  return (
    <button
      onClick={onClick}
      disabled={disabled}
      className={`flex flex-col items-center gap-1 px-4 py-2 ${color} disabled:opacity-30 active:scale-90 transition-transform`}
    >
      <span className="text-2xl">{icon}</span>
      <span className="text-[10px] font-semibold uppercase tracking-wider">
        {label}
      </span>
    </button>
  );
}
