package repository

import (
	"database/sql"
	"errors"

	"github.com/fabian/platillo/internal/model"
)

type UsuarioRepo struct {
	db *sql.DB
}

func NewUsuarioRepo(db *sql.DB) *UsuarioRepo {
	return &UsuarioRepo{db: db}
}

func (r *UsuarioRepo) Create(u *model.Usuario) error {
	query := `
		INSERT INTO usuarios (id, nombre, email, password_hash, avatar_url, bio, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, NOW())
		RETURNING created_at`
	return r.db.QueryRow(query,
		u.ID, u.Nombre, u.Email, u.Password, u.AvatarURL, u.Bio,
	).Scan(&u.CreatedAt)
}

func (r *UsuarioRepo) FindByEmail(email string) (*model.Usuario, error) {
	u := &model.Usuario{}
	query := `SELECT id, nombre, email, password_hash, avatar_url, bio, created_at
	          FROM usuarios WHERE email = $1`
	err := r.db.QueryRow(query, email).Scan(
		&u.ID, &u.Nombre, &u.Email, &u.Password, &u.AvatarURL, &u.Bio, &u.CreatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return u, err
}

func (r *UsuarioRepo) FindByID(id string) (*model.Usuario, error) {
	u := &model.Usuario{}
	query := `SELECT id, nombre, email, avatar_url, bio, created_at
	          FROM usuarios WHERE id = $1`
	err := r.db.QueryRow(query, id).Scan(
		&u.ID, &u.Nombre, &u.Email, &u.AvatarURL, &u.Bio, &u.CreatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return u, err
}

func (r *UsuarioRepo) Update(id string, input *model.UpdatePerfilInput) error {
	query := `UPDATE usuarios SET nombre = COALESCE(NULLIF($1,''), nombre),
	          bio = COALESCE(NULLIF($2,''), bio),
	          avatar_url = COALESCE(NULLIF($3,''), avatar_url)
	          WHERE id = $4`
	_, err := r.db.Exec(query, input.Nombre, input.Bio, input.AvatarURL, id)
	return err
}

func (r *UsuarioRepo) Seguir(seguidorID, seguidoID string) error {
	query := `INSERT INTO seguimientos (seguidor_id, seguido_id, created_at)
	          VALUES ($1, $2, NOW()) ON CONFLICT DO NOTHING`
	_, err := r.db.Exec(query, seguidorID, seguidoID)
	return err
}

func (r *UsuarioRepo) Dejar(seguidorID, seguidoID string) error {
	query := `DELETE FROM seguimientos WHERE seguidor_id = $1 AND seguido_id = $2`
	_, err := r.db.Exec(query, seguidorID, seguidoID)
	return err
}

func (r *UsuarioRepo) ContarSeguidores(usuarioID string) (int, error) {
	var n int
	err := r.db.QueryRow(`SELECT COUNT(*) FROM seguimientos WHERE seguido_id = $1`, usuarioID).Scan(&n)
	return n, err
}

func (r *UsuarioRepo) ContarSiguiendo(usuarioID string) (int, error) {
	var n int
	err := r.db.QueryRow(`SELECT COUNT(*) FROM seguimientos WHERE seguidor_id = $1`, usuarioID).Scan(&n)
	return n, err
}

func (r *UsuarioRepo) ContarPlatos(usuarioID string) (int, error) {
	var n int
	err := r.db.QueryRow(`SELECT COUNT(*) FROM platos WHERE usuario_id = $1`, usuarioID).Scan(&n)
	return n, err
}
