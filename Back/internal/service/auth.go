package service

import (
	"errors"
	"time"

	"github.com/fabian/platillo/internal/config"
	"github.com/fabian/platillo/internal/model"
	"github.com/fabian/platillo/internal/repository"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

type AuthService struct {
	usuarioRepo *repository.UsuarioRepo
}

func NewAuthService(repo *repository.UsuarioRepo) *AuthService {
	return &AuthService{usuarioRepo: repo}
}

func (s *AuthService) Register(input model.RegisterInput) (*model.AuthResponse, error) {
	existente, err := s.usuarioRepo.FindByEmail(input.Email)
	if err != nil {
		return nil, err
	}
	if existente != nil {
		return nil, errors.New("el email ya está registrado")
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(input.Password), 12)
	if err != nil {
		return nil, err
	}

	u := &model.Usuario{
		ID:       uuid.NewString(),
		Nombre:   input.Nombre,
		Email:    input.Email,
		Password: string(hash),
	}

	if err := s.usuarioRepo.Create(u); err != nil {
		return nil, err
	}

	return s.buildAuthResponse(u)
}

func (s *AuthService) Login(input model.LoginInput) (*model.AuthResponse, error) {
	u, err := s.usuarioRepo.FindByEmail(input.Email)
	if err != nil {
		return nil, err
	}
	if u == nil {
		return nil, errors.New("credenciales inválidas")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(u.Password), []byte(input.Password)); err != nil {
		return nil, errors.New("credenciales inválidas")
	}

	return s.buildAuthResponse(u)
}

func (s *AuthService) buildAuthResponse(u *model.Usuario) (*model.AuthResponse, error) {
	accessToken, err := s.generateToken(u.ID, config.App.JWTAccessExpiry)
	if err != nil {
		return nil, err
	}
	refreshToken, err := s.generateToken(u.ID, config.App.JWTRefreshExpiry)
	if err != nil {
		return nil, err
	}

	return &model.AuthResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		Usuario: model.UsuarioPublico{
			ID:        u.ID,
			Nombre:    u.Nombre,
			AvatarURL: u.AvatarURL,
			Bio:       u.Bio,
			CreatedAt: u.CreatedAt,
		},
	}, nil
}

func (s *AuthService) generateToken(usuarioID string, expiry time.Duration) (string, error) {
	claims := jwt.MapClaims{
		"usuario_id": usuarioID,
		"exp":        time.Now().Add(expiry).Unix(),
		"iat":        time.Now().Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(config.App.JWTSecret))
}
