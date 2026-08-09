/**
 * Discovery Store — conectado a la API real.
 * Carga feed de usuarios, registra swipes, detecta matches.
 */

import { create } from 'zustand';
import { api, unwrap, ApiClientError } from '../lib/api';
import type { User, SwipeDirection, Match } from '../lib/types';

interface DiscoveryState {
  feed: User[];
  isLoading: boolean;
  error: string | null;
  swipes: { targetUserId: string; direction: SwipeDirection; at: string }[];
  matches: Match[];

  // Actions
  loadFeed: (userId: string) => Promise<void>;
  swipe: (userId: string, targetUserId: string, direction: SwipeDirection) => Promise<Match | null>;
  loadMatches: (userId: string) => Promise<void>;
  clearError: () => void;
}

interface SwipeResponse {
  swipe: { userId: string; targetUserId: string; direction: SwipeDirection; timestamp: string };
  match?: Match;
  isMatch: boolean;
}

export const useDiscoveryStore = create<DiscoveryState>((set) => ({
  feed: [],
  isLoading: false,
  error: null,
  swipes: [],
  matches: [],

  loadFeed: async (userId) => {
    set({ isLoading: true, error: null });
    try {
      const data = await unwrap(
        await api.get<{ users: User[]; count: number }>(`/api/v1/discovery?userId=${userId}`)
      );
      set({ feed: data.users, isLoading: false });
    } catch (err) {
      const message = err instanceof ApiClientError ? err.message : 'Network error';
      set({ isLoading: false, error: message });
    }
  },

  swipe: async (userId, targetUserId, direction) => {
    set({ error: null });
    try {
      const resp = await unwrap(
        await api.post<SwipeResponse>('/api/v1/swipes', { userId, targetUserId, direction })
      );
      // Optimistically remove from feed
      set((s) => ({
        feed: s.feed.filter((u) => u.id !== targetUserId),
        swipes: [...s.swipes, { targetUserId, direction, at: resp.swipe.timestamp }],
        matches: resp.match ? [...s.matches, resp.match] : s.matches,
      }));
      return resp.match ?? null;
    } catch (err) {
      const message = err instanceof ApiClientError ? err.message : 'Network error';
      set({ error: message });
      return null;
    }
  },

  loadMatches: async (userId) => {
    try {
      const data = await unwrap(
        await api.get<{ matches: Match[]; count: number }>(`/api/v1/matches?userId=${userId}`)
      );
      set({ matches: data.matches });
    } catch (err) {
      const message = err instanceof ApiClientError ? err.message : 'Network error';
      set({ error: message });
    }
  },

  clearError: () => set({ error: null }),
}));
