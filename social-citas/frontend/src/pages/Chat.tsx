/**
 * Chat — chat con inactivity timer visible.
 * SPEC §3: "Chat ephemeral por inactividad (8h)".
 * SPEC §6: Killer feature — chat muere si inactividad = 8h.
 *
 * Layout: Header (back + avatar + name + timer) · banners · messages · composer
 */

import { useState, useRef, useEffect } from 'react';
import { Avatar } from '../components/ui/Avatar';
import { Button } from '../components/ui/Button';
import { Card } from '../components/ui/Card';
import { useChatStore } from '../store/chat';
import { useAuthStore } from '../store/auth';
import { useChatTimer } from '../hooks/useChatTimer';
import { DEFAULT_INACTIVITY_HOURS } from '../lib/inactivity';
import type { Route } from '../App';

export function Chat({
  matchId,
  onNavigate,
}: {
  matchId: string;
  onNavigate: (r: Route, matchId?: string) => void;
}) {
  const chat = useChatStore((s) => s.chats.find((c) => c.matchId === matchId));
  const sendMessage = useChatStore((s) => s.sendMessage);
  const markRead = useChatStore((s) => s.markRead);
  const loadChat = useChatStore((s) => s.loadChat);
  const mode = useAuthStore((s) => s.mode);
  const currentUser = useAuthStore((s) => s.currentUser);
  const [text, setText] = useState('');
  const scrollRef = useRef<HTMLDivElement>(null);

  const { expired, warningActive, remaining } = useChatTimer(matchId);

  // Load chat from API if not already in store
  useEffect(() => {
    if (!chat) {
      loadChat(matchId);
    }
  }, [matchId, chat, loadChat]);

  useEffect(() => {
    scrollRef.current?.scrollTo({
      top: scrollRef.current.scrollHeight,
      behavior: 'smooth',
    });
  }, [chat?.messages.length]);

  if (!currentUser) {
    return (
      <div className="min-h-screen bg-bg-base flex items-center justify-center p-6 text-text-primary">
        Cargando usuario...
      </div>
    );
  }

  if (!chat) {
    return (
      <div className="min-h-screen bg-bg-base flex items-center justify-center p-6">
        <Card variant="elevated" className="max-w-sm text-center space-y-4">
          <div className="text-5xl">💬</div>
          <div>
            <h2 className="font-display text-2xl text-text-primary mb-1">
              Cargando chat...
            </h2>
            <p className="text-text-secondary text-sm">
              Obteniendo la conversación.
            </p>
          </div>
        </Card>
      </div>
    );
  }

  const handleSend = () => {
    if (!text.trim() || !currentUser) return;
    sendMessage(matchId, text.trim(), currentUser.id);
    setText('');
  };

  const otherName = mode === 'anonymous' ? 'AKAnónimo' : 'Match';

  return (
    <div className="min-h-screen bg-bg-base flex flex-col">
      {/* Header */}
      <header className="px-3 pt-12 pb-3 border-b border-bg-divider flex items-center gap-3 bg-bg-base/80 backdrop-blur">
        <button
          onClick={() => onNavigate('home')}
          className="w-10 h-10 rounded-full bg-bg-elevated border border-bg-divider flex items-center justify-center text-text-primary active:scale-90"
        >
          ←
        </button>
        <Avatar name={otherName} size="md" ring="verified" />
        <div className="flex-1 min-w-0">
          <p className="text-text-primary font-semibold truncate">
            {otherName}
          </p>
          <p className="text-text-muted text-xs flex items-center gap-1">
            <span className="w-1.5 h-1.5 bg-success rounded-full" />
            {expired ? 'Chat expirado' : 'En línea'}
          </p>
        </div>
        <div className="text-right">
          <p className="text-text-muted text-[9px] uppercase tracking-widest mb-0.5">
            Expira
          </p>
          <p
            className={`font-mono text-sm font-bold ${
              expired
                ? 'text-danger'
                : warningActive
                ? 'text-warning timer-warning'
                : 'text-text-primary'
            }`}
          >
            {remaining}
          </p>
        </div>
      </header>

      {/* Banners */}
      {expired && (
        <div className="bg-danger/15 border-b border-danger/30 px-4 py-3 flex items-center gap-3">
          <span className="text-2xl">⏰</span>
          <div>
            <p className="text-danger text-sm font-semibold">
              Chat expirado por inactividad ({DEFAULT_INACTIVITY_HOURS}h)
            </p>
            <p className="text-text-muted text-xs">
              Envía un mensaje para reactivarlo.
            </p>
          </div>
        </div>
      )}

      {warningActive && !expired && (
        <div className="bg-warning/15 border-b border-warning/30 px-4 py-2 flex items-center gap-2">
          <span className="text-warning">⚠️</span>
          <p className="text-warning text-xs font-medium">
            Menos de 1 hora para expirar. Envía algo para extender.
          </p>
        </div>
      )}

      {/* Messages */}
      <div
        ref={scrollRef}
        className="flex-1 overflow-y-auto p-4 space-y-2"
      >
        {chat.messages.length === 0 && !expired && (
          <div className="text-center py-16 space-y-3">
            <div className="text-5xl">👋</div>
            <p className="text-text-secondary text-sm">
              Aún no hay mensajes. Sé el primero en saludar.
            </p>
          </div>
        )}
        {chat.messages.map((m, i) => {
          const isMine = currentUser ? m.fromUserId === currentUser.id : false;
          const prev = chat.messages[i - 1];
          const showTime =
            !prev ||
            new Date(m.sentAt).getTime() - new Date(prev.sentAt).getTime() > 5 * 60 * 1000;

          return (
            <div key={m.id}>
              {showTime && (
                <div className="text-center my-2">
                  <span className="text-text-muted text-[10px] uppercase tracking-wider">
                    {new Date(m.sentAt).toLocaleTimeString('es-PE', {
                      hour: '2-digit',
                      minute: '2-digit',
                    })}
                  </span>
                </div>
              )}
              <div
                className={`flex ${isMine ? 'justify-end' : 'justify-start'}`}
                onClick={() => !isMine && markRead(matchId, m.id)}
              >
                <div
                  className={`max-w-[75%] rounded-2xl px-4 py-2.5 ${
                    isMine
                      ? 'bg-primary text-white rounded-br-md'
                      : 'bg-bg-elevated text-text-primary rounded-bl-md border border-bg-divider'
                  }`}
                >
                  <p className="text-sm leading-relaxed">{m.text}</p>
                  {isMine && (
                    <p
                      className={`text-[10px] mt-1 ${
                        m.status === 'read' ? 'text-white/80' : 'text-white/60'
                      }`}
                    >
                      {m.status === 'read' ? '✓✓ leído' : '✓ enviado'}
                    </p>
                  )}
                </div>
              </div>
            </div>
          );
        })}
      </div>

      {/* Composer */}
      <div className="p-3 border-t border-bg-divider bg-bg-base safe-bottom">
        <div className="flex gap-2 items-end">
          <div className="flex-1 relative">
            <input
              type="text"
              value={text}
              onChange={(e) => setText(e.target.value)}
              onKeyDown={(e) => e.key === 'Enter' && handleSend()}
              placeholder={expired ? 'Envía un mensaje para reactivar...' : 'Mensaje...'}
              className="w-full h-12 px-4 rounded-2xl bg-bg-surface border border-bg-divider text-text-primary placeholder:text-text-muted focus:outline-none focus:border-primary focus:shadow-[0_0_0_3px_rgba(255,61,127,0.2)] transition-shadow text-sm"
            />
          </div>
          <Button
            onClick={handleSend}
            disabled={!text.trim()}
            size="md"
            className="h-12 w-12 !p-0"
            glow={!!text.trim()}
          >
            ➤
          </Button>
        </div>
      </div>
    </div>
  );
}
