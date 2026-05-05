package repository

import (
	"database/sql"
	"errors"

	"github.com/fabian/platillo/internal/model"
)

type ComentarioRepo struct {
	db *sql.DB
}

func NewComentarioRepo(db *sql.DB) *ComentarioRepo {
	return &ComentarioRepo{db: db}
}

func (r *ComentarioRepo) Create(c *model.Comentario) error {
	query := `
		INSERT INTO comentarios (id, plato_id, usuario_id, texto, created_at)
		VALUES ($1, $2, $3, $4, NOW())
		RETURNING created_at`
	return r.db.QueryRow(query, c.ID, c.PlatoID, c.UsuarioID, c.Texto).Scan(&c.CreatedAt)
}

func (r *ComentarioRepo) FindByID(id string) (*model.Comentario, error) {
	c := &model.Comentario{}
	err := r.db.QueryRow(`SELECT id, plato_id, usuario_id, texto, created_at FROM comentarios WHERE id = $1`, id).
		Scan(&c.ID, &c.PlatoID, &c.UsuarioID, &c.Texto, &c.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return c, err
}

func (r *ComentarioRepo) ListByPlato(platoID string) ([]model.Comentario, error) {
	rows, err := r.db.Query(`
		SELECT id, plato_id, usuario_id, texto, created_at FROM comentarios
		WHERE plato_id = $1 ORDER BY created_at DESC`, platoID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	cs := []model.Comentario{} // inicializado → serializa como [] y no null
	for rows.Next() {
		var c model.Comentario
		if err := rows.Scan(&c.ID, &c.PlatoID, &c.UsuarioID, &c.Texto, &c.CreatedAt); err != nil {
			return nil, err
		}
		cs = append(cs, c)
	}
	return cs, nil
}

func (r *ComentarioRepo) Delete(id string) error {
	_, err := r.db.Exec(`DELETE FROM comentarios WHERE id = $1`, id)
	return err
}

func (r *ComentarioRepo) Puntuar(p *model.Puntuacion) error {
	query := `
		INSERT INTO puntuaciones (id, plato_id, usuario_id, sabor, facilidad, costo, tiempo, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, NOW())
		ON CONFLICT (plato_id, usuario_id) DO UPDATE
		SET sabor=$4, facilidad=$5, costo=$6, tiempo=$7`
	_, err := r.db.Exec(query, p.ID, p.PlatoID, p.UsuarioID, p.Sabor, p.Facilidad, p.Costo, p.Tiempo)
	return err
}

func (r *ComentarioRepo) GetPuntuacionResumen(platoID string) (*model.PuntuacionResumen, error) {
	pr := &model.PuntuacionResumen{}
	err := r.db.QueryRow(`
		SELECT COALESCE(AVG((sabor+facilidad+costo+tiempo)/4.0), 0), COUNT(*)
		FROM puntuaciones WHERE plato_id = $1`, platoID).
		Scan(&pr.Promedio, &pr.Total)
	return pr, err
}
