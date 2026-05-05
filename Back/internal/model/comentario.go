package model

import "time"

type Comentario struct {
	ID        string         `json:"id" db:"id"`
	PlatoID   string         `json:"plato_id" db:"plato_id"`
	UsuarioID string         `json:"usuario_id" db:"usuario_id"`
	Texto     string         `json:"texto" db:"texto"`
	CreatedAt time.Time      `json:"created_at" db:"created_at"`
	Autor     *UsuarioPublico `json:"autor,omitempty"`
}

type CreateComentarioInput struct {
	Texto string `json:"texto" validate:"required,min=1,max=1000"`
}

type PuntuarPlatoInput struct {
	Sabor     int `json:"sabor" validate:"required,min=1,max=5"`
	Facilidad int `json:"facilidad" validate:"required,min=1,max=5"`
	Costo     int `json:"costo" validate:"required,min=1,max=5"`
	Tiempo    int `json:"tiempo" validate:"required,min=1,max=5"`
}
