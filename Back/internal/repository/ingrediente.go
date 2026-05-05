package repository

import (
	"database/sql"

	"github.com/fabian/platillo/internal/model"
)

type IngredienteRepo struct {
	db *sql.DB
}

func NewIngredienteRepo(db *sql.DB) *IngredienteRepo {
	return &IngredienteRepo{db: db}
}

func (r *IngredienteRepo) List() ([]model.Ingrediente, error) {
	rows, err := r.db.Query(`SELECT id, nombre, unidad FROM ingredientes ORDER BY nombre ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var ings []model.Ingrediente
	for rows.Next() {
		var i model.Ingrediente
		if err := rows.Scan(&i.ID, &i.Nombre, &i.Unidad); err != nil {
			return nil, err
		}
		ings = append(ings, i)
	}
	return ings, nil
}

func (r *IngredienteRepo) FindByID(id string) (*model.Ingrediente, error) {
	i := &model.Ingrediente{}
	err := r.db.QueryRow(`SELECT id, nombre, unidad FROM ingredientes WHERE id = $1`, id).
		Scan(&i.ID, &i.Nombre, &i.Unidad)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return i, err
}

func (r *IngredienteRepo) PlatosByIngrediente(ingredienteID string, page, limit int) ([]model.Plato, error) {
	offset := (page - 1) * limit
	rows, err := r.db.Query(`
		SELECT p.id, p.usuario_id, p.nombre, p.descripcion, p.foto_url, p.tiempo_minutos, p.pasos, p.created_at
		FROM platos p
		JOIN plato_ingredientes pi ON pi.plato_id = p.id
		WHERE pi.ingrediente_id = $1
		ORDER BY p.created_at DESC
		LIMIT $2 OFFSET $3`, ingredienteID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var platos []model.Plato
	for rows.Next() {
		var p model.Plato
		if err := rows.Scan(&p.ID, &p.UsuarioID, &p.Nombre, &p.Descripcion, &p.FotoURL, &p.TiempoMin, &p.Pasos, &p.CreatedAt); err != nil {
			return nil, err
		}
		platos = append(platos, p)
	}
	return platos, nil
}

func (r *IngredienteRepo) ListTags() ([]model.Tag, error) {
	rows, err := r.db.Query(`SELECT id, nombre, categoria FROM tags ORDER BY nombre ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var tags []model.Tag
	for rows.Next() {
		var t model.Tag
		if err := rows.Scan(&t.ID, &t.Nombre, &t.Categoria); err != nil {
			return nil, err
		}
		tags = append(tags, t)
	}
	return tags, nil
}
