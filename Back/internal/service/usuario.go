package service

import (
	"errors"

	"github.com/fabian/platillo/internal/model"
	"github.com/fabian/platillo/internal/repository"
)

type UsuarioService struct {
	repo *repository.UsuarioRepo
}

func NewUsuarioService(repo *repository.UsuarioRepo) *UsuarioService {
	return &UsuarioService{repo: repo}
}

func (s *UsuarioService) GetPerfil(id string) (*model.PerfilStats, error) {
	u, err := s.repo.FindByID(id)
	if err != nil {
		return nil, err
	}
	if u == nil {
		return nil, errors.New("usuario no encontrado")
	}

	seguidores, _ := s.repo.ContarSeguidores(id)
	siguiendo, _ := s.repo.ContarSiguiendo(id)
	platos, _ := s.repo.ContarPlatos(id)

	return &model.PerfilStats{
		UsuarioPublico: model.UsuarioPublico{
			ID: u.ID, Nombre: u.Nombre,
			AvatarURL: u.AvatarURL, Bio: u.Bio, CreatedAt: u.CreatedAt,
		},
		TotalPlatos:     platos,
		TotalSeguidores: seguidores,
		TotalSiguiendo:  siguiendo,
	}, nil
}

func (s *UsuarioService) UpdatePerfil(id string, input model.UpdatePerfilInput) (*model.PerfilStats, error) {
	if err := s.repo.Update(id, &input); err != nil {
		return nil, err
	}
	return s.GetPerfil(id)
}

func (s *UsuarioService) ToggleSeguir(seguidorID, seguidoID string, seguir bool) error {
	if seguidorID == seguidoID {
		return errors.New("no puedes seguirte a ti mismo")
	}
	destino, err := s.repo.FindByID(seguidoID)
	if err != nil {
		return err
	}
	if destino == nil {
		return errors.New("usuario no encontrado")
	}
	if seguir {
		return s.repo.Seguir(seguidorID, seguidoID)
	}
	return s.repo.Dejar(seguidorID, seguidoID)
}
