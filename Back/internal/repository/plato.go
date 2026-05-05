package repository

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/fabian/platillo/internal/model"
)

type PlatoRepo struct {
	db *sql.DB
}

func NewPlatoRepo(db *sql.DB) *PlatoRepo {
	return &PlatoRepo{db: db}
}

func (r *PlatoRepo) Create(p *model.Plato) error {
	query := `
		INSERT INTO platos (id, usuario_id, nombre, descripcion, foto_url, tiempo_minutos, pasos, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, NOW())
		RETURNING created_at`
	return r.db.QueryRow(query,
		p.ID, p.UsuarioID, p.Nombre, p.Descripcion, p.FotoURL, p.TiempoMin, p.Pasos,
	).Scan(&p.CreatedAt)
}

func (r *PlatoRepo) FindByID(id string) (*model.Plato, error) {
	p := &model.Plato{}
	query := `SELECT id, usuario_id, nombre, descripcion, foto_url, tiempo_minutos, pasos, created_at
	          FROM platos WHERE id = $1`
	err := r.db.QueryRow(query, id).Scan(
		&p.ID, &p.UsuarioID, &p.Nombre, &p.Descripcion, &p.FotoURL, &p.TiempoMin, &p.Pasos, &p.CreatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return p, err
}

func (r *PlatoRepo) ListFeed(page, limit int) ([]model.Plato, error) {
	offset := (page - 1) * limit
	query := `
		SELECT p.id, p.usuario_id, p.nombre, p.descripcion, p.foto_url, p.tiempo_minutos, p.pasos, p.created_at
		FROM platos p
		ORDER BY p.created_at DESC
		LIMIT $1 OFFSET $2`
	return r.scanPlatos(query, limit, offset)
}

func (r *PlatoRepo) ListFeedPersonalizado(usuarioID string, page, limit int) ([]model.Plato, error) {
	offset := (page - 1) * limit
	query := `
		SELECT p.id, p.usuario_id, p.nombre, p.descripcion, p.foto_url, p.tiempo_minutos, p.pasos, p.created_at
		FROM platos p
		WHERE p.usuario_id IN (
			SELECT seguido_id FROM seguimientos WHERE seguidor_id = $1
		)
		ORDER BY p.created_at DESC
		LIMIT $2 OFFSET $3`
	return r.scanPlatos(query, usuarioID, limit, offset)
}

// Buscar soporta búsqueda por nombre, tags e ingredientes
func (r *PlatoRepo) Buscar(params model.BuscarPlatosParams) ([]model.Plato, error) {
	conds := []string{"1=1"}
	args := []interface{}{}
	i := 1

	if params.Q != "" {
		conds = append(conds, fmt.Sprintf("p.nombre ILIKE $%d", i))
		args = append(args, "%"+params.Q+"%")
		i++
	}
	if len(params.Tags) > 0 {
		placeholders := make([]string, len(params.Tags))
		for j, t := range params.Tags {
			placeholders[j] = fmt.Sprintf("$%d", i)
			args = append(args, t)
			i++
		}
		conds = append(conds, fmt.Sprintf(`
			p.id IN (
				SELECT pt.plato_id FROM plato_tags pt
				JOIN tags t ON t.id = pt.tag_id
				WHERE t.nombre IN (%s)
			)`, strings.Join(placeholders, ",")))
	}
	if len(params.Ingredientes) > 0 {
		placeholders := make([]string, len(params.Ingredientes))
		for j, ing := range params.Ingredientes {
			placeholders[j] = fmt.Sprintf("$%d", i)
			args = append(args, ing)
			i++
		}
		conds = append(conds, fmt.Sprintf(`
			p.id IN (
				SELECT pi.plato_id FROM plato_ingredientes pi
				JOIN ingredientes ing ON ing.id = pi.ingrediente_id
				WHERE ing.nombre IN (%s)
			)`, strings.Join(placeholders, ",")))
	}

	offset := (params.Page - 1) * params.Limit
	args = append(args, params.Limit, offset)

	query := fmt.Sprintf(`
		SELECT p.id, p.usuario_id, p.nombre, p.descripcion, p.foto_url, p.tiempo_minutos, p.pasos, p.created_at
		FROM platos p
		WHERE %s
		ORDER BY p.created_at DESC
		LIMIT $%d OFFSET $%d`, strings.Join(conds, " AND "), i, i+1)

	return r.scanPlatos(query, args...)
}

func (r *PlatoRepo) Update(id string, input *model.UpdatePlatoInput) error {
	query := `UPDATE platos SET
		nombre = COALESCE(NULLIF($1,''), nombre),
		descripcion = COALESCE(NULLIF($2,''), descripcion),
		foto_url = COALESCE(NULLIF($3,''), foto_url),
		pasos = COALESCE(NULLIF($4,''), pasos)
		WHERE id = $5`
	_, err := r.db.Exec(query, input.Nombre, input.Descripcion, input.FotoURL, input.Pasos, id)
	return err
}

func (r *PlatoRepo) Delete(id string) error {
	_, err := r.db.Exec(`DELETE FROM platos WHERE id = $1`, id)
	return err
}

func (r *PlatoRepo) Guardar(usuarioID, platoID string) error {
	_, err := r.db.Exec(`INSERT INTO guardados (usuario_id, plato_id, created_at) VALUES ($1, $2, NOW()) ON CONFLICT DO NOTHING`,
		usuarioID, platoID)
	return err
}

func (r *PlatoRepo) QuitarGuardado(usuarioID, platoID string) error {
	_, err := r.db.Exec(`DELETE FROM guardados WHERE usuario_id = $1 AND plato_id = $2`, usuarioID, platoID)
	return err
}

func (r *PlatoRepo) AsociarIngredientes(platoID string, nombres []string) error {
	for _, nombre := range nombres {
		var ingID string
		err := r.db.QueryRow(`
			INSERT INTO ingredientes (id, nombre) VALUES (gen_random_uuid(), $1)
			ON CONFLICT (nombre) DO UPDATE SET nombre = EXCLUDED.nombre
			RETURNING id`, nombre).Scan(&ingID)
		if err != nil {
			return err
		}
		_, err = r.db.Exec(`
			INSERT INTO plato_ingredientes (plato_id, ingrediente_id, cantidad)
			VALUES ($1, $2, 0) ON CONFLICT DO NOTHING`, platoID, ingID)
		if err != nil {
			return err
		}
	}
	return nil
}

func (r *PlatoRepo) AsociarTags(platoID string, nombres []string) error {
	for _, nombre := range nombres {
		var tagID string
		err := r.db.QueryRow(`
			INSERT INTO tags (id, nombre) VALUES (gen_random_uuid(), $1)
			ON CONFLICT (nombre) DO UPDATE SET nombre = EXCLUDED.nombre
			RETURNING id`, nombre).Scan(&tagID)
		if err != nil {
			return err
		}
		_, err = r.db.Exec(`
			INSERT INTO plato_tags (plato_id, tag_id) VALUES ($1, $2) ON CONFLICT DO NOTHING`,
			platoID, tagID)
		if err != nil {
			return err
		}
	}
	return nil
}

func (r *PlatoRepo) GetTags(platoID string) ([]model.Tag, error) {
	rows, err := r.db.Query(`
		SELECT t.id, t.nombre, t.categoria FROM tags t
		JOIN plato_tags pt ON pt.tag_id = t.id
		WHERE pt.plato_id = $1`, platoID)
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

func (r *PlatoRepo) GetIngredientes(platoID string) ([]model.Ingrediente, error) {
	rows, err := r.db.Query(`
		SELECT i.id, i.nombre, i.unidad, pi.cantidad FROM ingredientes i
		JOIN plato_ingredientes pi ON pi.ingrediente_id = i.id
		WHERE pi.plato_id = $1`, platoID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var ings []model.Ingrediente
	for rows.Next() {
		var ing model.Ingrediente
		if err := rows.Scan(&ing.ID, &ing.Nombre, &ing.Unidad, &ing.Cantidad); err != nil {
			return nil, err
		}
		ings = append(ings, ing)
	}
	return ings, nil
}

func (r *PlatoRepo) scanPlatos(query string, args ...interface{}) ([]model.Plato, error) {
	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var platos []model.Plato
	for rows.Next() {
		var p model.Plato
		if err := rows.Scan(
			&p.ID, &p.UsuarioID, &p.Nombre, &p.Descripcion, &p.FotoURL, &p.TiempoMin, &p.Pasos, &p.CreatedAt,
		); err != nil {
			return nil, err
		}
		platos = append(platos, p)
	}
	return platos, nil
}
