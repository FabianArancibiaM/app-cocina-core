package model

import "time"

type Plato struct {
	ID          string         `json:"id" db:"id"`
	UsuarioID   string         `json:"usuario_id" db:"usuario_id"`
	Nombre      string         `json:"nombre" db:"nombre"`
	Descripcion string         `json:"descripcion,omitempty" db:"descripcion"`
	FotoURL     string         `json:"foto_url,omitempty" db:"foto_url"`
	TiempoMin   int            `json:"tiempo_minutos" db:"tiempo_minutos"`
	Pasos       string         `json:"pasos" db:"pasos"`
	CreatedAt   time.Time      `json:"created_at" db:"created_at"`
	// Campos enriquecidos (JOIN)
	Autor        *UsuarioPublico `json:"autor,omitempty"`
	Ingredientes []Ingrediente   `json:"ingredientes,omitempty"`
	Tags         []Tag           `json:"tags,omitempty"`
	Puntuacion   *PuntuacionResumen `json:"puntuacion,omitempty"`
}

type Ingrediente struct {
	ID       string  `json:"id" db:"id"`
	Nombre   string  `json:"nombre" db:"nombre"`
	Unidad   string  `json:"unidad,omitempty" db:"unidad"`
	Cantidad float64 `json:"cantidad,omitempty" db:"cantidad"`
}

type Tag struct {
	ID        string `json:"id" db:"id"`
	Nombre    string `json:"nombre" db:"nombre"`
	Categoria string `json:"categoria,omitempty" db:"categoria"`
}

type PuntuacionResumen struct {
	Promedio float64 `json:"promedio"`
	Total    int     `json:"total"`
}

type Puntuacion struct {
	ID        string    `json:"id" db:"id"`
	PlatoID   string    `json:"plato_id" db:"plato_id"`
	UsuarioID string    `json:"usuario_id" db:"usuario_id"`
	Sabor     int       `json:"sabor" db:"sabor" validate:"min=1,max=5"`
	Facilidad int       `json:"facilidad" db:"facilidad" validate:"min=1,max=5"`
	Costo     int       `json:"costo" db:"costo" validate:"min=1,max=5"`
	Tiempo    int       `json:"tiempo" db:"tiempo" validate:"min=1,max=5"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}

type CreatePlatoInput struct {
	Nombre        string   `json:"nombre" validate:"required,min=2,max=150"`
	Descripcion   string   `json:"descripcion,omitempty" validate:"omitempty,max=500"`
	FotoURL       string   `json:"foto_url,omitempty" validate:"omitempty,url"`
	TiempoMin     int      `json:"tiempo_minutos" validate:"required,min=1,max=1440"`
	Pasos         string   `json:"pasos" validate:"required,min=10"`
	Ingredientes  []string `json:"ingredientes" validate:"required,min=1"`
}

type UpdatePlatoInput struct {
	Nombre      string   `json:"nombre,omitempty" validate:"omitempty,min=2,max=150"`
	Descripcion string   `json:"descripcion,omitempty" validate:"omitempty,max=500"`
	FotoURL     string   `json:"foto_url,omitempty" validate:"omitempty,url"`
	TiempoMin   int      `json:"tiempo_minutos,omitempty" validate:"omitempty,min=1"`
	Pasos       string   `json:"pasos,omitempty" validate:"omitempty,min=10"`
	Ingredientes []string `json:"ingredientes,omitempty"`
}

type BuscarPlatosParams struct {
	Q           string   `form:"q"`
	Ingredientes []string `form:"ingredientes"`
	Tags        []string `form:"tags"`
	Page        int      `form:"page,default=1"`
	Limit       int      `form:"limit,default=20"`
}
