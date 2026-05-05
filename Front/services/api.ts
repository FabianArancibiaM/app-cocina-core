import axios from 'axios';
import * as SecureStore from 'expo-secure-store';
import {
  AuthResponse,
  BuscarParams,
  Comentario,
  Ingrediente,
  PerfilStats,
  Plato,
  Tag,
} from '@/types';

const BASE_URL = 'http://192.168.1.2:8080'; // hardcodeado para debug

console.log('[API] BASE_URL:', BASE_URL);

export const http = axios.create({
  baseURL: BASE_URL,
  timeout: 10_000,
  headers: { 'Content-Type': 'application/json' },
});

// Log de cada request para debug
http.interceptors.request.use((config) => {
  console.log(`[API] ${config.method?.toUpperCase()} ${config.baseURL}${config.url}`);
  return config;
});

http.interceptors.response.use(
  (res) => res,
  (err) => {
    console.log('[API] ERROR:', err.message, err.code);
    return Promise.reject(err);
  }
);

// Adjuntar JWT en cada request
http.interceptors.request.use(async (config) => {
  const token = await SecureStore.getItemAsync('access_token');
  if (token) config.headers.Authorization = `Bearer ${token}`;
  return config;
});

// ── Auth ──────────────────────────────────────────────────────────────────────
export const authApi = {
  register: (data: { nombre: string; email: string; password: string }) =>
    http.post<AuthResponse>('/auth/register', data).then((r) => r.data),

  login: (data: { email: string; password: string }) =>
    http.post<AuthResponse>('/auth/login', data).then((r) => r.data),
};

// ── Usuarios ──────────────────────────────────────────────────────────────────
export const usuarioApi = {
  getPerfil: (id: string) =>
    http.get<PerfilStats>(`/usuarios/${id}`).then((r) => r.data),

  updatePerfil: (data: { nombre?: string; bio?: string; avatar_url?: string }) =>
    http.put<PerfilStats>('/usuarios/me', data).then((r) => r.data),

  toggleSeguir: (id: string, seguir: boolean) =>
    http
      .post(`/usuarios/${id}/seguir${seguir ? '' : '?accion=dejar'}`)
      .then((r) => r.data),
};

// ── Platos ────────────────────────────────────────────────────────────────────
export const platoApi = {
  feed: (page = 1, limit = 20) =>
    http.get<Plato[]>('/platos', { params: { page, limit } }).then((r) => r.data),

  feedPersonalizado: (page = 1, limit = 20) =>
    http.get<Plato[]>('/platos/feed', { params: { page, limit } }).then((r) => r.data),

  buscar: (params: BuscarParams) =>
    http.get<Plato[]>('/platos/buscar', { params }).then((r) => r.data),

  getById: (id: string) =>
    http.get<Plato>(`/platos/${id}`).then((r) => r.data),

  create: (data: {
    nombre: string;
    descripcion?: string;
    foto_url?: string;
    tiempo_minutos: number;
    pasos: string;
    ingredientes: string[];
  }) => http.post<Plato>('/platos', data).then((r) => r.data),

  update: (id: string, data: Partial<{ nombre: string; descripcion: string; foto_url: string; pasos: string }>) =>
    http.put<Plato>(`/platos/${id}`, data).then((r) => r.data),

  delete: (id: string) => http.delete(`/platos/${id}`),

  toggleGuardado: (id: string, guardar: boolean) =>
    http
      .post(`/platos/${id}/guardar${guardar ? '' : '?accion=quitar'}`)
      .then((r) => r.data),
};

// ── Comentarios ───────────────────────────────────────────────────────────────
export const comentarioApi = {
  list: (platoId: string) =>
    http.get<Comentario[]>(`/platos/${platoId}/comentarios`).then((r) => r.data),

  create: (platoId: string, texto: string) =>
    http.post<Comentario>(`/platos/${platoId}/comentarios`, { texto }).then((r) => r.data),

  delete: (id: string) => http.delete(`/comentarios/${id}`),

  puntuar: (
    platoId: string,
    data: { sabor: number; facilidad: number; costo: number; tiempo: number }
  ) => http.post(`/platos/${platoId}/puntuar`, data).then((r) => r.data),
};

// ── Ingredientes y Tags ───────────────────────────────────────────────────────
export const catalogoApi = {
  ingredientes: () => http.get<Ingrediente[]>('/ingredientes').then((r) => r.data),
  tags: () => http.get<Tag[]>('/tags').then((r) => r.data),
};
