import { create } from 'zustand'

export interface Candidate {
  id: string
  name: string
  age: number
  bio: string
  avatarSeed: string
}

export interface Match {
  id: string
  name: string
  avatarSeed: string
  lastMessage?: string
  unreadCount: number
}

interface AppStore {
  candidates: Candidate[]
  matches: Match[]
  swipes: Record<string, 'like' | 'nope'>
  currentIndex: number
  setCandidates: (candidates: Candidate[]) => void
  setMatches: (matches: Match[]) => void
  addMatch: (match: Match) => void
  addSwipe: (id: string, direction: 'like' | 'nope') => void
  nextCandidate: () => void
  markMatchRead: (id: string) => void
  updateLastMessage: (id: string, message: string) => void
}

export const useAppStore = create<AppStore>((set) => ({
  candidates: [],
  matches: [],
  swipes: {},
  currentIndex: 0,
  setCandidates: (candidates) => set({ candidates }),
  setMatches: (matches) => set({ matches }),
  addMatch: (match) =>
    set((state) => ({
      matches: [match, ...state.matches.filter((m) => m.id !== match.id)],
    })),
  addSwipe: (id, direction) =>
    set((state) => ({
      swipes: { ...state.swipes, [id]: direction },
    })),
  nextCandidate: () =>
    set((state) => ({ currentIndex: state.currentIndex + 1 })),
  markMatchRead: (id) =>
    set((state) => ({
      matches: state.matches.map((m) =>
        m.id === id ? { ...m, unreadCount: 0 } : m
      ),
    })),
  updateLastMessage: (id, message) =>
    set((state) => ({
      matches: state.matches.map((m) =>
        m.id === id ? { ...m, lastMessage: message } : m
      ),
    })),
}))
