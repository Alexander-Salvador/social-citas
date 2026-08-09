/**
 * Anonymous Store — gestión de AKA y rotación.
 * SPEC §3: AKA rotation automática en random matching.
 */

import { create } from 'zustand';
import { generateAKA } from '../lib/aka';
import type { Intention } from '../lib/types';

interface AnonymousState {
  // AKA actual
  currentAKA: string | null;
  // Intención activa en random
  intention: Intention;
  // Cola de AKAs usados (para no repetir inmediato)
  history: string[];

  // Actions
  enterAnonymous: (customAKA?: string) => void;
  rotateAKA: () => string;
  setIntention: (intention: Intention) => void;
  exitAnonymous: () => void;
}

const MAX_HISTORY = 5;

export const useAnonymousStore = create<AnonymousState>((set, get) => ({
  currentAKA: null,
  intention: 'chat',
  history: [],

  enterAnonymous: (customAKA) => {
    const aka = customAKA || generateAKA();
    set((s) => ({
      currentAKA: aka,
      history: [...s.history, aka].slice(-MAX_HISTORY),
    }));
  },

  rotateAKA: () => {
    const { history } = get();
    let aka = generateAKA();
    // Evitar repetir últimos 5
    let attempts = 0;
    while (history.includes(aka) && attempts < 10) {
      aka = generateAKA();
      attempts++;
    }
    set((s) => ({
      currentAKA: aka,
      history: [...s.history, aka].slice(-MAX_HISTORY),
    }));
    return aka;
  },

  setIntention: (intention) => set({ intention }),

  exitAnonymous: () => set({ currentAKA: null }),
}));
