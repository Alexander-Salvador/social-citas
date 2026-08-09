/**
 * useChatTimer — combina el countdown visual con la expiración automática.
 * Se monta en un <Chat> y dispara onExpire cuando el tiempo se acaba.
 */

import { useEffect } from 'react';
import { useInactivityCountdown } from './useInactivityCountdown';
import { useChatStore } from '../store/chat';

export function useChatTimer(matchId: string) {
  const chat = useChatStore((s) =>
    s.chats.find((c) => c.matchId === matchId)
  );
  const expireStale = useChatStore((s) => s.expireStale);

  const lastActivity = chat ? new Date(chat.lastActivityAt) : new Date();
  const countdown = useInactivityCountdown(lastActivity);

  // Periódicamente revisa si hay chats que deben expirar
  useEffect(() => {
    const interval = setInterval(() => {
      expireStale();
    }, 30_000); // cada 30s

    return () => clearInterval(interval);
  }, [expireStale]);

  return {
    ...countdown,
    chat,
  };
}
