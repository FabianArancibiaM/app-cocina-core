package handler

import (
	"net/http"
	"strconv"

	"github.com/fabian/platillo/internal/repository"
	"github.com/gin-gonic/gin"
)

type IngredienteHandler struct {
	repo *repository.IngredienteRepo
}

func NewIngredienteHandler(repo *repository.IngredienteRepo) *IngredienteHandler {
	return &IngredienteHandler{repo: repo}
}

// GET /ingredientes
func (h *IngredienteHandler) List(c *gin.Context) {
	ings, err := h.repo.List()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, ings)
}

// GET /ingredientes/:id/platos
func (h *IngredienteHandler) PlatosByIngrediente(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	platos, err := h.repo.PlatosByIngrediente(c.Param("id"), page, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, platos)
}

// GET /tags
func (h *IngredienteHandler) ListTags(c *gin.Context) {
	tags, err := h.repo.ListTags()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, tags)
}
