package service

import (
	"errors"

	"github.com/fabian/platillo/internal/model"
	"github.com/fabian/platillo/internal/repository"
	"github.com/google/uuid"
)

type PlatoService struct {
	platoRepo     *repository.PlatoRepo
	usuarioRepo   *repository.UsuarioRepo
	comentarioRepo *repository.ComentarioRepo
	claude        *ClaudeService
}

func NewPlatoService(
	pr *repository.PlatoRepo,
	ur *repository.UsuarioRepo,
	cr *repository.ComentarioRepo,
	claude *ClaudeService,
) *PlatoService {
	return &PlatoService{
		platoRepo:     pr,
		usuarioRepo:   ur,
		comentarioRepo: cr,
		claude:        claude,
	}
}

func (s *PlatoService) Create(usuarioID string, input model.CreatePlatoInput) (*model.Plato, error) {
	p := &model.Plato{
		ID:          uuid.NewString(),
		UsuarioID:   usuarioID,
		Nombre:      input.Nombre,
		Descripcion: input.Descripcion,
		FotoURL:     input.FotoURL,
		TiempoMin:   input.TiempoMin,
		Pasos:       input.Pasos,
	}

	if err := s.platoRepo.Create(p); err != nil {
		return nil, err
	}

	// Asociar ingredientes
	if err := s.platoRepo.AsociarIngredientes(p.ID, input.Ingredientes); err != nil {
		return nil, err
	}

	// Auto-tagging con Claude (no bloqueante si falla)
	tags, err := s.claude.AutoTagPlato(p.Nombre, input.Ingredientes, p.Pasos)
	if err == nil && len(tags) > 0 {
		_ = s.platoRepo.AsociarTags(p.ID, tags)
	}

	return s.enriquecer(p)
}

func (s *PlatoService) GetByID(id string) (*model.Plato, error) {
	p, err := s.platoRepo.FindByID(id)
	if err != nil {
		return nil, err
	}
	if p == nil {
		return nil, errors.New("plato no encontrado")
	}
	return s.enriquecer(p)
}

func (s *PlatoService) Feed(page, limit int) ([]model.Plato, error) {
	platos, err := s.platoRepo.ListFeed(page, limit)
	if err != nil {
		return nil, err
	}
	return s.enriquecerLista(platos)
}

func (s *PlatoService) FeedPersonalizado(usuarioID string, page, limit int) ([]model.Plato, error) {
	platos, err := s.platoRepo.ListFeedPersonalizado(usuarioID, page, limit)
	if err != nil {
		return nil, err
	}
	return s.enriquecerLista(platos)
}

func (s *PlatoService) Buscar(params model.BuscarPlatosParams) ([]model.Plato, error) {
	if params.Limit <= 0 || params.Limit > 50 {
		params.Limit = 20
	}
	if params.Page <= 0 {
		params.Page = 1
	}
	platos, err := s.platoRepo.Buscar(params)
	if err != nil {
		return nil, err
	}
	return s.enriquecerLista(platos)
}

func (s *PlatoService) Update(platoID, usuarioID string, input model.UpdatePlatoInput) (*model.Plato, error) {
	p, err := s.platoRepo.FindByID(platoID)
	if err != nil {
		return nil, err
	}
	if p == nil {
		return nil, errors.New("plato no encontrado")
	}
	if p.UsuarioID != usuarioID {
		return nil, errors.New("no autorizado")
	}
	if err := s.platoRepo.Update(platoID, &input); err != nil {
		return nil, err
	}
	return s.GetByID(platoID)
}

func (s *PlatoService) Delete(platoID, usuarioID string) error {
	p, err := s.platoRepo.FindByID(platoID)
	if err != nil {
		return err
	}
	if p == nil {
		return errors.New("plato no encontrado")
	}
	if p.UsuarioID != usuarioID {
		return errors.New("no autorizado")
	}
	return s.platoRepo.Delete(platoID)
}

func (s *PlatoService) ToggleGuardado(usuarioID, platoID string, guardar bool) error {
	if guardar {
		return s.platoRepo.Guardar(usuarioID, platoID)
	}
	return s.platoRepo.QuitarGuardado(usuarioID, platoID)
}

// enriquecer adjunta autor, tags, ingredientes y puntuación a un plato
func (s *PlatoService) enriquecer(p *model.Plato) (*model.Plato, error) {
	autor, err := s.usuarioRepo.FindByID(p.UsuarioID)
	if err == nil && autor != nil {
		p.Autor = &model.UsuarioPublico{
			ID: autor.ID, Nombre: autor.Nombre,
			AvatarURL: autor.AvatarURL, Bio: autor.Bio, CreatedAt: autor.CreatedAt,
		}
	}
	tags, _ := s.platoRepo.GetTags(p.ID)
	p.Tags = tags
	ings, _ := s.platoRepo.GetIngredientes(p.ID)
	p.Ingredientes = ings
	pr, _ := s.comentarioRepo.GetPuntuacionResumen(p.ID)
	p.Puntuacion = pr
	return p, nil
}

func (s *PlatoService) enriquecerLista(platos []model.Plato) ([]model.Plato, error) {
	for i := range platos {
		if _, err := s.enriquecer(&platos[i]); err != nil {
			return nil, err
		}
	}
	return platos, nil
}
