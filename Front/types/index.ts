export interface Usuario {
  id: string;
  nombre: string;
  avatar_url?: string;
  bio?: string;
  created_at: string;
}

export interface PerfilStats extends Usuario {
  total_platos: number;
  total_seguidores: number;
  total_siguiendo: number;
}

export interface Tag {
  id: string;
  nombre: string;
  categoria?: string;
}

export interface Ingrediente {
  id: string;
  nombre: string;
  unidad?: string;
  cantidad?: number;
}

export interface PuntuacionResumen {
  promedio: number;
  total: number;
}

export interface Plato {
  id: string;
  usuario_id: string;
  nombre: string;
  descripcion?: string;
  foto_url?: string;
  tiempo_minutos: number;
  pasos: string;
  created_at: string;
  autor?: Usuario;
  ingredientes?: Ingrediente[];
  tags?: Tag[];
  puntuacion?: PuntuacionResumen;
}

export interface Comentario {
  id: string;
  plato_id: string;
  usuario_id: string;
  texto: string;
  created_at: string;
  autor?: Usuario;
}

export interface AuthResponse {
  access_token: string;
  refresh_token: string;
  usuario: Usuario;
}

export interface BuscarParams {
  q?: string;
  ingredientes?: string[];
  tags?: string[];
  page?: number;
  limit?: number;
}
