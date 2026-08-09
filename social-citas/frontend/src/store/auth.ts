/**
 * Auth Store — conectado a la API real (Go backend).
 * SPEC §2: KYC obligatorio, dual-mode en la misma cuenta.
 */

import { create } from 'zustand';
import { api, unwrap, ApiClientError } from '../lib/api';
import type { User, UserMode, KYCStep } from '../lib/types';

interface AuthState {
  currentUser: User | null;
  isAuthenticated: boolean;
  isLoading: boolean;
  error: string | null;
  mode: UserMode;

  // KYC flow state
  kycStep: KYCStep;

  // Actions
  register: (email: string, phone: string, aka?: string) => Promise<void>;
  verifyKYC: (data: {
    realName: string;
    realAge: number;
    documentNumber: string;
    documentType: 'DNI' | 'passport' | 'license';
  }) => Promise<void>;
  logout: () => void;
  setMode: (mode: UserMode) => void;
  setKYCStep: (step: KYCStep) => void;
  loadCurrentUser: (userId: string) => Promise<void>;
  clearError: () => void;
}

export const useAuthStore = create<AuthState>((set, get) => ({
  currentUser: null,
  isAuthenticated: false,
  isLoading: false,
  error: null,
  mode: 'normal',
  kycStep: 'welcome',

  register: async (email, phone, aka) => {
    set({ isLoading: true, error: null });
    try {
      const user = await unwrap(
        await api.post<User>('/api/v1/auth/register', { email, phone, aka })
      );
      set({
        currentUser: user,
        isAuthenticated: true,
        isLoading: false,
        kycStep: user.kyc.status === 'verified' ? 'verified' : 'document',
      });
    } catch (err) {
      const message = err instanceof ApiClientError ? err.message : 'Network error';
      set({ isLoading: false, error: message });
      throw err;
    }
  },

  verifyKYC: async (data) => {
    const user = get().currentUser;
    if (!user) {
      set({ error: 'No user to verify' });
      return;
    }
    set({ isLoading: true, error: null, kycStep: 'pending' });
    try {
      const updated = await unwrap(
        await api.post<User>('/api/v1/kyc/verify', { userId: user.id, ...data })
      );
      set({
        currentUser: updated,
        isLoading: false,
        kycStep: 'verified',
      });
    } catch (err) {
      const message = err instanceof ApiClientError ? err.message : 'Network error';
      set({ isLoading: false, error: message, kycStep: 'document' });
      throw err;
    }
  },

  logout: () =>
    set({
      currentUser: null,
      isAuthenticated: false,
      mode: 'normal',
      kycStep: 'welcome',
      error: null,
    }),

  setMode: (mode) => set({ mode }),
  setKYCStep: (kycStep) => set({ kycStep }),
  clearError: () => set({ error: null }),

  loadCurrentUser: async (userId) => {
    set({ isLoading: true });
    try {
      const user = await unwrap(await api.get<User>(`/api/v1/users/${userId}`));
      set({
        currentUser: user,
        isAuthenticated: true,
        isLoading: false,
        kycStep: user.kyc.status === 'verified' ? 'verified' : 'document',
      });
    } catch (err) {
      const message = err instanceof ApiClientError ? err.message : 'Network error';
      set({ isLoading: false, error: message });
    }
  },
}));
