package handler

import (
	"net/http"

	"github.com/fabian/platillo/internal/middleware"
	"github.com/fabian/platillo/internal/model"
	"github.com/fabian/platillo/internal/repository"
	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"
	"github.com/microcosm-cc/bluemonday"
)

type ComentarioHandler struct {
	repo     *repository.ComentarioRepo
	validate *validator.Validate
	sanitize *bluemonday.Policy
}

func NewComentarioHandler(repo *repository.ComentarioRepo) *ComentarioHandler {
	return &ComentarioHandler{
		repo:     repo,
		validate: validator.New(),
		sanitize: bluemonday.StrictPolicy(),
	}
}

// GET /platos/:id/comentarios
func (h *ComentarioHandler) List(c *gin.Context) {
	cs, err := h.repo.ListByPlato(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, cs)
}

// POST /platos/:id/comentarios  [auth]
func (h *ComentarioHandler) Create(c *gin.Context) {
	usuarioID, _ := middleware.GetUsuarioID(c)
	var input model.CreateComentarioInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := h.validate.Struct(input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	comentario := &model.Comentario{
		ID:        uuid.NewString(),
		PlatoID:   c.Param("id"),
		UsuarioID: usuarioID,
		Texto:     h.sanitize.Sanitize(input.Texto),
	}

	if err := h.repo.Create(comentario); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, comentario)
}

// DELETE /comentarios/:id  [auth]
func (h *ComentarioHandler) Delete(c *gin.Context) {
	usuarioID, _ := middleware.GetUsuarioID(c)
	existing, err := h.repo.FindByID(c.Param("id"))
	if err != nil || existing == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "comentario no encontrado"})
		return
	}
	if existing.UsuarioID != usuarioID {
		c.JSON(http.StatusForbidden, gin.H{"error": "no autorizado"})
		return
	}
	if err := h.repo.Delete(c.Param("id")); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusNoContent, nil)
}

// POST /platos/:id/puntuar  [auth]
func (h *ComentarioHandler) Puntuar(c *gin.Context) {
	usuarioID, _ := middleware.GetUsuarioID(c)
	var input model.PuntuarPlatoInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := h.validate.Struct(input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	p := &model.Puntuacion{
		ID:        uuid.NewString(),
		PlatoID:   c.Param("id"),
		UsuarioID: usuarioID,
		Sabor:     input.Sabor,
		Facilidad: input.Facilidad,
		Costo:     input.Costo,
		Tiempo:    input.Tiempo,
	}
	if err := h.repo.Puntuar(p); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "puntuación guardada"})
}
