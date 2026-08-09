/**
 * RandomMatching — Modo Anónimo.
 * SPEC §3: Random matching por intención, sin foto, AKA rotation.
 *
 * Layout: Top bar · AKA card · custom AKA · intention grid · CTA sticky
 */

import { useState, useEffect } from 'react';
import { Button } from '../components/ui/Button';
import { Input } from '../components/ui/Input';
import { Card } from '../components/ui/Card';
import { Badge } from '../components/ui/Badge';
import { useAnonymousStore } from '../store/anonymous';
import { useAuthStore } from '../store/auth';
import { useChatStore } from '../store/chat';
import { generateAKA, isValidAKA } from '../lib/aka';
import type { Intention } from '../lib/types';
import type { Route } from '../App';

const INTENTIONS: { id: Intention; label: string; description: string; emoji: string }[] = [
  { id: 'chat', label: 'Conversar', description: 'Plática casual', emoji: '💬' },
  { id: 'date', label: 'Cita', description: 'Quedar en persona', emoji: '🌹' },
  { id: 'friends', label: 'Amistad', description: 'Conexión real', emoji: '🤝' },
  { id: 'hookup', label: 'Encuentro', description: 'Sin compromiso', emoji: '🔥' },
  { id: 'network', label: 'Networking', description: 'Profesional', emoji: '💼' },
];

export function RandomMatching({
  onNavigate,
}: {
  onNavigate: (r: Route, matchId?: string) => void;
}) {
  const { currentAKA, intention, enterAnonymous, rotateAKA, setIntention, exitAnonymous } =
    useAnonymousStore();
  const setMode = useAuthStore((s) => s.setMode);
  const currentUser = useAuthStore((s) => s.currentUser);
  const [customAKA, setCustomAKA] = useState('');
  const [showCustom, setShowCustom] = useState(false);
  const [searching, setSearching] = useState(false);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    if (!currentAKA) {
      enterAnonymous(generateAKA());
    }
  }, [currentAKA, enterAnonymous]);

  const handleSearch = async () => {
    if (!currentUser) return;
    setSearching(true);
    setError(null);
    try {
      const res = await fetch('/api/v1/anonymous/match', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ userId: currentUser.id, intention }),
      });
      const data = await res.json();
      if (!res.ok) {
        throw new Error(data.message || 'Error al buscar match');
      }
      // Load the chat into the store
      if (data.chat) {
        useChatStore.getState().loadChat(data.matchId);
      }
      setSearching(false);
      onNavigate('chat', data.matchId);
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Error de conexión');
      setSearching(false);
    }
  };

  const handleBack = () => {
    exitAnonymous();
    setMode('normal');
    onNavigate('home');
  };

  return (
    <div className="min-h-screen bg-bg-base flex flex-col">
      {/* Header */}
      <header className="px-4 pt-12 pb-3 flex items-center justify-between">
        <button
          onClick={handleBack}
          className="w-10 h-10 rounded-full bg-bg-elevated border border-bg-divider flex items-center justify-center text-text-primary active:scale-90"
        >
          ←
        </button>
        <Badge kind="anon">🎭 Modo Anónimo</Badge>
        <div className="w-10" />
      </header>

      {/* Subtitle */}
      <div className="px-6 pt-2 pb-4">
        <h1 className="font-display text-2xl text-text-primary leading-tight">
          Conecta por <span className="text-mode-anon italic">intención</span>
        </h1>
        <p className="text-text-secondary text-sm mt-1">
          Sin fotos. Sin likes. Solo lo que buscas.
        </p>
      </div>

      <main className="flex-1 px-4 pb-32 overflow-y-auto">
        {/* AKA Card */}
        <div className="relative">
          <div className="absolute -inset-1 bg-gradient-to-br from-mode-anon/40 to-accent/20 rounded-2xl blur-xl opacity-60" />
          <Card variant="elevated" className="relative border-mode-anon/30">
            <p className="text-text-muted text-xs uppercase tracking-widest mb-2">
              Tu seudónimo
            </p>
            <div className="flex items-center gap-3">
              <div className="flex-1 min-w-0">
                <p className="text-3xl font-bold text-mode-anon font-display truncate">
                  {currentAKA ?? '...'}
                </p>
              </div>
              <button
                onClick={rotateAKA}
                className="w-12 h-12 rounded-full bg-mode-anon/20 border border-mode-anon flex items-center justify-center active:scale-90 text-mode-anon"
                title="Rotar AKA"
              >
                🔄
              </button>
            </div>
            <p className="text-text-muted text-xs mt-3 leading-relaxed">
              Tu identidad real está protegida. Solo se ve tu AKA.
            </p>
          </Card>
        </div>

        {/* Custom AKA */}
        <div className="mt-3">
          {!showCustom ? (
            <button
              onClick={() => setShowCustom(true)}
              className="w-full text-text-secondary text-sm py-2 hover:text-text-primary"
            >
              ¿Quieres un AKA personalizado? →
            </button>
          ) : (
            <div className="bg-bg-surface border border-bg-divider rounded-lg p-3 space-y-2 animate-slideUp">
              <Input
                placeholder="MiAliasFavorito"
                value={customAKA}
                onChange={(e) => setCustomAKA(e.target.value)}
                error={
                  customAKA && !isValidAKA(customAKA)
                    ? '3-20 caracteres, alfanumérico'
                    : undefined
                }
              />
              <div className="flex gap-2">
                <Button
                  size="sm"
                  variant="ghost"
                  onClick={() => {
                    setShowCustom(false);
                    setCustomAKA('');
                  }}
                  className="flex-1"
                >
                  Cancelar
                </Button>
                <Button
                  size="sm"
                  disabled={!isValidAKA(customAKA)}
                  onClick={() => {
                    enterAnonymous(customAKA.trim());
                    setCustomAKA('');
                    setShowCustom(false);
                  }}
                  className="flex-1"
                >
                  Usar este AKA
                </Button>
              </div>
            </div>
          )}
        </div>

        {/* Intention selector */}
        <div className="mt-6">
          <p className="text-text-muted text-xs uppercase tracking-widest mb-3 px-1">
            ¿Qué buscas?
          </p>
          <div className="grid grid-cols-2 gap-2">
            {INTENTIONS.map((i) => {
              const active = intention === i.id;
              return (
                <button
                  key={i.id}
                  onClick={() => setIntention(i.id)}
                  className={`p-4 rounded-xl border text-left transition-all active:scale-95 ${
                    active
                      ? 'bg-mode-anon/15 border-mode-anon'
                      : 'bg-bg-surface border-bg-divider'
                  }`}
                >
                  <div className="text-3xl mb-2">{i.emoji}</div>
                  <p
                    className={`text-sm font-semibold ${
                      active ? 'text-mode-anon' : 'text-text-primary'
                    }`}
                  >
                    {i.label}
                  </p>
                  <p className="text-text-muted text-xs mt-0.5">{i.description}</p>
                </button>
              );
            })}
          </div>
        </div>

        {/* How it works */}
        <div className="mt-6 bg-bg-surface border border-bg-divider rounded-lg p-4 space-y-3">
          <p className="text-text-primary text-sm font-semibold">
            ¿Cómo funciona?
          </p>
          <ol className="space-y-2 text-text-secondary text-xs leading-relaxed">
            <li className="flex gap-2">
              <span className="text-mode-anon font-bold">1.</span>
              <span>Te conectamos con alguien que busca lo mismo</span>
            </li>
            <li className="flex gap-2">
              <span className="text-mode-anon font-bold">2.</span>
              <span>El chat se abre al instante, sin match previo</span>
            </li>
            <li className="flex gap-2">
              <span className="text-mode-anon font-bold">3.</span>
              <span>Si confirman encuentro real, sube tu Trust Score</span>
            </li>
          </ol>
        </div>
      </main>

      {/* Sticky CTA */}
      <footer className="fixed bottom-0 inset-x-0 p-4 bg-gradient-to-t from-bg-base via-bg-base to-transparent safe-bottom">
        <div className="max-w-md mx-auto">
          {searching ? (
            <Card variant="elevated" className="text-center py-5 border-mode-anon/30">
              <div className="w-10 h-10 mx-auto mb-2 border-4 border-mode-anon/30 border-t-mode-anon rounded-full animate-spin" />
              <p className="text-text-primary font-semibold text-sm">
                Buscando alguien con tu intención...
              </p>
            </Card>
          ) : (
            <Button
              onClick={handleSearch}
              size="lg"
              className="w-full"
              glow
            >
              🎲 Buscar match
            </Button>
          )}
          {error && (
            <p className="text-danger text-xs text-center mt-2">{error}</p>
          )}
        </div>
      </footer>
    </div>
  );
}
