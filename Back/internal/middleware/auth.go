package middleware

import (
	"net/http"
	"strings"

	"github.com/fabian/platillo/internal/config"
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

const UsuarioIDKey = "usuario_id"

type Claims struct {
	UsuarioID string `json:"usuario_id"`
	jwt.RegisteredClaims
}

// RequireAuth valida el JWT en el header Authorization y carga el usuario_id en el contexto.
func RequireAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		header := c.GetHeader("Authorization")
		if header == "" || !strings.HasPrefix(header, "Bearer ") {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "token requerido"})
			return
		}

		tokenStr := strings.TrimPrefix(header, "Bearer ")

		claims := &Claims{}
		token, err := jwt.ParseWithClaims(tokenStr, claims, func(t *jwt.Token) (interface{}, error) {
			if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, jwt.ErrSignatureInvalid
			}
			return []byte(config.App.JWTSecret), nil
		})

		if err != nil || !token.Valid {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "token inválido o expirado"})
			return
		}

		c.Set(UsuarioIDKey, claims.UsuarioID)
		c.Next()
	}
}

// GetUsuarioID extrae el usuario_id del contexto de Gin.
func GetUsuarioID(c *gin.Context) (string, bool) {
	id, exists := c.Get(UsuarioIDKey)
	if !exists {
		return "", false
	}
	return id.(string), true
}
