package handler

import (
	"net/http"

	"github.com/fabian/platillo/internal/middleware"
	"github.com/fabian/platillo/internal/model"
	"github.com/fabian/platillo/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
)

type UsuarioHandler struct {
	svc      *service.UsuarioService
	validate *validator.Validate
}

func NewUsuarioHandler(svc *service.UsuarioService) *UsuarioHandler {
	return &UsuarioHandler{svc: svc, validate: validator.New()}
}

// GET /usuarios/:id
func (h *UsuarioHandler) GetPerfil(c *gin.Context) {
	perfil, err := h.svc.GetPerfil(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, perfil)
}

// PUT /usuarios/me  [auth]
func (h *UsuarioHandler) UpdatePerfil(c *gin.Context) {
	usuarioID, _ := middleware.GetUsuarioID(c)
	var input model.UpdatePerfilInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := h.validate.Struct(input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	perfil, err := h.svc.UpdatePerfil(usuarioID, input)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, perfil)
}

// POST /usuarios/:id/seguir  [auth]
func (h *UsuarioHandler) ToggleSeguir(c *gin.Context) {
	seguidorID, _ := middleware.GetUsuarioID(c)
	seguir := c.Query("accion") != "dejar"
	if err := h.svc.ToggleSeguir(seguidorID, c.Param("id"), seguir); err != nil {
		status := http.StatusBadRequest
		if err.Error() == "usuario no encontrado" {
			status = http.StatusNotFound
		}
		c.JSON(status, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"siguiendo": seguir})
}
