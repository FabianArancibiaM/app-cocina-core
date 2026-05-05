import { create } from 'zustand';
import * as SecureStore from 'expo-secure-store';
import { Usuario } from '@/types';
import { authApi } from '@/services/api';

interface AuthState {
  usuario: Usuario | null;
  isLoading: boolean;
  error: string | null;

  login: (email: string, password: string) => Promise<void>;
  register: (nombre: string, email: string, password: string) => Promise<void>;
  logout: () => Promise<void>;
  loadSession: () => Promise<void>;
  clearError: () => void;
}

export const useAuthStore = create<AuthState>((set) => ({
  usuario: null,
  isLoading: false,
  error: null,

  login: async (email, password) => {
    set({ isLoading: true, error: null });
    try {
      const resp = await authApi.login({ email, password });
      await SecureStore.setItemAsync('access_token', resp.access_token);
      await SecureStore.setItemAsync('refresh_token', resp.refresh_token);
      set({ usuario: resp.usuario, isLoading: false });
    } catch (e: any) {
      const msg = e?.response?.data?.error ?? 'Error al iniciar sesión';
      set({ error: msg, isLoading: false });
    }
  },

  register: async (nombre, email, password) => {
    set({ isLoading: true, error: null });
    try {
      const resp = await authApi.register({ nombre, email, password });
      await SecureStore.setItemAsync('access_token', resp.access_token);
      await SecureStore.setItemAsync('refresh_token', resp.refresh_token);
      set({ usuario: resp.usuario, isLoading: false });
    } catch (e: any) {
      const msg = e?.response?.data?.error ?? 'Error al registrarse';
      set({ error: msg, isLoading: false });
    }
  },

  logout: async () => {
    await SecureStore.deleteItemAsync('access_token');
    await SecureStore.deleteItemAsync('refresh_token');
    set({ usuario: null });
  },

  loadSession: async () => {
    const token = await SecureStore.getItemAsync('access_token');
    if (!token) return;
    // Token existe → confiar en él hasta que una request falle con 401
    // En una versión más robusta, decodificar el JWT y verificar exp
  },

  clearError: () => set({ error: null }),
}));
