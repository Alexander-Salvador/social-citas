/**
 * Chat Store — conectado a la API real.
 * Carga chats, envía mensajes, marca como leído.
 * SPEC §3: Inactivity timer 8h (servidor marca expired).
 */

import { create } from 'zustand';
import { api, unwrap, ApiClientError } from '../lib/api';
import type { Chat, ChatMessage } from '../lib/types';

interface ChatState {
  chats: Chat[];
  isLoading: boolean;
  error: string | null;
  // Map matchId -> pending message IDs being sent
  sending: Set<string>;

  // Actions
  loadChats: (userId: string) => Promise<void>;
  loadChat: (matchId: string) => Promise<Chat | null>;
  sendMessage: (matchId: string, text: string, fromUserId: string) => Promise<void>;
  markRead: (matchId: string, fromUserId: string) => Promise<void>;
  expireStale: () => string[];
  clearError: () => void;
}

export const useChatStore = create<ChatState>((set, get) => ({
  chats: [],
  isLoading: false,
  error: null,
  sending: new Set(),

  loadChats: async (userId) => {
    set({ isLoading: true, error: null });
    try {
      const data = await unwrap(
        await api.get<{ chats: Chat[]; count: number }>(`/api/v1/chats?userId=${userId}`)
      );
      set({ chats: data.chats, isLoading: false });
    } catch (err) {
      const message = err instanceof ApiClientError ? err.message : 'Network error';
      set({ isLoading: false, error: message });
    }
  },

  loadChat: async (matchId) => {
    try {
      const chat = await unwrap(await api.get<Chat>(`/api/v1/chats/${matchId}`));
      set((s) => ({
        chats: s.chats.some((c) => c.matchId === matchId)
          ? s.chats.map((c) => (c.matchId === matchId ? chat : c))
          : [...s.chats, chat],
      }));
      return chat;
    } catch {
      return null;
    }
  },

  sendMessage: async (matchId, text, fromUserId) => {
    const tempId = `pending_${Date.now()}`;
    set((s) => ({ sending: new Set([...s.sending, tempId]) }));
    try {
      const msg = await unwrap(
        await api.post<ChatMessage>(`/api/v1/chats/${matchId}/messages`, { fromUserId, text })
      );
      set((s) => ({
        chats: s.chats.map((c) =>
          c.matchId === matchId
            ? {
                ...c,
                messages: [...c.messages, msg],
                lastActivityAt: msg.sentAt,
                expired: false,
              }
            : c
        ),
        sending: new Set([...s.sending].filter((id) => id !== tempId)),
      }));
    } catch (err) {
      const message = err instanceof ApiClientError ? err.message : 'Network error';
      set((s) => ({
        sending: new Set([...s.sending].filter((id) => id !== tempId)),
        error: message,
      }));
    }
  },

  markRead: async (matchId, fromUserId) => {
    try {
      await unwrap(
        await api.post(`/api/v1/chats/${matchId}/read`, { fromUserId })
      );
      set((s) => ({
        chats: s.chats.map((c) =>
          c.matchId === matchId
            ? {
                ...c,
                messages: c.messages.map((m) =>
                  m.fromUserId === fromUserId && m.status !== 'read'
                    ? { ...m, status: 'read' as const, readAt: new Date().toISOString() }
                    : m
                ),
              }
            : c
        ),
      }));
    } catch {
      // best-effort
    }
  },

  expireStale: () => {
    const { chats } = get();
    const now = Date.now();
    const expired: string[] = [];
    const updated = chats.map((c) => {
      if (c.expired) return c;
      if (c.expiresAt && new Date(c.expiresAt).getTime() <= now) {
        expired.push(c.matchId);
        return { ...c, expired: true };
      }
      return c;
    });
    if (expired.length > 0) {
      set({ chats: updated });
    }
    return expired;
  },

  clearError: () => set({ error: null }),
}));
