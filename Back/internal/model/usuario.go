package model

import "time"

type Usuario struct {
	ID        string    `json:"id" db:"id"`
	Nombre    string    `json:"nombre" db:"nombre" validate:"required,min=2,max=80"`
	Email     string    `json:"email" db:"email" validate:"required,email"`
	Password  string    `json:"-" db:"password_hash"`
	AvatarURL string    `json:"avatar_url,omitempty" db:"avatar_url"`
	Bio       string    `json:"bio,omitempty" db:"bio"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}

// UsuarioPublico se usa en respuestas donde no queremos exponer datos sensibles
type UsuarioPublico struct {
	ID        string    `json:"id"`
	Nombre    string    `json:"nombre"`
	AvatarURL string    `json:"avatar_url,omitempty"`
	Bio       string    `json:"bio,omitempty"`
	CreatedAt time.Time `json:"created_at"`
}

type RegisterInput struct {
	Nombre   string `json:"nombre" validate:"required,min=2,max=80"`
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required,min=8,max=72"`
}

type LoginInput struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required"`
}

type UpdatePerfilInput struct {
	Nombre    string `json:"nombre,omitempty" validate:"omitempty,min=2,max=80"`
	Bio       string `json:"bio,omitempty" validate:"omitempty,max=300"`
	AvatarURL string `json:"avatar_url,omitempty" validate:"omitempty,url"`
}

type AuthResponse struct {
	AccessToken  string         `json:"access_token"`
	RefreshToken string         `json:"refresh_token"`
	Usuario      UsuarioPublico `json:"usuario"`
}

type PerfilStats struct {
	UsuarioPublico
	TotalPlatos    int `json:"total_platos"`
	TotalSeguidores int `json:"total_seguidores"`
	TotalSiguiendo  int `json:"total_siguiendo"`
}
