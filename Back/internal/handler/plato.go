package handler

import (
	"net/http"
	"strconv"

	"github.com/fabian/platillo/internal/middleware"
	"github.com/fabian/platillo/internal/model"
	"github.com/fabian/platillo/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
)

type PlatoHandler struct {
	svc      *service.PlatoService
	validate *validator.Validate
}

func NewPlatoHandler(svc *service.PlatoService) *PlatoHandler {
	return &PlatoHandler{svc: svc, validate: validator.New()}
}

// GET /platos
func (h *PlatoHandler) Feed(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	platos, err := h.svc.Feed(page, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, platos)
}

// GET /platos/feed  [auth]
func (h *PlatoHandler) FeedPersonalizado(c *gin.Context) {
	usuarioID, _ := middleware.GetUsuarioID(c)
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	platos, err := h.svc.FeedPersonalizado(usuarioID, page, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, platos)
}

// GET /platos/buscar
func (h *PlatoHandler) Buscar(c *gin.Context) {
	var params model.BuscarPlatosParams
	if err := c.ShouldBindQuery(&params); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	platos, err := h.svc.Buscar(params)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, platos)
}

// GET /platos/:id
func (h *PlatoHandler) GetByID(c *gin.Context) {
	plato, err := h.svc.GetByID(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, plato)
}

// POST /platos  [auth]
func (h *PlatoHandler) Create(c *gin.Context) {
	usuarioID, _ := middleware.GetUsuarioID(c)
	var input model.CreatePlatoInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := h.validate.Struct(input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	plato, err := h.svc.Create(usuarioID, input)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, plato)
}

// PUT /platos/:id  [auth]
func (h *PlatoHandler) Update(c *gin.Context) {
	usuarioID, _ := middleware.GetUsuarioID(c)
	var input model.UpdatePlatoInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	plato, err := h.svc.Update(c.Param("id"), usuarioID, input)
	if err != nil {
		status := http.StatusInternalServerError
		if err.Error() == "no autorizado" {
			status = http.StatusForbidden
		} else if err.Error() == "plato no encontrado" {
			status = http.StatusNotFound
		}
		c.JSON(status, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, plato)
}

// DELETE /platos/:id  [auth]
func (h *PlatoHandler) Delete(c *gin.Context) {
	usuarioID, _ := middleware.GetUsuarioID(c)
	if err := h.svc.Delete(c.Param("id"), usuarioID); err != nil {
		status := http.StatusInternalServerError
		if err.Error() == "no autorizado" {
			status = http.StatusForbidden
		} else if err.Error() == "plato no encontrado" {
			status = http.StatusNotFound
		}
		c.JSON(status, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusNoContent, nil)
}

// POST /platos/:id/guardar  [auth]
func (h *PlatoHandler) ToggleGuardado(c *gin.Context) {
	usuarioID, _ := middleware.GetUsuarioID(c)
	guardar := c.Query("accion") != "quitar"
	if err := h.svc.ToggleGuardado(usuarioID, c.Param("id"), guardar); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"guardado": guardar})
}
